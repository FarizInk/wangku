package id.wangku.app.domain

import org.junit.Assert.assertEquals
import org.junit.Test

/** Mirrors web shiftMonth tests — Dec↔Jan wrap correctness. */
class MonthCursorTest {

    @Test
    fun `next month wraps December to January of the next year`() {
        assertEquals("2027-01", MonthCursor.shift("2026-12", 1))
    }

    @Test
    fun `previous month wraps January to December of the prior year`() {
        assertEquals("2025-12", MonthCursor.shift("2026-01", -1))
    }

    @Test
    fun `zero shift keeps the month`() {
        assertEquals("2026-07", MonthCursor.shift("2026-07", 0))
    }

    @Test
    fun `current returns the running utc month`() {
        val now = java.time.Instant.now().toString()
        val expected = now.substring(0, 7)
        assertEquals(expected, MonthCursor.current())
    }
}
