package id.wangku.app.ui.components

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import id.wangku.app.ui.theme.LocalGalaxy

/** A question before something that can't be undone; Cancel comes first. */
@Composable
fun GalaxyConfirm(
    title: String,
    message: String,
    confirmLabel: String,
    onConfirm: () -> Unit,
    onCancel: () -> Unit,
) {
    val galaxy = LocalGalaxy.current
    AlertDialog(
        onDismissRequest = onCancel,
        containerColor = galaxy.surface,
        shape = RoundedCornerShape(20.dp),
        title = { Text(title, style = MaterialTheme.typography.headlineSmall, color = galaxy.ink) },
        text = { Text(message, style = MaterialTheme.typography.bodyMedium, color = galaxy.soft) },
        confirmButton = {
            Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
                GalaxyButton("Cancel", onCancel, Modifier.fillMaxWidth(), GalaxyButtonVariant.Secondary)
                GalaxyButton(confirmLabel, onConfirm, Modifier.fillMaxWidth(), GalaxyButtonVariant.DestructiveGhost)
            }
        },
    )
}

/** "1 entry" / "3 entries". */
fun entries(count: Int): String = if (count == 1) "1 entry" else "$count entries"
