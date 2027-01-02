package id.wangku.app

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.CalendarMonth
import androidx.compose.material.icons.filled.CenterFocusStrong
import androidx.compose.material.icons.filled.Home
import androidx.compose.material.icons.filled.Settings
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.NavigationBar
import androidx.compose.material3.NavigationBarItem
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.setValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import androidx.navigation.NavHostController
import androidx.navigation.NavType
import androidx.navigation.compose.NavHost
import androidx.navigation.compose.composable
import androidx.navigation.compose.currentBackStackEntryAsState
import androidx.navigation.compose.rememberNavController
import androidx.navigation.navArgument
import id.wangku.app.data.SessionManager
import id.wangku.app.ui.editor.EditorMode
import id.wangku.app.ui.editor.EditorScreen
import id.wangku.app.ui.editor.EditorViewModel
import id.wangku.app.ui.recap.RecapScreen
import id.wangku.app.ui.recap.RecapViewModel
import id.wangku.app.data.sync.SyncWorkerRunner
import id.wangku.app.ui.components.entries
import id.wangku.app.ui.server.ServerViewModel
import id.wangku.app.ui.settings.SettingsScreen
import id.wangku.app.ui.settings.SignOutViewModel
import id.wangku.app.ui.home.HomeScreen
import id.wangku.app.ui.home.HomeViewModel
import id.wangku.app.data.local.observeAll
import id.wangku.app.data.local.observeMonth
import id.wangku.app.data.local.observeSummary
import id.wangku.app.ui.theme.LocalGalaxy
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.launch
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import id.wangku.app.domain.toDomain

/**
 * Bottom nav (design/04 Android branch): Home / Recap / Scan (Home draws its own Add FAB).
 * Route containers wire the manual DI graph to ViewModels in one place.
 */
@Composable
fun AppScaffold(
    session: SessionManager,
    app: WangkuApp,
    serverVm: ServerViewModel,
    signOut: SignOutViewModel,
    openMonth: kotlinx.coroutines.flow.MutableStateFlow<String?>,
) {
    val nav = rememberNavController()
    val monthToOpen by openMonth.collectAsStateWithLifecycle()
    androidx.compose.runtime.LaunchedEffect(monthToOpen) {
        val month = monthToOpen ?: return@LaunchedEffect
        nav.navigate("recap?month=$month") {
            popUpTo("home")
            launchSingleTop = true
        }
        openMonth.value = null
    }
    val galaxy = LocalGalaxy.current
    // sync failures surface as a small caption under the top bar (design/05)
    val syncState by app.syncEngine.state.collectAsStateWithLifecycle()
    val unsentFlow = remember { app.db.outboxDao().unsentEntries() }
    val unsent by unsentFlow.collectAsStateWithLifecycle(initialValue = 0)
    val waiting = if (unsent > 0) "${entries(unsent)} waiting to be sent" else null
    val syncCaption = when (syncState) {
        is id.wangku.app.data.sync.SyncState.Syncing -> "Syncing…"
        is id.wangku.app.data.sync.SyncState.Error ->
            listOfNotNull("Sync failed, will retry", waiting).joinToString(" · ")
        else -> waiting
    }
    // 401 (expired token) → sign out instead of failing silently
    androidx.compose.runtime.LaunchedEffect(syncState) {
        val st = syncState
        if (st is id.wangku.app.data.sync.SyncState.Error) {
            if (st.expired) session.expire()
        }
    }
    val backStack by nav.currentBackStackEntryAsState()
    // "recap?month={month}" is still the Recap tab
    val currentRoute = backStack?.destination?.route?.substringBefore("?")

    val destinations = listOf(
        Triple("home", Icons.Filled.Home, "Home"),
        Triple("recap", Icons.Filled.CalendarMonth, "Recap"),
        Triple("scan", Icons.Filled.CenterFocusStrong, "Scan"),
    )

    Scaffold(
        containerColor = galaxy.void,
        bottomBar = {
            NavigationBar(containerColor = galaxy.surface) {
                destinations.forEach { (route, icon, label) ->
                    NavigationBarItem(
                        selected = currentRoute == route,
                        onClick = {
                            when {
                                currentRoute == route -> {}
                                // home is always at the bottom of the stack; navigating to it
                                // would restore what was open above it, such as Settings
                                route == "home" -> nav.popBackStack("home", inclusive = false)
                                else -> nav.navigate(route) {
                                    popUpTo("home") { saveState = true }
                                    launchSingleTop = true
                                    restoreState = true
                                }
                            }
                        },
                        icon = { Icon(icon, contentDescription = label) },
                        label = { Text(label) },
                    )
                }
            }
        },
        topBar = {
            Row(
                // edge to edge: the bar starts below the status bar
                modifier = Modifier.fillMaxWidth().statusBarsPadding(),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Text("Wangku", modifier = Modifier.padding(16.dp), color = galaxy.brand)
                Spacer(modifier = Modifier.weight(1f))
                IconButton(onClick = {
                    // straight above home: opened from a tab, Settings would be saved into
                    // that tab's state and come back each time the tab is tapped
                    nav.navigate("settings") {
                        popUpTo("home") { saveState = true }
                        launchSingleTop = true
                    }
                }) {
                    Icon(Icons.Filled.Settings, contentDescription = "Settings", tint = galaxy.soft)
                }
            }
        },
    ) { padding ->
        Box(modifier = Modifier.padding(padding)) {
            NavHost(nav, startDestination = "home") {
                composable("home") { HomeRoute(nav, app, syncCaption) }
                composable(
                    route = "recap?month={month}",
                    arguments = listOf(navArgument("month") { type = NavType.StringType; nullable = true }),
                ) { entry -> RecapRoute(app, entry.arguments?.getString("month")) }
                composable("scan") { ScanRoute(app, nav) }
                composable("settings") { SettingsRoute(app, serverVm, signOut) }
                composable(
                    route = "editor/{modeArg}",
                    arguments = listOf(navArgument("modeArg") { type = NavType.StringType }),
                ) { entry ->
                    EditorRoute(app, nav, entry.arguments?.getString("modeArg") ?: "new")
                }
            }
        }
    }
}

