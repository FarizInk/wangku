package id.wangku.app.data.local

import androidx.room.Dao
import androidx.room.Query
import androidx.room.Upsert
import androidx.room.Database
import androidx.room.RoomDatabase
import kotlinx.coroutines.flow.Flow


@Dao
interface SyncDao {
    @Query("SELECT serverTime FROM sync_state WHERE id = 0")
    fun serverTimeRaw(): String?

    fun getServerTime(): String? = serverTimeRaw()

    @Upsert
    suspend fun set(entity: SyncStateEntity)

    suspend fun setServerTime(time: String) = set(SyncStateEntity(id = 0, serverTime = time))
}

@Dao
interface OutboxDao {
    @Query("SELECT * FROM outbox ORDER BY rowId LIMIT :limit")
    suspend fun take(limit: Int): List<OutboxEntity>

    @Query("SELECT COUNT(*) FROM outbox")
    fun count(): Flow<Int>

    @Upsert
    suspend fun put(entries: List<OutboxEntity>)

    suspend fun put(entry: OutboxEntity) = put(listOf(entry))

    @Query("DELETE FROM outbox WHERE rowId IN (:rowIds)")
    suspend fun clear(rowIds: List<Long>)

    @Query("DELETE FROM outbox WHERE txId = :txId")
    suspend fun clearForTx(txId: String)
}

@Database(
    entities = [
        TransactionEntity::class,
        ItemEntity::class,
        CategoryEntity::class,
        SyncStateEntity::class,
        OutboxEntity::class,
    ],
    version = 1,
    exportSchema = true,
)
abstract class WangkuDb : RoomDatabase() {
    abstract fun transactionDao(): TransactionDao
    abstract fun categoryDao(): CategoryDao
    abstract fun syncDao(): SyncDao
    abstract fun outboxDao(): OutboxDao
}
