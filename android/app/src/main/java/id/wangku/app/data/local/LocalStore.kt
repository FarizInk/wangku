package id.wangku.app.data.local

import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.flow.first
import kotlinx.coroutines.withContext
import java.io.File

/** One account's data on this device, as sign-in and sign-out see it. */
interface LocalStore {
    /** Entries with a change or a photo the server doesn't have yet. */
    suspend fun unsent(): Int

    /** Removes the account's data: entries, categories, unsent changes, photos, the sync cursor. */
    suspend fun erase()
}

class RoomLocalStore(private val db: WangkuDb, private val receipts: File) : LocalStore {

    override suspend fun unsent(): Int = db.outboxDao().unsentEntries().first()

    override suspend fun erase() = withContext(Dispatchers.IO) {
        db.clearAllTables()
        receipts.listFiles()?.forEach { it.delete() }
        Unit
    }
}
