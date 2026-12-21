package id.wangku.app.data.sync

import androidx.room.Room
import id.wangku.app.data.FakeApiForTests
import id.wangku.app.data.local.WangkuDb
import id.wangku.app.data.local.putWithItems
import id.wangku.app.data.local.toEntity
import id.wangku.app.data.remote.ApiClient
import id.wangku.app.data.remote.PullResponse
import id.wangku.app.data.remote.PushOp
import id.wangku.app.data.remote.PushRequest
import id.wangku.app.data.remote.PushResponse
import id.wangku.app.data.remote.PushResultJson
import id.wangku.app.data.remote.TxJson
import id.wangku.app.domain.TransactionRecord
import id.wangku.app.domain.TxFactory
import kotlinx.coroutines.runBlocking
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import org.robolectric.RuntimeEnvironment
import java.io.File
import java.io.IOException

/**
 * The offline photo dance (README "Offline photos"): a record is saved and
 * pushed with photo = null, then its JPEG is uploaded and the record is pushed
 * again with the photo's id.
 */
@RunWith(RobolectricTestRunner::class)
class PhotoSyncTest {

    /** Keeps what is pushed and returns it on pull, last write wins. */
    private class FakeServer : FakeApiForTests() {
        val rows = mutableMapOf<String, TxJson>()

        override suspend fun push(body: PushRequest): PushResponse {
            super.push(body)
            return PushResponse(
                body.ops.filterIsInstance<PushOp.Upsert>().map { op ->
                    val tx = op.transaction
                    val stored = rows[tx.id]
                    val wins = stored == null || stored.updatedAt < tx.updatedAt
                    if (wins) rows[tx.id] = tx
                    PushResultJson(tx.id, if (wins) "applied" else "stale")
                },
            )
        }

        override suspend fun pull(since: String, limit: Int): PullResponse =
            PullResponse(rows.values.toList(), "2026-11-10T00:00:00.000Z")
    }

    private lateinit var db: WangkuDb
    private lateinit var photo: File
    private val server = FakeServer()

    @Before
    fun setUp() {
        db = Room.inMemoryDatabaseBuilder(RuntimeEnvironment.getApplication(), WangkuDb::class.java)
            .allowMainThreadQueries().build()
        photo = File.createTempFile("receipt", ".jpg").apply { writeBytes(byteArrayOf(1)) }
    }

    @After
    fun tearDown() {
        db.close()
        photo.delete()
    }

    private fun engine(upload: suspend (File) -> String) = SyncEngine(
        api = { server },
        txs = db.transactionDao(),
        outbox = db.outboxDao(),
        syncDao = db.syncDao(),
        adapterFactory = { ApiClient.txAdapter },
        uploadPhoto = upload,
    )

    /** What the editor's Save does. */
    private suspend fun save(record: TransactionRecord): TransactionRecord {
        val wire = TxFactory.buildTxInput(record)
        val stored = record.copy(updatedAt = wire.updatedAt, needsPush = true)
        db.transactionDao().putWithItems(stored.toEntity(), stored.items)
        db.outboxDao().put(OutboxWriter.entry("upsert", ApiClient.txAdapter.toJson(wire), record.id))
        return stored
    }

    private fun withPhoto() = TxFactory.newTx(clock = { "2026-11-09T10:00:00.000Z" })
        .copy(amount = 25000, localPhotoPath = photo.path)

    @Test
    fun `a sync uploads the photo and pushes its id`() = runBlocking {
        val tx = save(withPhoto())

        assertTrue(engine { "photo-1" }.syncNow() is SyncState.Done)

        assertEquals("photo-1", server.rows.getValue(tx.id).photo)
        val local = db.transactionDao().getById(tx.id)!!
        assertEquals("photo-1", local.photo)
        assertNull(local.localPhotoPath)
        assertEquals(25000L, local.amount)
        assertFalse("uploaded file is deleted", photo.exists())
        assertTrue("nothing left to push", db.outboxDao().take(10).isEmpty())
    }

    @Test
    fun `a failed upload keeps the record synced and the photo for the next sync`() = runBlocking {
        val tx = save(withPhoto())

        assertTrue(engine { throw IOException("offline") }.syncNow() is SyncState.Done)

        assertTrue(tx.id in server.rows)
        assertNull(server.rows.getValue(tx.id).photo)
        assertEquals(photo.path, db.transactionDao().getById(tx.id)!!.localPhotoPath)
        assertTrue(photo.exists())

        engine { "photo-2" }.syncNow()
        assertEquals("photo-2", server.rows.getValue(tx.id).photo)
    }

    @Test
    fun `an edit made while the photo uploads is kept`() = runBlocking {
        val tx = save(withPhoto())

        engine {
            save(tx.copy(amount = 99000))
            "photo-3"
        }.syncNow()

        assertEquals(99000L, server.rows.getValue(tx.id).amount)
        assertEquals("photo-3", server.rows.getValue(tx.id).photo)
    }
}
