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
import com.squareup.moshi.JsonAdapter
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow

private const val EPOCH_SINCE = "1970-01-01T00:00:00.000Z"

sealed interface SyncState {
    data object Idle : SyncState
    data object Syncing : SyncState
    data class Done(val pulledCount: Int) : SyncState
    data class Error(val message: String) : SyncState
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
 * (LWW, tie ⇒ server; see Merge.kt).
 */
class SyncEngine(
    private val api: () -> ApiService,
    private val txs: TransactionDao,
    private val outbox: OutboxDao,
    private val syncDao: SyncDao,
    private val adapterFactory: () -> JsonAdapter<TxJson>,
) {

    private val _state = MutableStateFlow<SyncState>(SyncState.Idle)
    val state: StateFlow<SyncState> = _state

    suspend fun syncNow(): SyncState {
        _state.value = SyncState.Syncing
        return try {
            pushOutbox()
            val since = syncDao.getServerTime() ?: EPOCH_SINCE
            val response = api().pull(since = since)
            var applied = 0
            for (serverTx in response.transactions) {
                val localRow = txs.getById(serverTx.id)
                val local = localRow?.let {
                    SimulationRow(it.id, it.updatedAt, it.needsPush, it.deleted, it.amount)
                }
                val server = SimulationRow(serverTx.id, serverTx.updatedAt, false, serverTx.deleted, serverTx.amount)
                val decision = decide(local, server, isQueued = local?.needsPush == true, serverDeleted = serverTx.deleted)
                when (decision) {
                    SyncAction.ApplyServer -> {
                        txs.putWithItems(toEntity(serverTx), serverTx.items.map {
                            id.wangku.app.domain.ItemRecord(it.nama, it.qty, it.unitPrice, it.lineTotal)
                        })
                        txs.markSynced(serverTx.id, serverTx.updatedAt)
                        // the server owns this record now — any queued op for it is obsolete
                        if (local?.needsPush == true) outbox.clearForTx(serverTx.id)
                        applied++
                    }
                    SyncAction.KeepLocal -> Unit
                }
            }
            syncDao.setServerTime(response.serverTime)
            val state = SyncState.Done(applied)
            _state.value = state
            state
        } catch (e: Exception) {
            android.util.Log.w("WangkuSync", "sync error", e)
            val state = SyncState.Error(e.message ?: "sync failed")
            _state.value = state
            state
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
        val badIds = results.filter { it.status != "applied" }.map { it.id }.toSet()
        val keep = list.filter { entry ->
            val opId = when (entry.op) {
                "upsert" -> adapter.fromJson(entry.payload)!!.id
                else -> entry.txId
            }
            opId in badIds
        }
        outbox.clear(list.map { it.rowId })
        keep.forEach { outbox.put(it) } // requeue only failures (stale/error)
    }

    private fun toEntity(tx: TxJson) = TransactionEntity(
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
        localPhotoPath = null,
        source = tx.source,
        needsPush = false,
        deleted = tx.deleted,
        createdAt = tx.createdAt,
        updatedAt = tx.updatedAt,
    )
}