@Composable
fun HomeRoute(nav: NavHostController, app: WangkuApp, syncCaption: String? = null) {
    val dao = app.db.transactionDao()
    val categoryDao = app.db.categoryDao()
    // manual graph wiring — no DI framework (plan architecture)
    val model = remember {
        HomeViewModel(
            observeMonth = { dao.observeMonth(it) },
            observeSummary = { dao.observeSummary(it) },
            categoryNames = categoryDao.observeAll().map { list -> list.associate { it.id to it.nama } },
        )
    }
    val deleteCase = remember { id.wangku.app.data.sync.SoftDeleteUseCase(dao, app.db.outboxDao()) }
    val compat by app.compat.state.collectAsStateWithLifecycle()
    val dismissed by app.compat.dismissed.collectAsStateWithLifecycle()
    val context = androidx.compose.ui.platform.LocalContext.current
    val update = (compat as? id.wangku.app.compat.Compat.UpdateAvailable)?.takeIf { it.version != dismissed }
    HomeScreen(
        viewModel = model,
        syncCaption = syncCaption,
        banner = update?.let { offer ->
            {
                id.wangku.app.ui.compat.UpdateBanner(
                    version = offer.version,
                    current = BuildConfig.VERSION_NAME,
                    onDownload = {
                        context.startActivity(
                            android.content.Intent(android.content.Intent.ACTION_VIEW, android.net.Uri.parse(offer.apkUrl)),
                        )
                    },
                    onDismiss = { app.compat.dismiss(offer.version) },
                )
            }
        },
        onEdit = { id -> nav.navigate("editor/$id") },
        onDelete = { rec ->
            kotlinx.coroutines.CoroutineScope(kotlinx.coroutines.Dispatchers.Main).launch {
                deleteCase(rec)
                SyncWorkerRunner.enqueueNow(app)
            }
        },
        onAdd = { nav.navigate("editor/new") },
    )
}

@Composable
fun RecapRoute(app: WangkuApp, month: String?) {
    val dao = app.db.transactionDao()
    val viewModel = androidx.lifecycle.viewmodel.compose.viewModel(key = "recap") {
        RecapViewModel(
            start = month ?: id.wangku.app.domain.MonthCursor.current(),
            observeMonth = { m -> dao.observeMonth(m) },
            names = app.db.categoryDao().observeAllRows().map { list -> list.associate { it.id to it.nama } },
        )
    }
    // a reminder opens the Recap on its month, also when the Recap is already there
    androidx.compose.runtime.LaunchedEffect(month) { month?.let(viewModel::show) }
    val state by viewModel.state.collectAsStateWithLifecycle()
    RecapScreen(
        state = state,
        onPrevious = viewModel::previousMonth,
        onNext = viewModel::nextMonth,
        onShow = viewModel::show,
    )
}

