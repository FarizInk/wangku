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

    private fun tx(arah: String, amount: Long, kat: String? = null, deleted: Boolean = false, month: String = "2026-11") =
        id.wangku.app.domain.TransactionRecord(
            id = "t$amount$arah$kat", arah = arah, tanggal = "$month-05", amount = amount, title = null,
            kategoriId = kat, pihak = null, dompet = null, catatan = null, photo = null, localPhotoPath = null,
            source = "manual", items = emptyList(), needsPush = false, deleted = deleted,
            createdAt = "", updatedAt = "",
        )

    @Test
    fun `totals ignore deleted rows`() {
        val totals = RecapMath.totals(listOf(tx("out", 10000), tx("out", 5000, deleted = true), tx("in", 20000)))
        assertEquals(MonthTotals(10000, 20000), totals)
        assertEquals(10000L, totals.net)
    }

    @Test
    fun `category rows for one direction, largest first`() {
        val names = mapOf("f" to "Food", "u" to "Fuel")
        val rows = RecapMath.categoryRows(
            listOf(tx("out", 3000, "f"), tx("out", 2000, "f"), tx("out", 1000, "u"), tx("in", 9000, "f")),
            "out", names,
        )
        assertEquals(listOf(CategoryRow("Food", 5000, 83), CategoryRow("Fuel", 1000, 17)), rows)
    }

    @Test
    fun `category rows skip deleted rows`() {
        val rows = RecapMath.categoryRows(listOf(tx("out", 3000, "f", deleted = true)), "out", mapOf("f" to "Food"))
        assertEquals(emptyList<CategoryRow>(), rows)
    }

    @Test
    fun `category without a known name is Uncategorized`() {
        val rows = RecapMath.categoryRows(listOf(tx("out", 100, null), tx("out", 50, "gone")), "out", emptyMap())
        assertEquals(listOf(CategoryRow("Uncategorized", 150, 100)), rows)
    }

    @Test
    fun `trend bars scale to the largest month`() {
        val bars = RecapMath.trendBars(
            listOf("2026-10", "2026-11", "2026-12"),
            mapOf("2026-11" to 5000L, "2026-12" to 10000L),
            "2026-11",
        )
        assertEquals(listOf(0, 50, 100), bars.map { it.heightPercent })
        assertEquals(listOf(false, true, false), bars.map { it.selected })
        assertEquals(listOf("Oct", "Nov", "Dec"), bars.map { it.label })
        assertEquals(listOf(0L, 5000L, 10000L), bars.map { it.amount })
    }

    @Test
    fun `trend bars with no spending are all zero height`() {
        val bars = RecapMath.trendBars(listOf("2026-10", "2026-11"), emptyMap(), "2026-11")
        assertEquals(listOf(0, 0), bars.map { it.heightPercent })
    }

    @Test
    fun `month name`() {
        assertEquals("November", RecapMath.monthName("2026-11"))
        assertEquals("January", RecapMath.monthName("2027-01"))
    }
}
