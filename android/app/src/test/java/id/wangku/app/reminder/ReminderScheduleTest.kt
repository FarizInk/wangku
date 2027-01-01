package id.wangku.app.reminder

import java.time.ZoneId
import java.time.ZonedDateTime
import org.junit.Assert.assertEquals
import org.junit.Test

class ReminderScheduleTest {

    private val jakarta = ZoneId.of("Asia/Jakarta")
    private fun at(y: Int, m: Int, d: Int, h: Int, min: Int = 0) = ZonedDateTime.of(y, m, d, h, min, 0, 0, jakarta)

    @Test
    fun `mid month schedules the next 1st at 8`() {
        assertEquals(at(2026, 12, 1, 8), ReminderSchedule.nextReminderAt(at(2026, 11, 15, 10)))
    }

    @Test
    fun `december rolls over to january`() {
        assertEquals(at(2027, 1, 1, 8), ReminderSchedule.nextReminderAt(at(2026, 12, 20, 9)))
    }

    @Test
    fun `just before 8 on the 1st is today`() {
        assertEquals(at(2027, 1, 1, 8), ReminderSchedule.nextReminderAt(at(2027, 1, 1, 7, 59)))
    }

    @Test
    fun `exactly 8 on the 1st is next month`() {
        assertEquals(at(2027, 2, 1, 8), ReminderSchedule.nextReminderAt(at(2027, 1, 1, 8)))
    }

    @Test
    fun `a late run schedules the next month once`() {
        assertEquals(at(2027, 2, 1, 8), ReminderSchedule.nextReminderAt(at(2027, 1, 3, 9)))
    }

    @Test
    fun `the reminder names the month before`() {
        assertEquals("2026-12", ReminderSchedule.reminderMonth(at(2027, 1, 1, 8)))
        assertEquals("2026-12", ReminderSchedule.reminderMonth(at(2027, 1, 3, 9)))
        assertEquals("2026-02", ReminderSchedule.reminderMonth(at(2026, 3, 1, 8)))
    }

    @Test
    fun `title names the month`() {
        assertEquals("Your December summary is ready", ReminderSchedule.title("2026-12"))
        assertEquals("Tap to see what went out and what came in.", ReminderSchedule.BODY)
    }
}
