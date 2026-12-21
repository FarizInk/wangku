package id.wangku.app.data.sync

import id.wangku.app.data.FakeApiForTests
import id.wangku.app.data.FakeTokenStore
import id.wangku.app.data.SessionManager
import id.wangku.app.data.SessionState
import id.wangku.app.data.local.OutboxDao
import id.wangku.app.data.local.SyncDao
import id.wangku.app.data.local.TransactionDao
import id.wangku.app.data.remote.ApiClient
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner
import java.lang.reflect.Proxy

/**
 * A sync that ran before sign-in used to leave a stale 401 error in the
 * engine state; the app's "401 → sign out" effect then signed the user out
 * right after a successful login.
 */
@RunWith(RobolectricTestRunner::class)
class SignedOutSyncTest {

    /** A DAO whose every call fails, so a test sees when one is touched. */
    private inline fun <reified T> failingDao(): T =
        Proxy.newProxyInstance(T::class.java.classLoader, arrayOf(T::class.java)) { _, method, _ ->
            throw IllegalStateException("401 unauthorized (dao ${method.name})")
        } as T

    private fun engine(api: FakeApiForTests, signedIn: () -> Boolean) = SyncEngine(
        api = { api },
        txs = failingDao<TransactionDao>(),
        outbox = failingDao<OutboxDao>(),
        syncDao = failingDao<SyncDao>(),
        adapterFactory = { ApiClient.txAdapter },
        signedIn = signedIn,
        uploadPhoto = { "unused" },
    )

    @Test
    fun `sync without a session does nothing and stays idle`() = runBlocking {
        val api = FakeApiForTests()
        val result = engine(api, signedIn = { false }).syncNow()
        assertEquals(SyncState.Idle, result)
        assertEquals(0, api.pullCalls)
        assertEquals(0, api.pushCalls)
    }

    @Test
    fun `reset clears a stale error`() = runBlocking {
        val sync = engine(FakeApiForTests(), signedIn = { true })
        assertTrue(sync.syncNow() is SyncState.Error)
        sync.reset()
        assertEquals(SyncState.Idle, sync.state.value)
    }

    @Test
    fun `login runs the sign-in hook before the session flips to signed in`() = runBlocking {
        val seen = mutableListOf<SessionState>()
        lateinit var session: SessionManager
        session = SessionManager(
            tokenStore = FakeTokenStore(),
            apiProvider = { FakeApiForTests() },
            onSignedIn = { seen.add(session.state.value) },
        )
        assertTrue(session.login("admin", "demo-admin-25").isSuccess)
        assertEquals(listOf<SessionState>(SessionState.SignedOut), seen)
    }

    @Test
    fun `failed login does not run the sign-in hook`() = runBlocking {
        var calls = 0
        val session = SessionManager(
            tokenStore = FakeTokenStore(),
            apiProvider = { FakeApiForTests() },
            onSignedIn = { calls++ },
        )
        assertTrue(session.login("admin", "wrong").isFailure)
        assertEquals(0, calls)
    }
}
