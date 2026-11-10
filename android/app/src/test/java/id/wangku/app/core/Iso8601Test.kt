package id.wangku.app.core

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

/** Pins Review Focus #2: updated_at is always ISO-8601 UTC with trailing Z. */
class Iso8601Test {

    @Test
    fun `now matches the server regex with milliseconds and Z`() {
        val s = Iso8601.now()
        assertTrue(
            "got: $s",
            Regex("""^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}Z$""").matches(s),
        )
    }

    @Test
    fun `now round-trips to a value within 5s`() {
        val parsed = Iso8601.parse(Iso8601.now())!!
        val deltaMs = kotlin.math.abs(System.currentTimeMillis() - parsed.toEpochMilli())
        assertTrue("delta $deltaMs ms too big", deltaMs < 5000)
    }

    @Test
    fun `parse folds +07-00 offsets into UTC instants`() {
        val withOffset = Iso8601.parse("2026-11-10T03:20:00+07:00")!!
        val utc = Iso8601.parse("2026-11-09T20:20:00Z")!!
        assertEquals(utc, withOffset)
    }

    @Test
    fun `parse accepts 1 fractional digit`() {
        assertEquals(
            Iso8601.parse("2026-11-10T03:20:00.5Z"),
            Iso8601.parse("2026-11-10T03:20:00.500Z"),
        )
    }

    @Test
    fun `parse rejects garbage`() {
        assertNull(Iso8601.parse("garbage"))
        assertNull(Iso8601.parse("2026-11-10 03:20:00"))
    }
}
