package id.wangku.app.ui.components

import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.text.BasicTextField
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.SolidColor
import androidx.compose.ui.text.input.VisualTransformation
import androidx.compose.ui.unit.dp
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.interaction.collectIsFocusedAsState
import id.wangku.app.ui.theme.LocalGalaxy

/**
 * GalaxyTextField (design/03): label pinned ABOVE the field (never floating),
 * 48dp box on sunken fill, 16dp radius, 1dp halo border → focused 2dp brand +
 * 20% brand ring. Helper/error text below in faint/expense.
 */
@Composable
fun GalaxyTextField(
    value: String,
    onValueChange: (String) -> Unit,
    label: String,
    modifier: Modifier = Modifier,
    hint: String? = null,
    errorMessage: String? = null,
    keyboardType: androidx.compose.ui.text.input.KeyboardType = androidx.compose.ui.text.input.KeyboardType.Text,
    visualTransformation: VisualTransformation = VisualTransformation.None,
    singleLine: Boolean = true,
    trailingContent: @Composable (() -> Unit)? = null,
) {
    val galaxy = LocalGalaxy.current
    val interaction = rememberSource()
    val focused by interaction.collectIsFocusedAsState()
    val borderColor = when {
        errorMessage != null -> galaxy.expense
        focused -> galaxy.brand
        else -> galaxy.halo
    }
    val borderWidth = if (focused) 2.dp else 1.dp

    Column(modifier = modifier) {
        Text(
            text = label,
            style = MaterialTheme.typography.bodySmall,
            color = galaxy.soft,
        )
        Box(
            modifier = Modifier
                .padding(top = 6.dp)
                .height(48.dp)
                .fillMaxWidth()
                .background(galaxy.sunken, RoundedCornerShape(16.dp))
                .border(borderWidth, borderColor, RoundedCornerShape(16.dp))
                .padding(horizontal = 16.dp),
            contentAlignment = Alignment.CenterStart,
        ) {
            Row(
                verticalAlignment = Alignment.CenterVertically,
                horizontalArrangement = Arrangement.spacedBy(8.dp),
                modifier = Modifier.fillMaxWidth(),
            ) {
                BasicTextField(
                    value = value,
                    onValueChange = onValueChange,
                    singleLine = singleLine,
                    textStyle = MaterialTheme.typography.bodyMedium.copy(color = galaxy.ink),
                    cursorBrush = SolidColor(galaxy.brand),
                    visualTransformation = visualTransformation,
                    keyboardOptions = androidx.compose.foundation.text.KeyboardOptions(keyboardType = keyboardType),
                    interactionSource = interaction,
                    modifier = Modifier.weight(1f),
                )
                if (trailingContent != null) trailingContent()
            }
            if (value.isEmpty() && hint != null) {
                Text(
                    text = hint,
                    style = MaterialTheme.typography.bodyMedium,
                    color = galaxy.faint,
                    modifier = Modifier.padding(end = 48.dp),
                )
            }
        }
        val note = errorMessage ?: hint?.takeIf { errorMessage == null && value.isEmpty() }
        // helper/error line: always reserve the space only when a message exists
        if (note != null) {
            Text(
                text = note,
                style = MaterialTheme.typography.bodySmall,
                color = if (errorMessage != null) galaxy.expense else galaxy.faint,
                modifier = Modifier.padding(top = 4.dp),
            )
        }
    }
}

@Composable
private fun rememberSource(): MutableInteractionSource =
    androidx.compose.runtime.remember { MutableInteractionSource() }
