package id.wangku.app.domain

import id.wangku.app.data.remote.ScanResponse

/** ScanResponse → ScanDraft (domain). Nothing is stored until the user saves. */
fun ScanResponse.toDomain(): ScanDraft = ScanDraft(
    arah = "out", // §8: receipts default out; the toggle stays visible for the review
    tanggal = draft.tanggal,
    total = draft.total,
    merchant = draft.merchant,
    metodeBayar = draft.metodeBayar,
    items = draft.items.map {
        ItemRecord(nama = it.nama, qty = it.qty, unitPrice = it.unitPrice, lineTotal = it.lineTotal)
    },
)

/** The scan result handed to the editor: draft + warnings + pending local photo path. */
data class ScanResultBundle(
    val response: ScanResponse,
    val warnings: List<String>,
    val localPhotoPath: String?,
)
