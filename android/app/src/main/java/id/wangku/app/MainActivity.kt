package id.wangku.app

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.material3.Surface
import androidx.compose.runtime.getValue
import androidx.compose.ui.Modifier
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.repeatOnLifecycle
import androidx.lifecycle.viewmodel.compose.viewModel
import id.wangku.app.data.SessionManager
import id.wangku.app.data.SessionState
import id.wangku.app.data.local.replace
import id.wangku.app.ui.login.LoginScreen
import id.wangku.app.ui.login.LoginViewModel
import id.wangku.app.ui.server.ServerViewModel
import id.wangku.app.ui.settings.SignOutViewModel
import id.wangku.app.ui.theme.LocalGalaxy
import id.wangku.app.ui.theme.ThemeMode
import id.wangku.app.ui.theme.WangkuTheme
import kotlinx.coroutines.launch

class MainActivity : ComponentActivity() {

    private lateinit var session: SessionManager
    private lateinit var app: WangkuApp

    /** The month a tapped reminder asks to open; AppScaffold clears it once shown. */
    private val openMonth = kotlinx.coroutines.flow.MutableStateFlow<String?>(null)

    override fun onCreate(savedInstanceState: Bundle?) {
        enableEdgeToEdge()
        super.onCreate(savedInstanceState)
        app = application as WangkuApp
        session = app.session
        // once: after a rotation the same intent would open the month again
        if (savedInstanceState == null) openMonth.value = id.wangku.app.reminder.monthFrom(intent)

        setContent {
            val sessionState by session.state.collectAsStateWithLifecycle()
            val serverVm = viewModel(key = "server") { ServerViewModel(app.servers, app.serverCheck::check) }
            // the activity's, not the Settings screen's: signing out leaves that behind
            val signOutVm = viewModel(key = "sign-out") { SignOutViewModel(session, serverVm::openForm) }
            val themeMode by app.theme.mode.collectAsStateWithLifecycle(ThemeMode.SYSTEM)
            val dark = when (themeMode) {
                ThemeMode.DARK -> true
                ThemeMode.LIGHT -> false
                ThemeMode.SYSTEM -> buildDarkDefault()
            }
            id.wangku.app.ui.motion.ProvideReducedMotion {
            WangkuTheme(dark = dark) {
                val galaxy = LocalGalaxy.current
                val compat by app.compat.state.collectAsStateWithLifecycle()
                // on every open and every return to the app: does this app still fit its server?
                androidx.compose.runtime.LaunchedEffect(Unit) {
                    repeatOnLifecycle(Lifecycle.State.STARTED) { app.compat.refresh() }
                }
                Surface(modifier = Modifier.fillMaxSize(), color = galaxy.void) {
                    when {
                        // before sign-in too: an app the server refuses can't sign in
                        compat.locked -> Locked(compat, sessionState is SessionState.SignedIn, serverVm, signOutVm)

                        sessionState is SessionState.SignedOut -> LoginScreen(
                            viewModel = viewModel(key = "login") { LoginViewModel(session) },
                            serverViewModel = serverVm,
                        )

                        else -> {
                            AskForNotificationsOnce(app.reminders)
                            // on every open, and every return to the app: send, pull
                            // what other devices changed, refresh the categories
                            androidx.compose.runtime.LaunchedEffect(Unit) {
                                repeatOnLifecycle(Lifecycle.State.STARTED) {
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
                            }
                            AppScaffold(session = session, app = app, serverVm = serverVm, signOut = signOutVm, openMonth = openMonth)
                        }
                    }
                }
            }
            }
        }
    }

    /** The lock screen, with the sign-out questions and (signed out) the server dialog. */
    @androidx.compose.runtime.Composable
    private fun Locked(compat: id.wangku.app.compat.Compat, signedIn: Boolean, serverVm: ServerViewModel, signOutVm: SignOutViewModel) {
        val server by serverVm.state.collectAsStateWithLifecycle()
        val step by signOutVm.step.collectAsStateWithLifecycle()
        val unsent = rememberUnsentRows(app)
        id.wangku.app.ui.compat.LockScreen(
            compat = compat,
            host = id.wangku.app.ui.server.shortAddress(server.address),
            current = BuildConfig.VERSION_NAME,
            signedIn = signedIn,
            unsent = unsent,
            working = step == id.wangku.app.ui.settings.SignOutStep.Working,
            onDownload = { url -> openLink(url) },
            onChangeServer = { if (signedIn) signOutVm.changeServer() else serverVm.openForm() },
            onLogOut = signOutVm::logOut,
        )
        id.wangku.app.ui.settings.SignOutDialogs(step, server.address, unsent, signOutVm::confirm, signOutVm::cancel)
        if (server.formOpen) id.wangku.app.ui.server.ServerForm(serverVm, server)
    }

    private fun openLink(url: String) {
        startActivity(android.content.Intent(android.content.Intent.ACTION_VIEW, android.net.Uri.parse(url)))
    }

    // singleTop: a reminder tapped while the app is open lands here
    override fun onNewIntent(intent: android.content.Intent) {
        super.onNewIntent(intent)
        id.wangku.app.reminder.monthFrom(intent)?.let { openMonth.value = it }
    }

    private fun buildDarkDefault(): Boolean =
        (resources.configuration.uiMode and
            android.content.res.Configuration.UI_MODE_NIGHT_MASK) ==
            android.content.res.Configuration.UI_MODE_NIGHT_YES
}

/** Android 13 and up: ask once, after the first sign-in, whatever the answer. */
@androidx.compose.runtime.Composable
private fun AskForNotificationsOnce(reminders: id.wangku.app.reminder.ReminderPrefs) {
    if (android.os.Build.VERSION.SDK_INT < android.os.Build.VERSION_CODES.TIRAMISU) return
    val asked by reminders.asked.collectAsStateWithLifecycle(initialValue = true)
    val scope = androidx.compose.runtime.rememberCoroutineScope()
    val launcher = androidx.activity.compose.rememberLauncherForActivityResult(
        androidx.activity.result.contract.ActivityResultContracts.RequestPermission(),
    ) { _ -> scope.launch { reminders.markAsked() } }
    androidx.compose.runtime.LaunchedEffect(asked) {
        if (!asked) launcher.launch(android.Manifest.permission.POST_NOTIFICATIONS)
    }
}
