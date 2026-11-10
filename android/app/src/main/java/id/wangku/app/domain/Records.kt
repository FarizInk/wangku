package id.wangku.app.domain

/**
 * Pure domain model of a transaction — mirrors the API contract 1:1
 * (field names arah/tanggal/amount/... are the server contract, see
 * CLAUDE.md language policy: contractual Indonesian, not app copy).
 */
data class TransactionRecord(
    val id: String,
    val arah: String, // "in" | "out"
    val tanggal: String, // YYYY-MM-DD
    val amount: Long,
    val title: String?,
    val kategoriId: String?,
    val pihak: String?,
    val dompet: String?,
    val catatan: String?,
    /** Server photo id once uploaded; null while the photo is still local-only. */
    val photo: String?,
    /** Local JPEG file for a photo captured offline; cleared after upload. */
    val localPhotoPath: String?,
    val source: String, // "manual" | "scan"
    val items: List<ItemRecord>,
    /** True when the local row changed and the change is not pushed yet. */
    val needsPush: Boolean,
    val deleted: Boolean,
    val createdAt: String,
    val updatedAt: String,
)

data class ItemRecord(
    val nama: String,
    val qty: Double,
    val unitPrice: Long,
    val lineTotal: Long?,
)

data class CategoryRecord(
    val id: String,
    val arah: String, // "in" | "out"
    val nama: String,
    val mine: Boolean,
)
