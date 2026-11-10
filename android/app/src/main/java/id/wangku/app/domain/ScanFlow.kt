package id.wangku.app.domain

import id.wangku.app.data.remote.ScanResponse

/** ScanResponse → ScanDraft (domain). Nothing is stored until the user saves. */
fun ScanResponse.toDomain(): ScanDraft = ScanDraft(
    arah = "out", // §8: receipts default out; the toggle stays visible in the review
    tanggal = draft.tanggal,
    total = draft.total,
    merchant = draft.merchant,
    metodeBayar = draft.metodeBayar,
    items = draft.items.map {
        ItemRecord(nama = it.nama, qty = it.qty, unitPrice = it.unitPrice, lineTotal = it.lineTotal)
    },
    photoId = photoId,
)
