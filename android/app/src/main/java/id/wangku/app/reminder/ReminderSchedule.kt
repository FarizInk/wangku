package id.wangku.app.reminder

import id.wangku.app.ui.recap.RecapMath
import java.time.LocalTime
import java.time.YearMonth
import java.time.ZonedDateTime

/** When the monthly summary reminder fires (the 1st at 08:00, phone time) and what it says. */
object ReminderSchedule {

    private val AT: LocalTime = LocalTime.of(8, 0)

    const val BODY = "Tap to see what went out and what came in."

    /** The first 1st-of-month at 08:00 in [now]'s zone that is strictly after [now]. */
    fun nextReminderAt(now: ZonedDateTime): ZonedDateTime {
        val thisMonth = YearMonth.from(now).atDay(1).atTime(AT).atZone(now.zone)
        return if (thisMonth.isAfter(now)) thisMonth else thisMonth.plusMonths(1)
    }

    /** The month the reminder is about: the one before the month it fires in. */
    fun reminderMonth(firedAt: ZonedDateTime): String = YearMonth.from(firedAt).minusMonths(1).toString()

    fun title(month: String): String = "Your ${RecapMath.monthName(month)} summary is ready"
}
