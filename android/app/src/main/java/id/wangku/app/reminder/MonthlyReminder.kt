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

    /**
     * Sets the job for the next 1st at 08:00 unless one is already set. Never
     * replaces: the job's own process start runs this, and replacing there
     * would cancel the reminder it is about to post.
     */
    fun schedule(context: Context, now: ZonedDateTime = ZonedDateTime.now()) =
        enqueue(context, now, ExistingWorkPolicy.KEEP)

    /** From the job itself: next month's job, queued to follow the one running. */
    fun scheduleNext(context: Context, now: ZonedDateTime = ZonedDateTime.now()) =
        enqueue(context, now, ExistingWorkPolicy.APPEND_OR_REPLACE)

    private fun enqueue(context: Context, now: ZonedDateTime, policy: ExistingWorkPolicy) {
        createChannel(context)
        val delay = Duration.between(now, ReminderSchedule.nextReminderAt(now))
        val request = OneTimeWorkRequestBuilder<ReminderWorker>()
            .setInitialDelay(delay.toMillis(), TimeUnit.MILLISECONDS)
            .build()
        WorkManager.getInstance(context).enqueueUniqueWork(WORK_NAME, policy, request)
    }

    fun cancel(context: Context) {
        WorkManager.getInstance(context).cancelUniqueWork(WORK_NAME)
    }

    private fun createChannel(context: Context) {
        val channel = NotificationChannel(CHANNEL_ID, "Monthly summary", NotificationManager.IMPORTANCE_DEFAULT)
        context.getSystemService(NotificationManager::class.java).createNotificationChannel(channel)
    }
}
