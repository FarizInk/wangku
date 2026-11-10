package id.wangku.app.data.local

import androidx.room.Dao
import androidx.room.Query
import androidx.room.Upsert
import androidx.room.Database
import androidx.room.RoomDatabase

@Dao
interface SyncDao {
    @Query("SELECT serverTime FROM sync_state WHERE id = 0")
    fun serverTimeRaw(): String?

    fun getServerTime(): String? = serverTimeRaw()

    @Upsert
    suspend fun set(entity: SyncStateEntity)

    suspend fun setServerTime(time: String) = set(SyncStateEntity(id = 0, serverTime = time))
}

@Database(
    entities = [
        TransactionEntity::class,
        ItemEntity::class,
        CategoryEntity::class,
        SyncStateEntity::class,
    ],
    version = 1,
    exportSchema = true,
)
abstract class WangkuDb : RoomDatabase() {
    abstract fun transactionDao(): TransactionDao
    abstract fun categoryDao(): CategoryDao
    abstract fun syncDao(): SyncDao
}
