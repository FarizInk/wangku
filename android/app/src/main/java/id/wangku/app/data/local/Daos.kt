package id.wangku.app.data.local

import androidx.room.Dao
import androidx.room.Query
import androidx.room.Upsert
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.map

data class MonthSummary(
    val keluar: Long,
    val masuk: Long,
)

/** Room DAO surface — composed lookups live in Stores.kt (plain functions). */
@Dao
interface TransactionDao {
    @Query(
        """SELECT * FROM transactions
           WHERE deleted = 0 AND tanggal LIKE :month || '%'
           ORDER BY tanggal DESC, createdAt DESC"""
    )
    fun observeMonthRows(month: String): Flow<List<TransactionEntity>>

    @Query(
        """SELECT
             COALESCE(SUM(CASE WHEN arah = 'out' THEN amount ELSE 0 END), 0) AS keluar,
             COALESCE(SUM(CASE WHEN arah = 'in' THEN amount ELSE 0 END), 0) AS masuk
           FROM transactions
           WHERE deleted = 0 AND tanggal LIKE :month || '%'"""
    )
    fun observeSummaryRaw(month: String): Flow<RawSummary>

    @Query("SELECT * FROM transactions WHERE id = :id")
    suspend fun getById(id: String): TransactionEntity?

    @Query("SELECT * FROM transactions WHERE needsPush = 1")
    suspend fun pendingOps(): List<TransactionEntity>

    @Query("SELECT * FROM transactions WHERE localPhotoPath IS NOT NULL AND needsPush = 1")
    suspend fun pendingPhotoUploads(): List<TransactionEntity>

    @Upsert
    suspend fun upsertAll(records: List<TransactionEntity>)

    @Query("UPDATE transactions SET needsPush = 0, updatedAt = :updatedAt WHERE id = :id")
    suspend fun markSynced(id: String, updatedAt: String)

    @Query("UPDATE transactions SET deleted = 1, needsPush = 1, updatedAt = :updatedAt WHERE id = :id")
    suspend fun softDeleteLocal(id: String, updatedAt: String)

    @Query("UPDATE transactions SET photo = :photoId, localPhotoPath = NULL WHERE id = :id")
    suspend fun attachPhoto(id: String, photoId: String)

    @Query("SELECT * FROM items WHERE transactionId = :txId ORDER BY sort")
    suspend fun itemsFor(txId: String): List<ItemEntity>

    @Query("DELETE FROM items WHERE transactionId = :txId")
    suspend fun deleteItems(txId: String)

    @Upsert
    suspend fun upsertItems(items: List<ItemEntity>)
}

@Dao
interface CategoryDao {
    @Query("SELECT * FROM categories")
    fun observeAllRows(): Flow<List<CategoryEntity>>

    @Query("SELECT * FROM categories WHERE arah = :arah ORDER BY nama")
    suspend fun forArah(arah: String): List<CategoryEntity>

    @Upsert
    suspend fun replaceAll(list: List<CategoryEntity>)
}
