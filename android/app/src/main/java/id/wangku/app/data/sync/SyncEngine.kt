package id.wangku.app.data.sync

import id.wangku.app.core.Iso8601
import id.wangku.app.data.local.OutboxDao
import id.wangku.app.data.local.SyncDao
import id.wangku.app.data.local.TransactionDao
import id.wangku.app.data.local.TransactionEntity
import id.wangku.app.data.local.OutboxEntity
import id.wangku.app.data.local.putWithItems
import id.wangku.app.data.remote.ApiService
import id.wangku.app.data.remote.PushOp
import id.wangku.app.data.remote.PushRequest
import id.wangku.app.data.remote.TxJson
import id.wangku.app.data.local.getWithItems
import id.wangku.app.data.local.toEntity
import id.wangku.app.data.local.toRecord
import id.wangku.app.domain.TxFactory
import com.squareup.moshi.JsonAdapter
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import java.io.File

private const val EPOCH_SINCE = "1970-01-01T00:00:00.000Z"
private const val PULL_PAGE = 500

sealed interface SyncState {
    data object Idle : SyncState
    data object Syncing : SyncState
    data class Done(val pulledCount: Int) : SyncState

    /** [expired]: the server no longer takes the token, so a retry won't help. */
    data class Error(val message: String, val expired: Boolean = false) : SyncState
}

/** Helpers for the editor to enqueue outbox ops (payload = TxJson JSON). */
object OutboxWriter {
    fun entry(op: String, payload: String, txId: String) = OutboxEntity(
        op = op,
        payload = payload,
        txId = txId,
        createdAt = Iso8601.now(),
    )
}

/**
 * The sync engine: push the outbox first, then pull the delta and merge
 * (LWW, tie ⇒ server; see Merge.kt). Receipt photos follow: each is uploaded
 * once its record is on the server, and the record pushed again with its id.
 */
