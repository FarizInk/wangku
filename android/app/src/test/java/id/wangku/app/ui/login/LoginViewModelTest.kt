package id.wangku.app.ui.login

import id.wangku.app.data.FakeApiForTests
import id.wangku.app.data.FakeTokenStore
import id.wangku.app.data.SessionState
import id.wangku.app.data.SessionManager
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.delay
import kotlinx.coroutines.runBlocking
import kotlinx.coroutines.withContext
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Before
import org.junit.Test

class LoginViewModelTest {





    private fun manager(api: FakeApiForTests, token: id.wangku.app.data.remote.TokenStoreLike) =
        SessionManager(
            tokenStore = token,
            apiProvider = { api },
            server = { "https://a.example/" },
            local = id.wangku.app.data.FakeLocalStore(),
        )

    private fun scope(coroutineContext: kotlin.coroutines.CoroutineContext) =
        kotlinx.coroutines.CoroutineScope(coroutineContext)

    @Test
    fun `wrong password maps to a friendly error`() = runBlocking {
        val vm = LoginViewModel(manager(FakeApiForTests(), FakeTokenStore()), scope(coroutineContext))
        vm.onUsername("admin")
        vm.onPassword("salahpassword")
        vm.onSubmit()
        // pump: the Retrofit call hops to OkHttp's IO threads; block until it lands
        var spins = 0
        while (vm.state.value.busy && spins < 500) {
            kotlinx.coroutines.yield()
            Thread.sleep(2)
            spins++
        }
        assertEquals("Incorrect username or password", vm.state.value.errorMessage)
        assertTrue(vm.state.value.busy.not())
    }

    @Test
    fun `empty fields fail locally without calling api`() = runBlocking {
        val api = FakeApiForTests()
        val vm = LoginViewModel(manager(api, FakeTokenStore()))
        vm.onSubmit()
        assertEquals("Username and password are required", vm.state.value.errorMessage)
        assertEquals(0, api.loginCalls)
    }

    @Test
    fun `success switches session to signed in`() = runBlocking {
        val token = FakeTokenStore()
        val session = manager(FakeApiForTests(), token)
        val vm = LoginViewModel(session, scope(coroutineContext))
        vm.onUsername("admin")
        vm.onPassword("demo-admin-25")
        vm.onSubmit()
        var spins2 = 0
        while (vm.state.value.busy && spins2 < 500) {
            kotlinx.coroutines.yield()
            Thread.sleep(2)
            spins2++
        }
        assertEquals("admin", (session.state.value as SessionState.SignedIn).username)
        assertEquals("token-abc", token.token)
    }
}
