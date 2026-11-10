package id.wangku.app

import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.Spacer
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Add
import androidx.compose.material.icons.filled.CalendarMonth
import androidx.compose.material.icons.filled.CenterFocusStrong
import androidx.compose.material.icons.filled.Home
import androidx.compose.material.icons.filled.Settings
import androidx.compose.material3.ExtendedFloatingActionButton
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.NavigationBar
import androidx.compose.material3.NavigationBarItem
import androidx.compose.material3.Scaffold
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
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
import id.wangku.app.ui.recap.RecapPane
import id.wangku.app.ui.settings.SettingsScreen
import id.wangku.app.ui.home.HomeScreen
import id.wangku.app.ui.home.HomeViewModel
import id.wangku.app.data.local.observeAll
import id.wangku.app.data.local.observeMonth
import id.wangku.app.data.local.observeSummary
import id.wangku.app.ui.theme.LocalGalaxy
import kotlinx.coroutines.flow.map
import kotlinx.coroutines.launch
import okhttp3.MediaType.Companion.toMediaTypeOrNull
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import id.wangku.app.domain.toDomain

/**
 * Bottom nav (design/04 Android branch): Home / Recap / Scan + FAB Add.
 * Route containers wire the manual DI graph to ViewModels in one place.
 */
@Composable
fun AppScaffold(session: SessionManager, app: WangkuApp) {
    val nav = rememberNavController()
    val galaxy = LocalGalaxy.current
    // sync failures surface as a small caption under the top bar (design/05)
    val syncState by app.syncEngine.state.collectAsStateWithLifecycle()
    val syncCaption = when (val st = syncState) {
        is id.wangku.app.data.sync.SyncState.Syncing -> "Syncing…"
        is id.wangku.app.data.sync.SyncState.Error -> "Sync failed — will retry"
        else -> null
    }
    // 401 (expired token) → sign out instead of failing silently
    androidx.compose.runtime.LaunchedEffect(syncState) {
        val st = syncState
        if (st is id.wangku.app.data.sync.SyncState.Error) {
            val message = st.message
            if (message != null && (message.contains("401") || message.contains("unauthorized", ignoreCase = true))) {
                session.logout()
            }
        }
    }
    val backStack by nav.currentBackStackEntryAsState()
    val currentRoute = backStack?.destination?.route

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
                            if (currentRoute != route) nav.navigate(route) {
                                popUpTo("home") { saveState = true }
                                launchSingleTop = true
                                restoreState = true
                            }
                        },
                        icon = { Icon(icon, contentDescription = label) },
                        label = { Text(label) },
                    )
                }
            }
        },
        floatingActionButton = {
            // FAB only on Home — the editor owns the bottom edge with its Save button
            if (currentRoute == "home") {
                ExtendedFloatingActionButton(
                    onClick = { nav.navigate("editor/new") },
                    containerColor = galaxy.brand,
                    contentColor = androidx.compose.ui.graphics.Color.White,
                ) {
                    Icon(Icons.Filled.Add, contentDescription = "Add transaction")
                }
            }
        },
        topBar = {
            Row(
                modifier = Modifier.fillMaxWidth(),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Text("Wangku", modifier = Modifier.padding(16.dp), color = galaxy.brand)
                Spacer(modifier = Modifier.weight(1f))
                IconButton(onClick = { nav.navigate("settings") }) {
                    Icon(Icons.Filled.Settings, contentDescription = "Settings", tint = galaxy.soft)
                }
            }
        },
    ) { padding ->
        Box(modifier = Modifier.padding(padding)) {
            NavHost(nav, startDestination = "home") {
                composable("home") { HomeRoute(nav, app, syncCaption) }
                composable("recap") { RecapRoute(app) }
                composable("scan") { ScanRoute(app, nav) }
                composable("settings") { SettingsRoute(session, app) }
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
    HomeScreen(
        viewModel = model,
        syncCaption = syncCaption,
        onEdit = { id -> nav.navigate("editor/$id") },
        onDelete = { rec ->
            kotlinx.coroutines.CoroutineScope(kotlinx.coroutines.Dispatchers.Main).launch {
                deleteCase(rec)
            }
        },
        onAdd = { nav.navigate("editor/new") },
    )
}

@Composable
fun RecapRoute(app: WangkuApp) {
    val dao = app.db.transactionDao()
    val categoryDao = app.db.categoryDao()
    // observe 6 months
    val months = remember { id.wangku.app.ui.recap.RecapMath.lastMonths(id.wangku.app.domain.MonthCursor.current(), 6) }
    RecapPane(
        months = months,
        observeMonth = { m -> dao.observeSummary(m) },
        observeTransactions = { m -> dao.observeMonth(m) },
        categoryNamesFlow = categoryDao.observeAllRows().map { list -> list.map { row -> row.id to row.nama }.toMap() },
    )
}

@Composable
fun ScanRoute(app: WangkuApp, nav: NavHostController) {
    val context = androidx.compose.ui.platform.LocalContext.current
    val pipeline = remember {
        id.wangku.app.data.photo.PhotoPipeline(context) { file ->
            val body = okhttp3.MultipartBody.Part.createFormData(
                "photo",
                file.name,
                okhttp3.RequestBody.create(
                    "image/jpeg".toMediaTypeOrNull()!!,
                    file.readBytes(),
                ),
            )
            app.api.scan(body).photoId
        }
    }
    val viewModel = remember { id.wangku.app.ui.scan.ScanViewModel(app.api, pipeline) }
    val state by viewModel.state.collectAsStateWithLifecycle()

    id.wangku.app.ui.scan.ScanScreen(
        state = state,
        onCapture = { file -> viewModel.onCaptured(file) },
        onFallback = { photoPath -> nav.navigate("editor/scan-fallback/" + java.net.URLEncoder.encode(photoPath, "UTF-8")) },
    )
    // navigate to the editor once a scan result lands
    androidx.compose.runtime.LaunchedEffect(state) {
        val s = state
        if (s is id.wangku.app.ui.scan.ScanUiState.Done) {
            val draftJson = java.net.URLEncoder.encode(
                Json.moshi.adapter(id.wangku.app.data.remote.ScanResponse::class.java).toJson(s.result.response),
                "UTF-8",
            )
            nav.navigate("editor/scan-" + draftJson)
        }
    }
}

private object Json {
    val moshi = id.wangku.app.data.remote.ApiClient.moshi
}

@Composable
fun SettingsRoute(session: SessionManager, app: WangkuApp) {
    val themeMode by app.theme.mode.collectAsStateWithLifecycle(
        initialValue = id.wangku.app.ui.theme.ThemeMode.SYSTEM,
    )
    val scope = androidx.compose.runtime.rememberCoroutineScope()
    SettingsScreen(
        username = app.tokenStore.username ?: "user",
        baseUrl = app.tokenStore.baseUrl ?: BuildConfig.BASE_URL,
        themeMode = themeMode,
        onBaseUrlChange = { app.tokenStore.baseUrl = it },
        onThemeModeChange = { mode -> scope.launch { app.theme.setMode(mode) } },
        onSignOut = {
            session.logout()
        },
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
                photoLocalPath = java.net.URLDecoder.decode(modeArg.removePrefix("scan-fallback/"), "UTF-8"),
            )
            modeArg.startsWith("scan-") -> {
                val json = java.net.URLDecoder.decode(modeArg.removePrefix("scan-"), "UTF-8")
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
    EditorScreen(
        viewModel = model,
        title = when (mode) {
            is EditorMode.Edit -> "Edit transaction"
            EditorMode.New -> "Add transaction"
            is EditorMode.ReviewScan -> "Review receipt"
        },
        onSaved = { nav.popBackStack() },
        onDelete = {
            (model.record())?.let { rec ->
                // fire-and-forget: the row disappears and syncs on the next cycle
                kotlinx.coroutines.CoroutineScope(kotlinx.coroutines.Dispatchers.Main).launch {
                    id.wangku.app.data.sync.SoftDeleteUseCase(
                        app.db.transactionDao(),
                        app.db.outboxDao(),
                    )(rec)
                }
                nav.popBackStack()
            }
        },
        canDelete = mode is EditorMode.Edit,
        onPickPhoto = { },
    )
}
