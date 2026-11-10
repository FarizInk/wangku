package id.wangku.app

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.material3.Surface
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import id.wangku.app.data.SessionManager
import id.wangku.app.data.SessionState
import id.wangku.app.ui.login.LoginScreen
import id.wangku.app.ui.login.LoginViewModel
import id.wangku.app.ui.theme.LocalGalaxy
import id.wangku.app.ui.theme.ThemeMode
import id.wangku.app.ui.theme.WangkuTheme

class MainActivity : ComponentActivity() {

    private lateinit var session: SessionManager
    private lateinit var app: WangkuApp

    override fun onCreate(savedInstanceState: Bundle?) {
        enableEdgeToEdge()
        super.onCreate(savedInstanceState)
        app = application as WangkuApp
        session = SessionManager(
            tokenStore = app.tokenStore,
            apiProvider = { app.api },
        )
        id.wangku.app.data.sync.SyncWorkerRunner.schedulePeriodic(this)

        setContent {
            val sessionState by session.state.collectAsStateWithLifecycle()
            val themeMode by app.theme.mode.collectAsStateWithLifecycle(ThemeMode.SYSTEM)
            val dark = when (themeMode) {
                ThemeMode.DARK -> true
                ThemeMode.LIGHT -> false
                ThemeMode.SYSTEM -> buildDarkDefault()
            }
            WangkuTheme(dark = dark) {
                val galaxy = LocalGalaxy.current
                Surface(modifier = Modifier.fillMaxSize(), color = galaxy.void) {
                    when (sessionState) {
                        is SessionState.Loading -> {}

                        is SessionState.SignedOut -> LoginScreen(
                            viewModel = LoginViewModel(session),
                            baseUrl = app.tokenStore.baseUrl ?: BuildConfig.BASE_URL,
                        )

                        is SessionState.SignedIn -> {
                            // pull on every app open (spec §10: simple pull)
                            androidx.compose.runtime.LaunchedEffect(Unit) {
                                id.wangku.app.data.sync.SyncWorkerRunner.enqueueNow(this@MainActivity)
                            }
                            AppScaffold(session = session, app = app)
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
