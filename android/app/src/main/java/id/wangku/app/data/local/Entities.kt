package id.wangku.app.data.local

import androidx.room.Entity
import androidx.room.Index
import androidx.room.PrimaryKey
import id.wangku.app.domain.CategoryRecord
import id.wangku.app.domain.ItemRecord
import id.wangku.app.domain.TransactionRecord

/**
 * Room primary store — columns mirror the API contract verbatim (snake_case
 * names live only in JSON; Room uses camelCase like the domain).
 */
@Entity(tableName = "transactions")
data class TransactionEntity(
    @PrimaryKey val id: String,
    val arah: String,
    val tanggal: String,
    val amount: Long,
    val title: String?,
    val kategoriId: String?,
    val pihak: String?,
    val dompet: String?,
    val catatan: String?,
    val photo: String?,
    val localPhotoPath: String?,
    val source: String,
    val needsPush: Boolean,
    val deleted: Boolean,
    val createdAt: String,
    val updatedAt: String,
)

@Entity(
    tableName = "items",
    primaryKeys = ["transactionId", "nama"],
    indices = [Index("transactionId")],
)
data class ItemEntity(
    val transactionId: String,
    val sort: Int,
    val nama: String,
    val qty: Double,
    val unitPrice: Long,
    val lineTotal: Long?,
)

@Entity(tableName = "categories")
data class CategoryEntity(
    @PrimaryKey val id: String,
    val arah: String,
    val nama: String,
    val mine: Boolean,
)

/** Single row (id = 0): the serverTime cursor of the last successful pull. */
@Entity(tableName = "sync_state")
data class SyncStateEntity(
    @PrimaryKey val id: Int,
    val serverTime: String?,
)

/** Projection of the summary query. */
data class RawSummary(val keluar: Long, val masuk: Long)

fun TransactionEntity.toRecord(items: List<ItemRecord> = emptyList()): TransactionRecord = TransactionRecord(
    id = id, arah = arah, tanggal = tanggal, amount = amount, title = title,
    kategoriId = kategoriId, pihak = pihak, dompet = dompet, catatan = catatan,
    photo = photo, localPhotoPath = localPhotoPath, source = source, items = items,
    needsPush = needsPush, deleted = deleted, createdAt = createdAt, updatedAt = updatedAt,
)

fun TransactionRecord.toEntity(): TransactionEntity = TransactionEntity(
    id = id, arah = arah, tanggal = tanggal, amount = amount, title = title,
    kategoriId = kategoriId, pihak = pihak, dompet = dompet, catatan = catatan,
    photo = photo, localPhotoPath = localPhotoPath, source = source,
    needsPush = needsPush, deleted = deleted, createdAt = createdAt, updatedAt = updatedAt,
)

fun ItemEntity.toRecord(): ItemRecord = ItemRecord(nama = nama, qty = qty, unitPrice = unitPrice, lineTotal = lineTotal)

fun ItemRecord.toEntity(transactionId: String, sort: Int): ItemEntity = ItemEntity(
    transactionId = transactionId, sort = sort, nama = nama, qty = qty, unitPrice = unitPrice, lineTotal = lineTotal,
)

fun CategoryEntity.toRecord(): CategoryRecord = CategoryRecord(id = id, arah = arah, nama = nama, mine = mine)

fun CategoryRecord.toEntity(): CategoryEntity = CategoryEntity(id = id, arah = arah, nama = nama, mine = mine)
