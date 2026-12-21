package id.wangku.app.data

import androidx.room.Room
import id.wangku.app.data.local.CategoryEntity
import id.wangku.app.data.local.RoomLocalStore
import id.wangku.app.data.local.WangkuDb
import id.wangku.app.data.local.toEntity
import id.wangku.app.data.sync.OutboxWriter
import id.wangku.app.domain.TxFactory
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.RuntimeEnvironment
import java.io.File
import java.nio.file.Files

/** Local data belongs to one account on one server and never reaches another. */
@RunWith(RobolectricTestRunner::class)
class SessionOwnershipTest {

    private val store = FakeTokenStore()
    private val local = FakeLocalStore()
    private var server = "https://a.example/"
    private var resumed = 0
    private var onSync: suspend () -> Unit = {}

    private fun session() = SessionManager(
        tokenStore = store,
        apiProvider = { FakeApiForTests() },
        server = { server },
        local = local,
        sync = { onSync() },
        resumeSync = { resumed++ },
    )

    private suspend fun SessionManager.signIn(username: String, discard: Boolean = false) =
        login(username, "demo-admin-25", discard)

    @Test
    fun `logging out sends, then erases`() = runBlocking {
        val session = session()
        session.signIn("sari")
        val before = local.erased
        local.unsent = 2
        onSync = { local.unsent = 0 }

        assertEquals(SignOutResult.Done, session.signOut())

        assertEquals(before + 1, local.erased)
        assertNull(store.token)
        assertNull(store.dataOwner)
        assertEquals(SessionState.SignedOut, session.state.value)
    }

    @Test
    fun `logging out with unsent entries asks first`() = runBlocking {
        val session = session()
        session.signIn("sari")
        val before = local.erased
        local.unsent = 3

        assertEquals(SignOutResult.Unsent(3), session.signOut())
        assertEquals("the queued sync goes on", 1, resumed)
        assertEquals(before, local.erased)
        assertEquals("token-abc", store.token)
        assertTrue(session.state.value is SessionState.SignedIn)

        assertEquals(SignOutResult.Done, session.signOut(discardUnsent = true))
        assertEquals(before + 1, local.erased)
        assertEquals(1, resumed)
    }

    @Test
    fun `an expired session keeps the data for the same account`() = runBlocking {
        val session = session()
        session.signIn("sari")
        val before = local.erased
        local.unsent = 3

        session.expire()
        assertEquals(SessionState.SignedOut, session.state.value)
        assertTrue(session.signIn("sari").isSuccess)

        assertEquals(before, local.erased)
        assertEquals(3, local.unsent)
    }

    @Test
    fun `another account or server erases, and asks first when entries are unsent`() = runBlocking {
        val session = session()
        for ((name, address) in listOf("budi" to "https://a.example/", "sari" to "https://b.example/")) {
            server = "https://a.example/"
            session.signIn("sari", discard = true)
            session.expire()
            local.unsent = 3
            server = address
            val before = local.erased

            val refused = session.signIn(name).exceptionOrNull()
            assertEquals(3, (refused as UnsentEntriesException).count)
            assertEquals(before, local.erased)
            assertNull(store.token)

            assertTrue(session.signIn(name, discard = true).isSuccess)
            assertEquals(before + 1, local.erased)
            assertEquals("$name@$address", store.dataOwner)
            session.expire()
        }
    }

    @Test
    fun `a wrong password erases nothing`() = runBlocking {
        val session = session()
        session.signIn("sari")
        session.expire()
        local.unsent = 3
        val before = local.erased

        assertTrue(session.login("budi", "wrong", discardUnsent = true).isFailure)

        assertEquals(before, local.erased)
        assertEquals("sari@https://a.example/", store.dataOwner)
    }

    @Test
    fun `an app updated while signed in keeps its data`() = runBlocking {
        store.token = "old"
        store.username = "sari"
        val session = session()
        local.unsent = 1
        session.expire()

        assertTrue(session.signIn("sari").isSuccess)
        assertEquals(0, local.erased)
    }

    @Test
    fun `erasing leaves no row, photo or cursor`() = runBlocking {
        val db = Room.inMemoryDatabaseBuilder(RuntimeEnvironment.getApplication(), WangkuDb::class.java)
            .allowMainThreadQueries().build()
        val receipts = Files.createTempDirectory("receipts").toFile()
        val photo = File(receipts, "a.jpg").apply { writeBytes(byteArrayOf(1)) }
        val stored = RoomLocalStore(db, receipts)
        val both = TxFactory.newTx().copy(localPhotoPath = photo.path)
        val queued = TxFactory.newTx()
        db.transactionDao().upsertAll(listOf(both.toEntity(), queued.toEntity(), TxFactory.newTx().toEntity()))
        repeat(2) { db.outboxDao().put(OutboxWriter.entry("upsert", "{}", both.id)) }
        db.outboxDao().put(OutboxWriter.entry("upsert", "{}", queued.id))
        db.categoryDao().replaceAll(listOf(CategoryEntity("c", "out", "Food", false)))
        db.syncDao().setServerTime("2026-11-10T00:00:00.000Z")

        assertEquals("entries, not changes", 2, stored.unsent())
        stored.erase()

        assertEquals(0, stored.unsent())
        assertNull(db.transactionDao().getById(both.id))
        assertTrue(db.categoryDao().forArah("out").isEmpty())
        assertNull(db.syncDao().getServerTime())
        assertFalse(photo.exists())
        db.close()
        receipts.delete()
        Unit
    }
}
