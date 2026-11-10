package id.wangku.app.ui.motion

import android.provider.Settings
import androidx.compose.animation.core.CubicBezierEasing
import androidx.compose.ui.platform.LocalContext
import androidx.compose.runtime.Composable
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.ui.platform.LocalView

/**
 * Galaxy motion kit (design/05): one easing, named specs, and the
 * reduced-motion check — every animation in the app routes through here.
 */
object GalaxyMotion {

    /** The single easing token — fast start, soft landing (design/02). */
    val Easing = CubicBezierEasing(0.22f, 1f, 0.36f, 1f)

    const val RISE_MS = 450
    const val WIPE_MS = 700
    const val POP_MS = 400

    /** 35ms per list item, capped at 6 intervals (7 items), per design/02. */
    fun staggerDelay(index: Int): Long = (index.coerceAtMost(6) * 35L)

    /** Reduced motion ⇒ render end states instantly (design/02 quality floor). */
    fun reducedMotion(animatorScale: Float): Boolean =
        animatorScale == 0f

    /** Reads the system animator duration scale (0 ⇒ animations off). */
    fun reducedMotion(context: android.content.Context): Boolean {
        val scale = Settings.Global.getFloat(
            context.contentResolver,
            Settings.Global.ANIMATOR_DURATION_SCALE,
            1f,
        )
        return reducedMotion(scale)
    }
}

val LocalReducedMotion = androidx.compose.runtime.staticCompositionLocalOf { false }

/** Supplies LocalReducedMotion from the system animator scale (design/02 floor). */
@Composable
fun ProvideReducedMotion(content: @Composable () -> Unit) {
    val context = androidx.compose.ui.platform.LocalContext.current
    val reduced = androidx.compose.runtime.remember {
        runCatching { GalaxyMotion.reducedMotion(context) }.getOrDefault(false)
    }
    CompositionLocalProvider(LocalReducedMotion provides reduced, content = content)
}
