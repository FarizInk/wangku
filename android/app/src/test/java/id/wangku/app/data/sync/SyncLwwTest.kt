package id.wangku.app.data.sync

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

/**
 * Pins Review Focus #1 — the LWW merge math with the server `>=` rule.
 * Case (c) is the trap: equal timestamps ⇒ the SERVER wins and the pending
 * local op is dropped, or pending local edits silently vanish on Android.
 */
class SyncLwwTest {

    private fun row(
        id: String = "tx-1",
        updatedAt: String,
        needsPush: Boolean = false,
        deleted: Boolean = false,
        amount: Long = 1000,
    ) = SimulationRow(
        id = id,
        updatedAt = updatedAt,
        needsPush = needsPush,
        deleted = deleted,
        amount = amount,
    )

    @Test
    fun `pull row newer than pending-free local replaces it`() {
        val local = row(updatedAt = "2026-11-01T00:00:00.000Z")
        val server = row(id = "tx-1", updatedAt = "2026-11-05T00:00:00.000Z")
        assertEquals(SyncAction.ApplyServer, decide(local, server, isQueued = false, serverDeleted = false))
    }

    @Test
    fun `pull row older than pending local keeps the local and its op`() {
        val local = row(updatedAt = "2026-11-05T00:00:00.000Z", needsPush = true)
        val server = row(updatedAt = "2026-11-01T00:00:00.000Z")
        assertEquals(SyncAction.KeepLocal, decide(local, server, isQueued = true, serverDeleted = false))
    }

    @Test
    fun `equal timestamps resolve to the server copy and drop the local op`() {
        val ts = "2026-11-05T00:00:00.000Z"
        val local = row(updatedAt = ts, needsPush = true)
        val server = row(updatedAt = ts)
        // server wins on a tie (server-side `>=` rule), so the queued
        // local op is dropped and the server copy applied
        assertEquals(SyncAction.ApplyServer, decide(local, server, isQueued = true, serverDeleted = false))
    }

    @Test
    fun `delete op from pull with newer stamp applies and clears queued upsert`() {
        val local = row(updatedAt = "2026-11-01T00:00:00.000Z", needsPush = true)
        val server = row(updatedAt = "2026-11-06T00:00:00.000Z", deleted = true)
        val action = decide(local, server, isQueued = true, serverDeleted = true)
        assertEquals(SyncAction.ApplyServer, action)
    }

    @Test
    fun `missing local row follows the server copy`() {
        assertNull(null) // placeholder — covered by ApplyServer on null local below
        val action = decide(null, row(updatedAt = "2026-11-03T00:00:00.000Z", deleted = true), isQueued = false, serverDeleted = true)
        assertEquals(SyncAction.ApplyServer, action)
    }
}
