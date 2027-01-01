package id.wangku.app.core

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

/** Pins Review Focus #3: Rupiah format with dot separators, tolerant parse. */
class RupiahTest {

    @Test
    fun `format matches the app-wide convention`() {
        assertEquals("Rp 412.500", Rupiah.format(412500))
        assertEquals("Rp 1.234.567", Rupiah.format(1234567))
        assertEquals("Rp 0", Rupiah.format(0))
    }

    @Test
    fun `parse accepts indonesian groupings and plain digits`() {
        assertEquals(412500L, Rupiah.parse("412.500"))
        assertEquals(1234567L, Rupiah.parse("Rp 1.234.567"))
        assertEquals(412500L, Rupiah.parse("412500"))
        assertEquals(3425000L, Rupiah.parse("3.425.000"))
    }

    @Test
    fun `parse rejects garbage, empty and negatives`() {
        assertNull(Rupiah.parse(""))
        assertNull(Rupiah.parse("abc"))
        assertNull(Rupiah.parse("-5"))
    }

    @Test
    fun `negative amounts put the minus before Rp, like the backend`() {
        assertEquals("-Rp 100.000", Rupiah.format(-100000))
        assertEquals("-Rp 10.000", Rupiah.format(-10000))
    }

    @Test
    fun `compact shows thousands like the web trend`() {
        assertEquals("413k", Rupiah.compact(412500))
        assertEquals("1.235k", Rupiah.compact(1234567))
        assertEquals("0k", Rupiah.compact(400))
    }
}
