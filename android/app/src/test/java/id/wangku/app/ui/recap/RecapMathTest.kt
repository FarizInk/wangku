package id.wangku.app.ui.recap

import id.wangku.app.domain.CategoryRecord
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

/** Recap math (Task 12): percentages, category hue hash, trend ordering. */
class RecapMathTest {

    @Test
    fun `percentages of the totals`() {
        val rows = listOf(Pair("Food", 412500L), Pair("Transport", 68000L))
        val percents = RecapMath.percents(rows)
        assertEquals(86, percents[0].second) // 412.500/480.500
        assertEquals(14, percents[1].second)
    }

    @Test
    fun `empty totals render zero percent without crashing`() {
        assertEquals(emptyList<Pair<String, Int>>(), RecapMath.percents(emptyList()))
    }

    @Test
    fun `katColor is deterministic within the 7-slot palette`() {
        val a = katColor("Food")
        val b = katColor("Food")
        assertEquals(a, b)
        assertTrue(a in 0..6)
    }

    @Test
    fun `trend series ends at the given month going backwards`() {
        // 6-month window ending at 'endInclusive' (web shiftTren(month, -i) parity)
        val months = listOf("2026-06", "2026-07", "2026-08", "2026-09", "2026-10", "2026-11")
        assertEquals(months.takeLast(2), RecapMath.lastMonths("2026-11", 2).takeLast(2))
        assertEquals(6, RecapMath.lastMonths("2026-11", 6).size)
    }

    private fun katColor(name: String): Int = RecapMath.katChipIndex(name)
}
