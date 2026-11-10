package id.wangku.app.ui.theme

import androidx.compose.material3.ColorScheme
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Typography
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.font.Font
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.em
import androidx.compose.ui.unit.sp
import id.wangku.app.R

/**
 * Galaxy design language tokens — single source: design/02-tokens.md.
 * This file is the ONLY place that may contain raw Color(0x...) literals
 * (design/README golden rule #2; pinned by GalaxyTokensTest).
 */
data class GalaxyColors(
    val void: Color,
    val surface: Color,
    val sunken: Color,
    val ink: Color,
    val soft: Color,
    val faint: Color,
    val halo: Color,
    val brand: Color,
    val brandStrong: Color,
    val expense: Color,
    val expenseBg: Color,
    val income: Color,
    val incomeBg: Color,
    val nebula: List<Color>,
)

// Light — Galax light values from design/02-tokens.md.
val GalaxyLight = GalaxyColors(
    void = Color(0xFFF7F5FC),
    surface = Color(0xFFFFFFFF),
    sunken = Color(0xFFF1EEFA),
    ink = Color(0xFF241B3C),
    soft = Color(0xFF6E6584),
    faint = Color(0xFF9C94B0),
    halo = Color(0xFFEDE7F8),
    brand = Color(0xFF6D3FD4),
    brandStrong = Color(0xFF5B32B4),
    expense = Color(0xFFC13A63),
    expenseBg = Color(0xFFFBEBF0),
    income = Color(0xFF1E7A6C),
    incomeBg = Color(0xFFE3F4F1),
    nebula = listOf(
        Color(0xFFCBBDF4), // 200
        Color(0xFF8B5CF6), // 400
        Color(0xFF7A4DE0), // 500
        Color(0xFF4A2595), // 800
        Color(0xFF241649), // 950
    ),
)

// Dark — deep space values from design/02-tokens.md.
val GalaxyDark = GalaxyColors(
    void = Color(0xFF14101F),
    surface = Color(0xFF1F1932),
    sunken = Color(0xFF171226),
    ink = Color(0xFFEDE9F7),
    soft = Color(0xFFA79FC0),
    faint = Color(0xFF70678C),
    halo = Color(0xFF2C2446),
    brand = Color(0xFF8B5CF6),
    brandStrong = Color(0xFF9D74F8),
    expense = Color(0xFFF093B1),
    expenseBg = Color(0xFF3B1C2B),
    income = Color(0xFF57C7B4),
    incomeBg = Color(0xFF14332E),
    nebula = listOf(
        Color(0xFFCBBDF4),
        Color(0xFF8B5CF6),
        Color(0xFF7A4DE0),
        Color(0xFF4A2595),
        Color(0xFF241649),
    ),
)

val LocalGalaxy = staticCompositionLocalOf<GalaxyColors> { error("GalaxyColors not provided") }

val FamilyJakarta = FontFamily(
    Font(R.font.plus_jakarta_sans_regular, FontWeight.Normal),
    Font(R.font.plus_jakarta_sans_medium, FontWeight.Medium),
    Font(R.font.plus_jakarta_sans_semibold, FontWeight.SemiBold),
    Font(R.font.plus_jakarta_sans_bold, FontWeight.Bold),
    Font(R.font.plus_jakarta_sans_extrabold, FontWeight.ExtraBold),
)

/** Galaxy type scale (design/02-tokens.md) — Plus Jakarta Sans, tnum on amounts. */
val GalaxyTypography: Typography = Typography(
    displayLarge = androidx.compose.ui.text.TextStyle(
        fontFamily = FamilyJakarta,
        fontWeight = FontWeight.ExtraBold,
        fontSize = 30.sp,
        lineHeight = 36.sp,
        fontFeatureSettings = "tnum",
    ),
    headlineSmall = androidx.compose.ui.text.TextStyle( // title-lg 20/700
        fontFamily = FamilyJakarta, fontWeight = FontWeight.Bold, fontSize = 20.sp, lineHeight = 28.sp,
    ),
    titleMedium = androidx.compose.ui.text.TextStyle( // title-sm 14/700
        fontFamily = FamilyJakarta, fontWeight = FontWeight.Bold, fontSize = 14.sp, lineHeight = 20.sp,
    ),
    bodyMedium = androidx.compose.ui.text.TextStyle( // body 14/500
        fontFamily = FamilyJakarta, fontWeight = FontWeight.Medium, fontSize = 14.sp, lineHeight = 20.sp,
    ),
    bodyLarge = androidx.compose.ui.text.TextStyle( // body-strong 16/600 tabular
        fontFamily = FamilyJakarta, fontWeight = FontWeight.SemiBold, fontSize = 16.sp, lineHeight = 24.sp,
        fontFeatureSettings = "tnum",
    ),
    bodySmall = androidx.compose.ui.text.TextStyle( // caption 12/500
        fontFamily = FamilyJakarta, fontWeight = FontWeight.Medium, fontSize = 12.sp, lineHeight = 16.sp,
    ),
    labelSmall = androidx.compose.ui.text.TextStyle( // overline 11/600 +5%
        fontFamily = FamilyJakarta, fontWeight = FontWeight.SemiBold, fontSize = 11.sp, lineHeight = 16.sp,
        letterSpacing = 0.05.em,
    ),
)

@Composable
fun WangkuTheme(
    dark: Boolean,
    content: @Composable () -> Unit,
) {
    val galaxy = if (dark) GalaxyDark else GalaxyLight
    CompositionLocalProvider(LocalGalaxy provides galaxy) {
        MaterialTheme(
            colorScheme = galaxy.toColorScheme(),
            typography = GalaxyTypography,
            content = content,
        )
    }
}

/** Galaxy slots mapped into Material3 roles so third-party M3 widgets behave. */
private fun GalaxyColors.toColorScheme(): ColorScheme {
    val isDark = void.hashCode() == 0xFF14101F.toInt()
    return if (isDark) {
        androidx.compose.material3.darkColorScheme(
            primary = brand,
            onPrimary = Color(0xFF14101F),
            primaryContainer = brand,
            onPrimaryContainer = ink,
            background = void,
            onBackground = ink,
            surface = surface,
            onSurface = ink,
            onSurfaceVariant = soft,
            outline = halo,
            error = expense,
            onError = Color(0xFF14101F),
            errorContainer = expenseBg,
        )
    } else {
        androidx.compose.material3.lightColorScheme(
            primary = brand,
            onPrimary = Color.White,
            primaryContainer = brand,
            onPrimaryContainer = Color.White,
            background = void,
            onBackground = ink,
            surface = surface,
            onSurface = ink,
            onSurfaceVariant = soft,
            outline = halo,
            error = expense,
            onError = Color.White,
            errorContainer = expenseBg,
        )
    }
}

