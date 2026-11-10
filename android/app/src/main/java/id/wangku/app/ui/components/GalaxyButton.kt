package id.wangku.app.ui.components

import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.material3.MaterialTheme
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.interaction.collectIsPressedAsState
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Icon
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.scale
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.unit.dp
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Check
import androidx.compose.material.icons.filled.Add
import id.wangku.app.ui.theme.LocalGalaxy
import id.wangku.app.ui.motion.GalaxyMotion

/** Button variants (design/03): primary / secondary / ghost / destructive-ghost. */
enum class GalaxyButtonVariant { Primary, Secondary, Ghost, DestructiveGhost }

/** 44dp button, scale-press 0.99 with the Galaxy easing. */
@Composable
fun GalaxyButton(
    text: String,
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    variant: GalaxyButtonVariant = GalaxyButtonVariant.Primary,
    enabled: Boolean = true,
    leadingIcon: androidx.compose.ui.graphics.vector.ImageVector? = null,
) {
    val galaxy = LocalGalaxy.current
    val interaction = remember { MutableInteractionSource() }
    val pressed by interaction.collectIsPressedAsState()
    val reduced = id.wangku.app.ui.motion.LocalReducedMotion.current
    val scale by animateFloatAsState(
        targetValue = if (pressed) 0.99f else 1f,
        animationSpec = if (reduced) androidx.compose.animation.core.snap() else
            androidx.compose.animation.core.tween(durationMillis = 120, easing = GalaxyMotion.Easing),
        label = "press-scale",
    )
    val (bg, fg) = when (variant) {
        GalaxyButtonVariant.Primary -> galaxy.brand to Color.White
        GalaxyButtonVariant.Secondary -> galaxy.halo to galaxy.ink
        GalaxyButtonVariant.Ghost -> Color.Transparent to galaxy.soft
        GalaxyButtonVariant.DestructiveGhost -> Color.Transparent to galaxy.expense
    }
    Box(
        modifier = modifier
            .scale(scale)
            .height(44.dp)
            .background(if (enabled) bg else bg.copy(alpha = 0.4f), RoundedCornerShape(16.dp))
            .clickable(
                interactionSource = interaction,
                indication = null,
                enabled = enabled,
                onClick = onClick,
            )
            .padding(horizontal = 20.dp),
        contentAlignment = Alignment.Center,
    ) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            if (leadingIcon != null) {
                Icon(leadingIcon, contentDescription = null, tint = fg)
                Box(modifier = Modifier.padding(4.dp))
            }
            Text(text, color = fg, style = MaterialTheme.typography.bodyMedium)
        }
    }
}
