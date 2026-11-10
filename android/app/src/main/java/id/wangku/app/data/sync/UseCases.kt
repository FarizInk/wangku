package id.wangku.app.data.sync

import com.squareup.moshi.Moshi
import id.wangku.app.core.Iso8601
import id.wangku.app.data.local.OutboxDao
import id.wangku.app.data.local.TransactionDao
import id.wangku.app.data.local.toEntity
import id.wangku.app.data.local.putWithItems
import id.wangku.app.data.remote.ApiClient
import id.wangku.app.data.remote.ItemJson
import id.wangku.app.data.remote.TxJson
import id.wangku.app.domain.TransactionRecord

/** Local soft-delete: stamp, flag, queue a delete op (Web parity §6). */
class SoftDeleteUseCase(
    private val txs: TransactionDao,
    private val outbox: OutboxDao,
) {
    suspend operator fun invoke(record: TransactionRecord) {
        val stamped = Iso8601.now()
        txs.softDeleteLocal(record.id, stamped)
        outbox.put(
            OutboxWriter.entry(
                op = "delete",
                payload = "${record.id}|$stamped",
                txId = record.id,
            ),
        )
    }
}

/** Local upsert: stamps updated_at now, flags needsPush, queues the op. */
class UpsertUseCase(
    private val txs: TransactionDao,
    private val outbox: OutboxDao,
) {
    suspend operator fun invoke(record: TransactionRecord): TransactionRecord {
        val stamped = record.copy(updatedAt = Iso8601.now(), needsPush = true)
        txs.putWithItems(stamped.toEntity(), stamped.items)
        outbox.put(
            OutboxWriter.entry(
                op = "upsert",
                payload = ApiClient.moshi.adapter(TxJson::class.java)
                    .toJson(stamped.toTxJson()),
                txId = stamped.id,
            ),
        )
        return stamped
    }

    private fun TransactionRecord.toTxJson() = TxJson(
        id = id, arah = arah, tanggal = tanggal, amount = amount, title = title,
        kategoriId = kategoriId, pihak = pihak, dompet = dompet, catatan = catatan,
        photo = photo, source = source, deleted = deleted,
        createdAt = createdAt, updatedAt = updatedAt,
        items = items.map { ItemJson(it.nama, it.qty, it.unitPrice, it.lineTotal) },
    )
}
