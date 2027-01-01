package id.wangku.app.reminder

import android.content.Intent
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

@RunWith(RobolectricTestRunner::class)
class OpenMonthTest {

    private fun with(month: String?) = Intent().apply { if (month != null) putExtra(OPEN_MONTH_EXTRA, month) }

    @Test
    fun `a month key is read`() {
        assertEquals("2026-11", monthFrom(with("2026-11")))
    }

    @Test
    fun `anything else is ignored`() {
        assertNull(monthFrom(with("2026-13")))
        assertNull(monthFrom(with("abc")))
        assertNull(monthFrom(with("2026-1")))
        assertNull(monthFrom(with(null)))
        assertNull(monthFrom(null))
    }
}
