package id.wangku.app.domain

import id.wangku.app.core.Iso8601
import id.wangku.app.core.Ids
import id.wangku.app.data.remote.ItemJson
import id.wangku.app.data.remote.PushOp
import id.wangku.app.data.remote.TxJson

/** Scan response draft distilled to domain terms (source strings kept raw). */
data class ScanDraft(
    val arah: String?,
    val tanggal: String?,
    val total: Long?,
    val merchant: String?,
    val metodeBayar: String?,
    val items: List<ItemRecord>,
    /** Server photo id from /api/scan; saved straight onto the record. */
    val photoId: String? = null,
)

/**
 * Transaction factories: one place that builds the wire TxJson so the
 * entry form (manual OR scan) and the sync outbox agree on the same shape.
 */
object TxFactory {

    fun newTx(clock: () -> String = Iso8601::now): TransactionRecord = TransactionRecord(
        id = Ids.newUuid(),
        arah = "out",
        tanggal = clock().substring(0, 10),
        amount = 0,
        title = null,
        kategoriId = null,
        pihak = null,
        dompet = null,
        catatan = null,
        photo = null,
        localPhotoPath = null,
        source = "manual",
        items = emptyList(),
        needsPush = false,
        deleted = false,
        createdAt = clock(),
        updatedAt = clock(),
    )

    /** §8: the AI pre-fills; the user reviews on the same form. arah is fixed out (§8 default). */
    fun fromScanDraft(draft: ScanDraft, photoId: String?, clock: () -> String = Iso8601::now): TransactionRecord =
        newTx(clock).copy(
            arah = "out",
            tanggal = draft.tanggal ?: clock().substring(0, 10),
            amount = draft.total ?: 0,
            pihak = draft.merchant,
            dompet = draft.metodeBayar,
            source = "scan",
            photo = photoId,
            items = draft.items,
        )

    /** The wire shape stamped at save time — the only updatedAt stamping point. */
    fun buildTxInput(record: TransactionRecord, now: () -> String = Iso8601::now): TxJson = TxJson(
        id = record.id,
        arah = record.arah,
        tanggal = record.tanggal,
        amount = record.amount,
        title = record.title,
        kategoriId = record.kategoriId,
        pihak = record.pihak,
        dompet = record.dompet,
        catatan = record.catatan,
        photo = record.photo,
        source = record.source,
        deleted = record.deleted,
        createdAt = record.createdAt,
        updatedAt = now(),
        items = record.items.map { ItemJson(it.nama, it.qty, it.unitPrice, it.lineTotal) },
    )
}
