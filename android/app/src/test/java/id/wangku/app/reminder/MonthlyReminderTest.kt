package id.wangku.app.reminder

import android.content.Context
import org.robolectric.RuntimeEnvironment
import androidx.work.Configuration
import androidx.work.WorkInfo
import androidx.work.WorkManager
import androidx.work.testing.SynchronousExecutor
import androidx.work.testing.WorkManagerTestInitHelper
import java.time.ZoneId
import java.time.ZonedDateTime
import org.junit.Assert.assertEquals
import org.junit.Before
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class MonthlyReminderTest {

    private val context: Context = RuntimeEnvironment.getApplication()
    private val now = ZonedDateTime.of(2027, 1, 1, 19, 40, 0, 0, ZoneId.of("Asia/Jakarta"))

    @Before
    fun workManager() {
        WorkManagerTestInitHelper.initializeTestWorkManager(
            context,
            Configuration.Builder().setExecutor(SynchronousExecutor()).build(),
        )
    }

    private fun live() = WorkManager.getInstance(context)
        .getWorkInfosForUniqueWork("monthly-reminder").get()
        .filter { !it.state.isFinished }

    // the job's own process start runs the app's schedule(); replacing there
    // cancelled the reminder that was about to be posted
    @Test
    fun `scheduling again keeps the job already set`() {
        MonthlyReminder.schedule(context, now)
        val first = live().single().id
        MonthlyReminder.schedule(context, now.plusMinutes(5))
        assertEquals(listOf(first), live().map { it.id })
    }

    @Test
    fun `the job sets next month after itself`() {
        MonthlyReminder.schedule(context, now)
        MonthlyReminder.scheduleNext(context, now)
        assertEquals(2, live().size)
        assertEquals(1, live().count { it.state == WorkInfo.State.ENQUEUED })
    }

    @Test
    fun `cancel clears it`() {
        MonthlyReminder.schedule(context, now)
        MonthlyReminder.cancel(context)
        assertEquals(emptyList<WorkInfo>(), live())
    }
}