@Composable
fun ScanRoute(app: WangkuApp, nav: NavHostController) {
    val context = androidx.compose.ui.platform.LocalContext.current
    val pipeline = remember { id.wangku.app.data.photo.PhotoPipeline(context) }
    val viewModel = remember { id.wangku.app.ui.scan.ScanViewModel(app.api, pipeline) }
    val state by viewModel.state.collectAsStateWithLifecycle()

    id.wangku.app.ui.scan.ScanScreen(
        state = state,
        onCapture = { file -> viewModel.onCaptured(file) },
        onFallback = { photoPath -> nav.navigate(editorRoute("scan-fallback/$photoPath")) },
    )
    // navigate to the editor once a scan result lands
    androidx.compose.runtime.LaunchedEffect(state) {
        val s = state
        if (s is id.wangku.app.ui.scan.ScanUiState.Done) {
            val draftJson =
                Json.moshi.adapter(id.wangku.app.data.remote.ScanResponse::class.java).toJson(s.result.response)
            nav.navigate(editorRoute("scan-$draftJson"))
        }
    }
}

/**
 * The editor's route: the whole argument is one encoded path segment, which
 * navigation decodes once — a "/" or "%" in it would otherwise not match.
 */
private fun editorRoute(modeArg: String) = "editor/" + android.net.Uri.encode(modeArg)

private object Json {
    val moshi = id.wangku.app.data.remote.ApiClient.moshi
}

@Composable
fun SettingsRoute(app: WangkuApp, serverVm: ServerViewModel, signOut: SignOutViewModel) {
    val themeMode by app.theme.mode.collectAsStateWithLifecycle(
        initialValue = id.wangku.app.ui.theme.ThemeMode.SYSTEM,
    )
    val scope = androidx.compose.runtime.rememberCoroutineScope()
    val step by signOut.step.collectAsStateWithLifecycle()
    val server by serverVm.state.collectAsStateWithLifecycle()
    androidx.lifecycle.compose.LifecycleStartEffect(serverVm) {
        serverVm.recheck()
        onStopOrDispose {}
    }
    val answer by app.compat.answer.collectAsStateWithLifecycle()
    val serverVersion = (answer as? id.wangku.app.compat.ServerAnswer.Known)?.version
    val unsent = rememberUnsentRows(app)
    val context = androidx.compose.ui.platform.LocalContext.current
    val reminderOn by app.reminders.enabled.collectAsStateWithLifecycle(initialValue = true)
    var notificationsAllowed by androidx.compose.runtime.remember { androidx.compose.runtime.mutableStateOf(true) }
    // checked again on every return: the user may have just changed it in system settings
    androidx.lifecycle.compose.LifecycleResumeEffect(Unit) {
        notificationsAllowed = androidx.core.app.NotificationManagerCompat.from(context).areNotificationsEnabled()
        onPauseOrDispose {}
    }
    SettingsScreen(
        username = app.tokenStore.username ?: "user",
        server = server,
        signOut = step,
        themeMode = themeMode,
        reminderOn = reminderOn,
        notificationsAllowed = notificationsAllowed,
        version = BuildConfig.VERSION_NAME,
        serverVersion = serverVersion,
        unsent = unsent,
        onRecheck = serverVm::recheck,
        onChangeServer = signOut::changeServer,
        onThemeModeChange = { mode -> scope.launch { app.theme.setMode(mode) } },
        onReminderChange = { on -> scope.launch { app.reminders.setEnabled(on) } },
        onOpenNotificationSettings = {
            context.startActivity(
                android.content.Intent(android.provider.Settings.ACTION_APP_NOTIFICATION_SETTINGS)
                    .putExtra(android.provider.Settings.EXTRA_APP_PACKAGE, context.packageName),
            )
        },
        onLogOut = signOut::logOut,
        onConfirm = signOut::confirm,
        onCancel = signOut::cancel,
    )
}

