package id.wangku.app

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.padding
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import id.wangku.app.data.SessionManager
import id.wangku.app.data.SessionState
import id.wangku.app.data.remote.ApiClient
import id.wangku.app.data.remote.ApiService
import id.wangku.app.data.remote.TokenStore
import id.wangku.app.ui.login.LoginScreen
import id.wangku.app.ui.login.LoginViewModel
import id.wangku.app.ui.theme.LocalGalaxy
import id.wangku.app.ui.theme.ThemeController
import id.wangku.app.ui.theme.ThemeMode
import id.wangku.app.ui.theme.WangkuTheme

/**
 * Root activity — resolves Login vs the app scaffold from SessionState.
 * The full NavHost lands with Task 7's Home; a placeholder covers the routes.
 */
class MainActivity : ComponentActivity() {

    private lateinit var session: SessionManager
    private lateinit var theme: ThemeController

    override fun onCreate(savedInstanceState: Bundle?) {
        enableEdgeToEdge()
        super.onCreate(savedInstanceState)

        val tokenStore = TokenStore(this)
        val api by lazy {
            ApiClient.create(
                baseUrl = tokenStore.baseUrl ?: BuildConfig.BASE_URL,
                client = ApiClient.okHttp(tokenProvider = { tokenStore.token }),
            )
        }
        val provider: () -> ApiService = { api }
        session = SessionManager(tokenStore, provider)
        theme = ThemeController(this)

        setContent {
            val sessionState by session.state.collectAsStateWithLifecycle()
            val themeMode by theme.mode.collectAsStateWithLifecycle(ThemeMode.SYSTEM)
            val dark = when (themeMode) {
                ThemeMode.DARK -> true
                ThemeMode.LIGHT -> false
                ThemeMode.SYSTEM -> buildDarkDefault()
            }
            WangkuTheme(dark = dark) {
                val galaxy = LocalGalaxy.current
                Surface(modifier = Modifier.fillMaxSize(), color = galaxy.void) {
                    when (sessionState) {
                        SessionState.Loading -> Box {}
                        is SessionState.SignedOut -> LoginScreen(
                            viewModel = LoginViewModel(session),
                            baseUrl = tokenStore.baseUrl ?: BuildConfig.BASE_URL,
                        )
                        is SessionState.SignedIn -> Box(
                            modifier = Modifier
                                .fillMaxSize()
                                .padding(androidx.compose.ui.unit.Dp(16f)),
                        ) {
                            Text("Home placeholder — Task 7", color = galaxy.ink)
                        }
                    }
                }
            }
        }
    }

    private fun buildDarkDefault(): Boolean =
        (resources.configuration.uiMode and
            android.content.res.Configuration.UI_MODE_NIGHT_MASK) ==
            android.content.res.Configuration.UI_MODE_NIGHT_YES
}