class SyncEngine(
    private val api: () -> ApiService,
    private val txs: TransactionDao,
    private val outbox: OutboxDao,
    private val syncDao: SyncDao,
    private val adapterFactory: () -> JsonAdapter<TxJson>,
    /** False while signed out: a sync then would only earn a 401. */
    private val signedIn: () -> Boolean = { true },
    /** False while the app and its server don't work together (compat lock): nothing goes out. */
    private val compatible: suspend () -> Boolean = { true },
    /** Uploads a receipt JPEG and returns the server's photo id. */
    private val uploadPhoto: suspend (File) -> String,
) {

    private val _state = MutableStateFlow<SyncState>(SyncState.Idle)
    val state: StateFlow<SyncState> = _state

    /** Forgets the last result, e.g. a 401 left over from before sign-in. */
    fun reset() {
        _state.value = SyncState.Idle
    }

    private val running = Mutex()

    /** Runs [block] while no sync runs: one writing into data being erased would mix accounts. */
    suspend fun exclusively(block: suspend () -> Unit) = running.withLock { block() }

    suspend fun syncNow(): SyncState = running.withLock { sync() }

    private suspend fun sync(): SyncState {
        if (!signedIn() || !compatible()) return SyncState.Idle
        _state.value = SyncState.Syncing
        return try {
            pushOutbox()
            var applied = pullChanges()
            if (uploadPendingPhotos()) {
                pushOutbox()
                applied += pullChanges()
            }
            val state = SyncState.Done(applied)
            _state.value = state
            state
        } catch (e: CancellationException) {
            _state.value = SyncState.Idle
            throw e
        } catch (e: Exception) {
            android.util.Log.w("WangkuSync", "sync error", e)
            val state = SyncState.Error(
                e.message ?: "sync failed",
                expired = (e as? retrofit2.HttpException)?.code() == 401,
            )
            _state.value = state
            state
        }
    }

    /** Pulls the delta since the last sync; returns how many rows were applied. */
    private suspend fun pullChanges(): Int {
        var since = syncDao.getServerTime() ?: EPOCH_SINCE
        var applied = 0
        // the API caps one pull at 500 rows — keep pulling until the page
        // comes back short, then persist the latest cursor
        while (true) {
            val response = api().pull(since = since)
            for (serverTx in response.transactions) {
                if (applyPulled(serverTx)) applied++
            }
            if (response.transactions.size < PULL_PAGE) {
                syncDao.setServerTime(response.serverTime)
                return applied
            }
            since = response.transactions.last().updatedAt
        }
    }

    /**
     * Uploads the photos still on the device and queues their records with the
     * photo's id; true when any was queued. A failed upload keeps the file for
     * the next sync and never fails this one: the record itself is safe.
     */
    private suspend fun uploadPendingPhotos(): Boolean {
        var queued = false
        for (row in txs.pendingPhotoUploads()) {
            val path = row.localPhotoPath ?: continue
            val file = File(path)
            if (!file.exists()) {
                txs.forgetLocalPhoto(row.id)
                continue
            }
            try {
                val photoId = uploadPhoto(file)
                // the user may have edited, deleted or re-attached meanwhile
                val (latest, items) = txs.getWithItems(row.id) ?: continue
                if (latest.deleted || latest.localPhotoPath != path) continue
                val record = latest.toRecord(items).copy(photo = photoId, localPhotoPath = null)
                val wire = TxFactory.buildTxInput(record)
                txs.putWithItems(record.copy(updatedAt = wire.updatedAt, needsPush = true).toEntity(), items)
                outbox.put(OutboxWriter.entry("upsert", adapterFactory().toJson(wire), row.id))
                file.delete()
                queued = true
            } catch (e: CancellationException) {
                throw e
            } catch (e: Exception) {
                android.util.Log.w("WangkuSync", "photo upload failed for ${row.id}", e)
            }
        }
        return queued
    }

    /** Applies one pulled row under the LWW rule; true when the row was applied. */
    private suspend fun applyPulled(serverTx: TxJson): Boolean {
        val localRow = txs.getById(serverTx.id)
        val local = localRow?.let {
            SimulationRow(it.id, it.updatedAt, it.needsPush, it.deleted, it.amount)
        }
        val server = SimulationRow(serverTx.id, serverTx.updatedAt, false, serverTx.deleted, serverTx.amount)
        val decision = decide(local, server, isQueued = local?.needsPush == true, serverDeleted = serverTx.deleted)
        return when (decision) {
            SyncAction.ApplyServer -> {
                // a photo still waiting to upload is known only to this device
                val waiting = localRow?.localPhotoPath.takeIf { serverTx.photo == null }
                txs.putWithItems(toEntity(serverTx, waiting), serverTx.items.map {
                    id.wangku.app.domain.ItemRecord(it.nama, it.qty, it.unitPrice, it.lineTotal)
                })
                txs.markSynced(serverTx.id, serverTx.updatedAt)
                // the server owns this record now — any queued op for it is obsolete
                if (local?.needsPush == true) outbox.clearForTx(serverTx.id)
                true
            }
            SyncAction.KeepLocal -> false
        }
    }

    /** FIFO outbox → push ops, ≤500 per call; applied ops leave, stale/error requeue. */
    private suspend fun pushOutbox() {
        val list = outbox.take(500)
        if (list.isEmpty()) return
        val adapter = adapterFactory()
        val ops: List<PushOp> = list.map { entry ->
            when (entry.op) {
                "upsert" -> PushOp.Upsert(adapter.fromJson(entry.payload)!!)
                "delete" -> {
                    val parts = entry.payload.split("|")
                    PushOp.Delete(id = parts[0], updatedAt = parts[1])
                }
                else -> error("unknown outbox op")
            }
        }
        val results = api().push(PushRequest(ops)).results
        // "error" ops are dropped: retrying a structurally-rejected record
        // (e.g. an offline-created category id) would poison the outbox
        // forever. LWW loses the record — acceptable at this scale, logged.
        // "stale" ops are requeued only until the following pull decides;
        // the next syncNow() merge applies the server copy and drops them.
        val errorIds = results.filter { it.status == "error" }.map { it.id }.toSet()
        outbox.clear(list.map { it.rowId })
        list.forEach { entry ->
            val opId = when (entry.op) {
                "upsert" -> adapter.fromJson(entry.payload)!!.id
                else -> entry.txId
            }
            if (opId in errorIds) {
                android.util.Log.w("WangkuSync", "dropped rejected op for $opId")
            } else {
                outbox.put(entry) // stale: keep until the next pull resolves
            }
        }
    }

    private fun toEntity(tx: TxJson, localPhotoPath: String?) = TransactionEntity(
        id = tx.id,
        arah = tx.arah,
        tanggal = tx.tanggal,
        amount = tx.amount,
        title = tx.title,
        kategoriId = tx.kategoriId,
        pihak = tx.pihak,
        dompet = tx.dompet,
        catatan = tx.catatan,
        photo = tx.photo,
        localPhotoPath = localPhotoPath,
        source = tx.source,
        needsPush = false,
        deleted = tx.deleted,
        createdAt = tx.createdAt,
        updatedAt = tx.updatedAt,
    )
}
