package id.wangku.app.ui.recap

import androidx.compose.ui.graphics.Color
import id.wangku.app.ui.theme.GalaxyColors

/** Web-parity chip/bar colors (7 slots, index from RecapMath.katChipIndex). */
fun hueChip(index: Int, galaxy: GalaxyColors): Color =
    if (galaxy.void == Color(0xFF14101F)) darkChips[index] else lightChips[index]

fun hueBar(index: Int, galaxy: GalaxyColors): Color =
    if (galaxy.void == Color(0xFF14101F)) darkBars[index] else lightBars[index]

private val lightChips = listOf(
    Color(0xFFE3F4F1), Color(0xFFE1F0FB), Color(0xFFFDF1D2),
    Color(0xFFFBE5E9), Color(0xFFF1E9FD), Color(0xFFE3F4F1), Color(0xFFFDEEE2),
)
private val darkChips = listOf(
    Color(0xFF14332E), Color(0xFF123049), Color(0xFF3B2E14),
    Color(0xFF3B1C2B), Color(0xFF2A1C46), Color(0xFF14332E), Color(0xFF3B2414),
)
private val lightBars = listOf(
    Color(0xFF1E7A6C), Color(0xFF226FB2), Color(0xFF9A6C00),
    Color(0xFFC13A63), Color(0xFF6D3FD4), Color(0xFF1E7A6C), Color(0xFFC05A21),
)
private val darkBars = listOf(
    Color(0xFF57C7B4), Color(0xFF4C9FD8), Color(0xFFD9A94A),
    Color(0xFFF093B1), Color(0xFF8B5CF6), Color(0xFF57C7B4), Color(0xFFE08A4C),
)
