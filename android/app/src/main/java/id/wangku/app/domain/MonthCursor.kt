package id.wangku.app.domain

import java.time.Instant
import java.time.YearMonth
import java.time.ZoneOffset

/** Month math in UTC — mirrors web shiftMonth; Dec↔Jan wrap is a year flip. */
object MonthCursor {

    fun current(): String {
        val ym = YearMonth.from(Instant.now().atZone(ZoneOffset.UTC))
        return ym.toString()
    }

    fun shift(month: String, delta: Int): String {
        val (y, m) = month.split("-").map { it.toInt() }
        val ym = YearMonth.of(y, m).plusMonths(delta.toLong())
        return ym.toString()
    }
}
