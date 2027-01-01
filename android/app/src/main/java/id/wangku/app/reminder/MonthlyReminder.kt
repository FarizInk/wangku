package id.wangku.app.reminder

import android.app.NotificationChannel
import android.app.NotificationManager
import android.content.Context
import androidx.work.ExistingWorkPolicy
import androidx.work.OneTimeWorkRequestBuilder
import androidx.work.WorkManager
import java.time.Duration
import java.time.ZonedDateTime
import java.util.concurrent.TimeUnit

/** Sets and clears the one job that posts the monthly summary reminder. */
object MonthlyReminder {

    const val CHANNEL_ID = "monthly-summary"
    private const val WORK_NAME = "monthly-reminder"

    /** Sets the job for the next 1st at 08:00, replacing any job already set. */
    fun schedule(context: Context, now: ZonedDateTime = ZonedDateTime.now()) {
        createChannel(context)
        val delay = Duration.between(now, ReminderSchedule.nextReminderAt(now))
        val request = OneTimeWorkRequestBuilder<ReminderWorker>()
            .setInitialDelay(delay.toMillis(), TimeUnit.MILLISECONDS)
            .build()
        WorkManager.getInstance(context).enqueueUniqueWork(WORK_NAME, ExistingWorkPolicy.REPLACE, request)
    }

    fun cancel(context: Context) {
        WorkManager.getInstance(context).cancelUniqueWork(WORK_NAME)
    }

    private fun createChannel(context: Context) {
        val channel = NotificationChannel(CHANNEL_ID, "Monthly summary", NotificationManager.IMPORTANCE_DEFAULT)
        context.getSystemService(NotificationManager::class.java).createNotificationChannel(channel)
    }
}
