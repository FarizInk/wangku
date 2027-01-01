package id.wangku.app.reminder

import android.annotation.SuppressLint
import android.app.PendingIntent
import android.content.Context
import android.content.Intent
import androidx.core.app.NotificationCompat
import androidx.core.app.NotificationManagerCompat
import androidx.work.CoroutineWorker
import androidx.work.WorkerParameters
import id.wangku.app.MainActivity
import id.wangku.app.R
import id.wangku.app.WangkuApp
import kotlinx.coroutines.flow.first
import java.time.ZonedDateTime

/**
 * Posts "Your <Month> summary is ready" and sets next month's job. It reads no
 * transactions and makes no network call: the app syncs when the reminder opens it.
 */
class ReminderWorker(context: Context, params: WorkerParameters) : CoroutineWorker(context, params) {

    @SuppressLint("MissingPermission") // areNotificationsEnabled() is the check
    override suspend fun doWork(): Result {
        val app = applicationContext as WangkuApp
        val notifications = NotificationManagerCompat.from(applicationContext)
        val signedIn = app.tokenStore.token != null
        if (signedIn && app.reminders.enabled.first() && notifications.areNotificationsEnabled()) {
            val month = ReminderSchedule.reminderMonth(ZonedDateTime.now())
            val open = Intent(applicationContext, MainActivity::class.java)
                .putExtra(OPEN_MONTH_EXTRA, month)
                .addFlags(Intent.FLAG_ACTIVITY_SINGLE_TOP)
            val tap = PendingIntent.getActivity(
                applicationContext,
                0,
                open,
                PendingIntent.FLAG_IMMUTABLE or PendingIntent.FLAG_UPDATE_CURRENT,
            )
            val notification = NotificationCompat.Builder(applicationContext, MonthlyReminder.CHANNEL_ID)
                .setSmallIcon(R.drawable.ic_launcher_foreground)
                .setContentTitle(ReminderSchedule.title(month))
                .setContentText(ReminderSchedule.BODY)
                .setContentIntent(tap)
                .setAutoCancel(true)
                .build()
            notifications.notify(NOTIFICATION_ID, notification)
        }
        MonthlyReminder.scheduleNext(applicationContext)
        return Result.success()
    }

    private companion object {
        const val NOTIFICATION_ID = 1001
    }
}
