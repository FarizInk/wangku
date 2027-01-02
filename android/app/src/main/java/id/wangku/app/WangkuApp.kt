package id.wangku.app

import android.app.Application
import android.net.ConnectivityManager
import android.net.NetworkCapabilities
import androidx.room.Room
import com.squareup.moshi.Moshi
import id.wangku.app.data.SessionManager
import id.wangku.app.data.local.CategoryDao
import id.wangku.app.data.local.OutboxDao
import id.wangku.app.data.local.RoomLocalStore
import id.wangku.app.data.local.SyncDao
import id.wangku.app.data.local.TransactionDao
import id.wangku.app.data.local.WangkuDb
import id.wangku.app.data.remote.ApiClient
import id.wangku.app.data.remote.ApiService
import id.wangku.app.data.remote.ServerCheck
import id.wangku.app.data.remote.Servers
import id.wangku.app.data.remote.TokenStore
import id.wangku.app.data.remote.TxJson
import id.wangku.app.data.remote.photoPart
import id.wangku.app.data.sync.SyncEngine
import id.wangku.app.data.sync.SyncWorkerRunner
import id.wangku.app.ui.theme.ThemeController
import id.wangku.app.data.SessionState
import id.wangku.app.reminder.MonthlyReminder
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.distinctUntilChanged
import kotlinx.coroutines.launch
import kotlinx.coroutines.withTimeoutOrNull
import java.io.File

/** Application graph root — manual DI (no framework; see plan architecture). */
class WangkuApp : Application() {

    lateinit var tokenStore: TokenStore
        private set
    lateinit var db: WangkuDb
        private set
    lateinit var servers: Servers
        private set
    lateinit var serverCheck: ServerCheck
        private set
    lateinit var session: SessionManager
        private set
    lateinit var compat: id.wangku.app.compat.CompatMonitor
        private set

    private var client: Pair<String, ApiService>? = null

    /** The API of the current server, rebuilt when the address changes. */
    val api: ApiService
        @Synchronized get() {
            val address = servers.address.value
            client?.let { (built, service) -> if (built == address) return service }
            val http = ApiClient.okHttp(
                tokenProvider = { tokenStore.token },
                version = BuildConfig.VERSION_NAME,
                onUpdateRequired = { min -> compat.updateRequired(address, min) },
            )
            return ApiClient.create(address, http)
                .also { client = address to it }
        }

    lateinit var theme: ThemeController
        private set
    lateinit var syncEngine: SyncEngine
        private set

    lateinit var reminders: id.wangku.app.reminder.ReminderPrefs
        private set

    private val appScope = kotlinx.coroutines.CoroutineScope(kotlinx.coroutines.SupervisorJob() + kotlinx.coroutines.Dispatchers.Default)

    private fun transactionDao(): TransactionDao = db.transactionDao()
    private fun categoryDao(): CategoryDao = db.categoryDao()

    override fun onCreate() {
        super.onCreate()
        // Robolectric unit tests cannot touch AndroidKeyStore/EncryptedPrefs —
        // the graph stays dormant there (photo/mapper tests never touch it).
        if (isUnderRobolectric()) return
        tokenStore = TokenStore(this)
        db = Room.databaseBuilder(this, WangkuDb::class.java, "wangku.db")
            // version 1 was never released; from 2 on phones hold unsent entries,
            // so a schema change needs a real migration
            .fallbackToDestructiveMigrationFrom(1)
            .build()
        servers = Servers(tokenStore, BuildConfig.BASE_URL)
        serverCheck = ServerCheck(hasNetwork = ::hasNetwork)
        val versionClient = id.wangku.app.compat.versionClient()
        compat = id.wangku.app.compat.CompatMonitor(
            appVersion = BuildConfig.VERSION_NAME,
            minServer = id.wangku.app.compat.MIN_SERVER,
            address = servers.address,
            fetch = { address -> id.wangku.app.compat.fetchServerAnswer(versionClient, address) },
            store = id.wangku.app.compat.CompatStore(this),
            scope = appScope,
        )
        // a new server is asked at once; MainActivity asks again on every open
        appScope.launch { servers.address.collect { compat.refresh() } }
        theme = ThemeController(this)
        syncEngine = SyncEngine(
            api = { api },
            txs = db.transactionDao(),
            outbox = db.outboxDao(),
            syncDao = db.syncDao(),
            adapterFactory = { ApiClient.txAdapter },
            signedIn = { tokenStore.token != null },
            // ask first: pushing to a server the app doesn't fit (or that refuses it) does harm or nothing
            compatible = {
                withTimeoutOrNull(COMPAT_CHECK_MS) { compat.refresh() }
                !compat.current().locked
            },
            // /api/scan is the server's one photo upload; its draft is ignored here
            uploadPhoto = { file -> api.scan(photoPart(file)).photoId.ifEmpty { error("no photo id") } },
        )
        session = SessionManager(
            tokenStore = tokenStore,
            apiProvider = { api },
            server = { servers.address.value },
            local = RoomLocalStore(db, File(filesDir, "receipts")),
            sync = {
                SyncWorkerRunner.cancel(this)
                withTimeoutOrNull(SIGN_OUT_SYNC_MS) { syncEngine.syncNow() }
            },
            exclusively = { block ->
                SyncWorkerRunner.cancel(this)
                syncEngine.exclusively(block)
            },
            resumeSync = { SyncWorkerRunner.enqueueNow(this) },
            // a sync that ran while signed out leaves a 401 behind; clear it so
            // the "401 → sign out" effect doesn't undo this login
            onSignedIn = { syncEngine.reset() },
        )
        SyncWorkerRunner.cancelPeriodic(this)
        reminders = id.wangku.app.reminder.ReminderPrefs(this)
        // the monthly reminder is set while someone is signed in with the switch on
        appScope.launch {
            combine(session.state, reminders.enabled) { state, on -> state is SessionState.SignedIn && on }
                .distinctUntilChanged()
                .collect { wanted ->
                    if (wanted) MonthlyReminder.schedule(this@WangkuApp) else MonthlyReminder.cancel(this@WangkuApp)
                }
        }
    }

    private fun hasNetwork(): Boolean {
        val manager = getSystemService(ConnectivityManager::class.java)
        val network = manager.getNetworkCapabilities(manager.activeNetwork) ?: return false
        return network.hasCapability(NetworkCapabilities.NET_CAPABILITY_INTERNET)
    }

    private companion object {
        /** How long signing out waits for unsent entries to go out. */
        const val SIGN_OUT_SYNC_MS = 15_000L

        /** How long a sync waits for the version check before going by the last answer. */
        const val COMPAT_CHECK_MS = 6_000L
    }

    private fun isUnderRobolectric(): Boolean = try {
        Class.forName("org.robolectric.Robolectric")
        true
    } catch (_: ClassNotFoundException) {
        false
    }
}