@Composable
fun EditorRoute(app: WangkuApp, nav: NavHostController, modeArg: String) {
    val mode = remember(modeArg) {
        when {
            modeArg == "new" -> EditorMode.New
            modeArg.startsWith("scan-fallback/") -> EditorMode.ReviewScan(
                draft = id.wangku.app.domain.ScanDraft(
                    arah = "out", tanggal = null, total = null, merchant = null,
                    metodeBayar = null, items = emptyList(),
                ),
                photoId = null,
                photoLocalPath = modeArg.removePrefix("scan-fallback/"),
            )
            modeArg.startsWith("scan-") -> {
                val json = modeArg.removePrefix("scan-")
                val parsed = Json.moshi
                    .adapter(id.wangku.app.data.remote.ScanResponse::class.java)
                    .fromJson(json)
                val response = parsed ?: id.wangku.app.data.remote.ScanResponse(
                    draft = id.wangku.app.data.remote.ScanDraftJson(null, null, null, null, null, emptyList()),
                    photoId = "",
                    warnings = emptyList(),
                )
                EditorMode.ReviewScan(
                    draft = response.toDomain(),
                    photoLocalPath = null,
                )
            }
            else -> EditorMode.Edit(modeArg)
        }
    }
    val categoryDao = app.db.categoryDao()
    val model: EditorViewModel = androidx.lifecycle.viewmodel.compose.viewModel(
        key = "editor-$modeArg",
        initializer = {
            EditorViewModel(
                mode = mode,
                txs = app.db.transactionDao(),
                categories = categoryDao,
                outbox = app.db.outboxDao(),
                sessionToken = { app.tokenStore.token },
                createCategoryRemote = { arah, nama ->
                    try {
                        app.api.createCategory(
                            id.wangku.app.data.remote.NewCategoryRequest(arah, nama),
                        ).body()?.id
                    } catch (_: Exception) {
                        null
                    }
                },
            )
        },
    )
    val context = androidx.compose.ui.platform.LocalContext.current
    val pipeline = remember { id.wangku.app.data.photo.PhotoPipeline(context) }
    // the system photo picker: no storage permission needed
    val pickPhoto = androidx.activity.compose.rememberLauncherForActivityResult(
        androidx.activity.result.contract.ActivityResultContracts.PickVisualMedia(),
    ) { uri ->
        if (uri != null) model.attachPhoto { pipeline.storeJpeg(uri).absolutePath }
    }
    EditorScreen(
        viewModel = model,
        title = when (mode) {
            is EditorMode.Edit -> "Edit transaction"
            EditorMode.New -> "Add transaction"
            is EditorMode.ReviewScan -> "Review receipt"
        },
        onSaved = {
            // goes out now, or as soon as there is a network
            SyncWorkerRunner.enqueueNow(app)
            nav.popBackStack()
        },
        onDelete = {
            (model.record())?.let { rec ->
                // fire-and-forget: the row disappears and syncs on the next cycle
                kotlinx.coroutines.CoroutineScope(kotlinx.coroutines.Dispatchers.Main).launch {
                    id.wangku.app.data.sync.SoftDeleteUseCase(
                        app.db.transactionDao(),
                        app.db.outboxDao(),
                    )(rec)
                    SyncWorkerRunner.enqueueNow(app)
                }
                nav.popBackStack()
            }
        },
        canDelete = mode is EditorMode.Edit,
        onPickPhoto = {
            pickPhoto.launch(
                androidx.activity.result.PickVisualMediaRequest(
                    androidx.activity.result.contract.ActivityResultContracts.PickVisualMedia.ImageOnly,
                ),
            )
        },
    )
}

/** The entries the server doesn't have yet, for the sign-out and lock screens. */
@Composable
fun rememberUnsentRows(app: WangkuApp): List<id.wangku.app.ui.compat.UnsentRow> {
    val rows = remember {
        kotlinx.coroutines.flow.combine(
            app.db.outboxDao().unsentRows(),
            app.db.categoryDao().observeAllRows().map { list -> list.associate { it.id to it.nama } },
        ) { entities, names -> id.wangku.app.ui.compat.unsentRows(entities, names) }
    }
    val list by rows.collectAsStateWithLifecycle(initialValue = emptyList())
    return list
}
