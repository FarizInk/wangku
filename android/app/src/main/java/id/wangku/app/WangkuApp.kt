package id.wangku.app

import android.app.Application
import android.content.Context
import androidx.room.Room
import com.squareup.moshi.Moshi
import id.wangku.app.data.local.CategoryDao
import id.wangku.app.data.local.OutboxDao
import id.wangku.app.data.local.SyncDao
import id.wangku.app.data.local.TransactionDao
import id.wangku.app.data.local.WangkuDb
import id.wangku.app.data.remote.ApiClient
import id.wangku.app.data.remote.ApiService
import id.wangku.app.data.remote.TokenStore
import id.wangku.app.data.remote.TxJson
import id.wangku.app.data.remote.photoPart
import id.wangku.app.data.sync.SyncEngine
import id.wangku.app.data.sync.SyncWorkerRunner
import id.wangku.app.ui.theme.ThemeController
import kotlin.system.exitProcess

/** Application graph root — manual DI (no framework; see plan architecture). */
class WangkuApp : Application() {

    lateinit var tokenStore: TokenStore
        private set
    lateinit var db: WangkuDb
        private set
    lateinit var api: ApiService
        private set
    lateinit var theme: ThemeController
        private set
    lateinit var syncEngine: SyncEngine
        private set

    private fun transactionDao(): TransactionDao = db.transactionDao()
    private fun categoryDao(): CategoryDao = db.categoryDao()

    override fun onCreate() {
        super.onCreate()
        // Robolectric unit tests cannot touch AndroidKeyStore/EncryptedPrefs —
        // the graph stays dormant there (photo/mapper tests never touch it).
        if (isUnderRobolectric()) return
        tokenStore = TokenStore(this)
        db = Room.databaseBuilder(this, WangkuDb::class.java, "wangku.db")
            .fallbackToDestructiveMigration() // no production installs yet — see plan Task 8
            .build()
        api = ApiClient.create(
            tokenStore.baseUrl ?: BuildConfig.BASE_URL,
            ApiClient.okHttp(tokenProvider = { tokenStore.token }),
        )
        theme = ThemeController(this)
        syncEngine = SyncEngine(
            api = { api },
            txs = db.transactionDao(),
            outbox = db.outboxDao(),
            syncDao = db.syncDao(),
            adapterFactory = { ApiClient.txAdapter },
            signedIn = { tokenStore.token != null },
            // /api/scan is the server's one photo upload; its draft is ignored here
            uploadPhoto = { file -> api.scan(photoPart(file)).photoId.ifEmpty { error("no photo id") } },
        )
        SyncWorkerRunner.schedulePeriodic(this)
    }

    private fun isUnderRobolectric(): Boolean = try {
        Class.forName("org.robolectric.Robolectric")
        true
    } catch (_: ClassNotFoundException) {
        false
    }
}
