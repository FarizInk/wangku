package id.wangku.app.ui

import id.wangku.app.data.FakeApiForTests
import id.wangku.app.data.FakeLocalStore
import id.wangku.app.data.FakeTokenStore
import id.wangku.app.data.SessionManager
import id.wangku.app.data.SessionState
import id.wangku.app.data.remote.ServerStatus
import id.wangku.app.data.remote.Servers
import id.wangku.app.ui.login.LoginViewModel
import id.wangku.app.ui.server.ServerViewModel
import id.wangku.app.ui.settings.SignOutStep
import id.wangku.app.ui.settings.SignOutViewModel
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNotNull
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class ServerAndSignOutTest {

    private val scope = CoroutineScope(Dispatchers.Unconfined)
    private val store = FakeTokenStore()
    private val local = FakeLocalStore()
    private val servers = Servers(store, "https://home.example/")
    private var answer = ServerStatus.Online
    private val checked = mutableListOf<String>()
    private val server = ServerViewModel(servers, { checked += it; answer }, scope)
    private val session = SessionManager(store, { FakeApiForTests() }, { servers.address.value }, local)
    private val signOut = SignOutViewModel(session, server::openForm, scope)

    @Test
    fun `a server is kept only when Wangku answers there`() {
        server.openForm()
        for (status in listOf(ServerStatus.Down, ServerStatus.NotWangku, ServerStatus.Offline)) {
            answer = status
            server.onInput("mine.example")
            server.save()
            assertNotNull(server.state.value.error)
            assertTrue(server.state.value.formOpen)
            assertNull(store.baseUrl)
        }

        answer = ServerStatus.Online
        server.save()

        assertEquals("https://mine.example/", store.baseUrl)
        assertEquals("https://mine.example/", server.state.value.address)
        assertTrue(server.state.value.custom)
        assertFalse(server.state.value.formOpen)
        assertEquals(ServerStatus.Online, server.state.value.status)
    }

    @Test
    fun `nonsense is refused without asking the network, and default always works`() {
        server.openForm()
        server.onInput("http://192.168.1.10")
        server.save()
        assertNotNull(server.state.value.error)
        assertTrue(checked.isEmpty())

        store.baseUrl = "https://mine.example/"
        answer = ServerStatus.Down
        server.useDefault()
        assertNull(store.baseUrl)
        assertFalse(server.state.value.custom)
        assertEquals(ServerStatus.Down, server.state.value.status)
    }

    @Test
    fun `changing the server asks, signs out and opens the form`() = runBlocking {
        session.login("sari", "demo-admin-25")

        signOut.changeServer()
        assertEquals(SignOutStep.ConfirmServerChange, signOut.step.value)
        assertTrue(session.state.value is SessionState.SignedIn)

        signOut.confirm()
        assertEquals(SessionState.SignedOut, session.state.value)
        assertEquals(SignOutStep.Idle, signOut.step.value)
        assertTrue(server.state.value.formOpen)
    }

    @Test
    fun `logging out with unsent entries needs a yes, and never opens the form`() = runBlocking {
        session.login("sari", "demo-admin-25")
        local.unsent = 2

        signOut.logOut()
        assertEquals(SignOutStep.ConfirmLoss(2), signOut.step.value)
        signOut.cancel()
        assertTrue(session.state.value is SessionState.SignedIn)
        assertEquals(2, local.unsent)

        signOut.logOut()
        signOut.confirm()
        assertEquals(SessionState.SignedOut, session.state.value)
        assertEquals(0, local.unsent)
        assertFalse(server.state.value.formOpen)
    }

    @Test
    fun `signing in over another account's unsent entries needs a yes`() = runBlocking {
        session.login("sari", "demo-admin-25")
        session.expire()
        local.unsent = 2
        val login = LoginViewModel(session, scope)
        login.onUsername("budi")
        login.onPassword("demo-admin-25")

        login.onSubmit()
        assertEquals(2, login.state.value.unsentElsewhere)
        login.onKeepUnsent()
        assertNull(login.state.value.unsentElsewhere)
        assertEquals(2, local.unsent)

        login.onSubmit()
        login.onDiscardUnsent()
        assertEquals("budi", (session.state.value as SessionState.SignedIn).username)
        assertEquals(0, local.unsent)
    }
}
