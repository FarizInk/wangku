package id.wangku.app

import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.toArgb
import id.wangku.app.ui.theme.GalaxyDark
import id.wangku.app.ui.theme.GalaxyLight
import org.junit.Assert.assertEquals
import org.junit.Test

/**
 * Pins the Galaxy palette to design/02-tokens.md byte-for-byte — the theme
 * file is the only place raw hex may appear, and this is the fence around it.
 * Compared via toArgb (Color.hashCode() conflates and is not an ARGb).
 */
class GalaxyTokensTest {

    private fun argb(c: Color): Int = c.toArgb()

    @Test
    fun `light theme matches design 02-tokens verbatim`() {
        assertEquals(0xFFF7F5FC.toInt(), argb(GalaxyLight.void))
        assertEquals(0xFFFFFFFF.toInt(), argb(GalaxyLight.surface))
        assertEquals(0xFFF1EEFA.toInt(), argb(GalaxyLight.sunken))
        assertEquals(0xFF241B3C.toInt(), argb(GalaxyLight.ink))
        assertEquals(0xFF6E6584.toInt(), argb(GalaxyLight.soft))
        assertEquals(0xFF9C94B0.toInt(), argb(GalaxyLight.faint))
        assertEquals(0xFFEDE7F8.toInt(), argb(GalaxyLight.halo))
        assertEquals(0xFF6D3FD4.toInt(), argb(GalaxyLight.brand))
        assertEquals(0xFF5B32B4.toInt(), argb(GalaxyLight.brandStrong))
        assertEquals(0xFFC13A63.toInt(), argb(GalaxyLight.expense))
        assertEquals(0xFFFBEBF0.toInt(), argb(GalaxyLight.expenseBg))
        assertEquals(0xFF1E7A6C.toInt(), argb(GalaxyLight.income))
        assertEquals(0xFFE3F4F1.toInt(), argb(GalaxyLight.incomeBg))
    }

    @Test
    fun `dark theme matches design 02-tokens verbatim`() {
        assertEquals(0xFF14101F.toInt(), argb(GalaxyDark.void))
        assertEquals(0xFF1F1932.toInt(), argb(GalaxyDark.surface))
        assertEquals(0xFF171226.toInt(), argb(GalaxyDark.sunken))
        assertEquals(0xFFEDE9F7.toInt(), argb(GalaxyDark.ink))
        assertEquals(0xFFA79FC0.toInt(), argb(GalaxyDark.soft))
        assertEquals(0xFF70678C.toInt(), argb(GalaxyDark.faint))
        assertEquals(0xFF2C2446.toInt(), argb(GalaxyDark.halo))
        assertEquals(0xFF8B5CF6.toInt(), argb(GalaxyDark.brand))
        assertEquals(0xFF9D74F8.toInt(), argb(GalaxyDark.brandStrong))
        assertEquals(0xFFF093B1.toInt(), argb(GalaxyDark.expense))
        assertEquals(0xFF3B1C2B.toInt(), argb(GalaxyDark.expenseBg))
        assertEquals(0xFF57C7B4.toInt(), argb(GalaxyDark.income))
        assertEquals(0xFF14332E.toInt(), argb(GalaxyDark.incomeBg))
    }

    @Test
    fun `nebula scale is the fixed accent backdrop`() {
        val expected = listOf(
            0xFFCBBDF4.toInt(),
            0xFF8B5CF6.toInt(),
            0xFF7A4DE0.toInt(),
            0xFF4A2595.toInt(),
            0xFF241649.toInt(),
        )
        assertEquals(expected, GalaxyLight.nebula.map { argb(it) })
        assertEquals(expected, GalaxyDark.nebula.map { argb(it) })
    }
}
