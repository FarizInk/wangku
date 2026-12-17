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
import id.wangku.app.data.local.replace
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
            // a sync that ran while signed out leaves a 401 behind; clear it so
            // the "401 → sign out" effect doesn't undo this login
            onSignedIn = { app.syncEngine.reset() },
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
            id.wangku.app.ui.motion.ProvideReducedMotion {
            WangkuTheme(dark = dark) {
                val galaxy = LocalGalaxy.current
                Surface(modifier = Modifier.fillMaxSize(), color = galaxy.void) {
                    when (sessionState) {
                        is SessionState.Loading -> {}

                        is SessionState.SignedOut -> {
                            val loginVm: id.wangku.app.ui.login.LoginViewModel =
                                androidx.lifecycle.viewmodel.compose.viewModel(
                                    key = "login",
                                    initializer = { id.wangku.app.ui.login.LoginViewModel(session) },
                                )
                            LoginScreen(
                                viewModel = loginVm,
                                baseUrl = app.tokenStore.baseUrl ?: BuildConfig.BASE_URL,
                            )
                        }

                        is SessionState.SignedIn -> {
                            // pull on every app open (spec §10: simple pull) + category refresh
                            androidx.compose.runtime.LaunchedEffect(Unit) {
                                id.wangku.app.data.sync.SyncWorkerRunner.enqueueNow(this@MainActivity)
                                try {
                                    val cats = mutableListOf<id.wangku.app.domain.CategoryRecord>()
                                    for (arah in listOf("out", "in")) {
                                        app.api.categories(arah).categories.forEach {
                                            cats.add(
                                                id.wangku.app.domain.CategoryRecord(
                                                    id = it.id, arah = it.arah, nama = it.nama, mine = it.mine,
                                                ),
                                            )
                                        }
                                    }
                                    app.db.categoryDao().replace(cats)
                                } catch (_: Exception) {
                                    // offline: picker falls back to whatever Room already has
                                }
                            }
                            AppScaffold(session = session, app = app)
                        }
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
