package id.wangku.app.data.sync

import android.content.Context
import androidx.work.Constraints
import androidx.work.CoroutineWorker
import androidx.work.OneTimeWorkRequestBuilder
import androidx.work.NetworkType
import androidx.work.WorkManager
import androidx.work.WorkerParameters
import java.util.concurrent.TimeUnit

/** WorkManager wrapper: one sync, as soon as there is a network, retried with backoff. */
object SyncWorkerRunner {

    fun enqueueNow(context: Context) {
        val request = OneTimeWorkRequestBuilder<SyncWorker>()
            .setConstraints(
                Constraints.Builder().setRequiredNetworkType(NetworkType.CONNECTED).build(),
            )
            .setBackoffCriteria(androidx.work.BackoffPolicy.EXPONENTIAL, 10, TimeUnit.SECONDS)
            .build()
        WorkManager.getInstance(context).enqueueUniqueWork(
            "wangku-sync-now",
            androidx.work.ExistingWorkPolicy.REPLACE,
            request,
        )
    }

    /** Stops the queued or running sync. */
    fun cancel(context: Context) {
        WorkManager.getInstance(context).cancelUniqueWork("wangku-sync-now")
    }

    /** Versions before 1.0.2 also synced every 6 hours; the app now syncs on open and on change. */
    fun cancelPeriodic(context: Context) {
        WorkManager.getInstance(context).cancelUniqueWork("wangku-sync")
    }
}

/** CoroutineWorker that runs one syncNow cycle. */
class SyncWorker(
    appContext: Context,
    params: WorkerParameters,
) : CoroutineWorker(appContext, params) {

    override suspend fun doWork(): Result {
        val app = applicationContext as id.wangku.app.WangkuApp
        val result = app.syncEngine.syncNow()
        return when (result) {
            is SyncState.Done -> Result.success()
            is SyncState.Idle -> Result.success()
            // signing in again starts the next sync
            is SyncState.Error -> if (result.expired) Result.failure() else Result.retry()
            is SyncState.Syncing -> Result.retry()
        }
    }
}
