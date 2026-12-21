package id.wangku.app.ui.server

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import id.wangku.app.data.remote.ServerStatus
import id.wangku.app.ui.components.GalaxyButton
import id.wangku.app.ui.components.GalaxyButtonVariant
import id.wangku.app.ui.components.GalaxyTextField
import id.wangku.app.ui.theme.LocalGalaxy

/** "https://wangku.example.com/" as people read it. */
fun shortAddress(address: String): String = address.removePrefix("https://").trimEnd('/')

fun statusLabel(status: ServerStatus): String = when (status) {
    ServerStatus.Checking -> "Checking…"
    ServerStatus.Online -> "Online"
    ServerStatus.Offline -> "You're offline"
    ServerStatus.Down, ServerStatus.NotWangku -> "Can't reach the server"
}

/** A dot and the words; the dot alone never carries the meaning. Tap to check again. */
@Composable
fun ServerStatusLine(status: ServerStatus, onRecheck: () -> Unit, modifier: Modifier = Modifier) {
    val galaxy = LocalGalaxy.current
    val color = when (status) {
        ServerStatus.Online -> galaxy.income
        ServerStatus.Down, ServerStatus.NotWangku -> galaxy.expense
        else -> galaxy.faint
    }
    Row(
        modifier = modifier
            .heightIn(min = 44.dp)
            .clickable(onClickLabel = "Check again", role = Role.Button, onClick = onRecheck),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        Box(Modifier.size(8.dp).background(color, CircleShape))
        Text(statusLabel(status), style = MaterialTheme.typography.bodyMedium, color = galaxy.soft)
    }
}

/** Where the app signs in: address, "Use default" and Save. */
@Composable
fun ServerForm(viewModel: ServerViewModel, state: ServerUiState) {
    val galaxy = LocalGalaxy.current
    AlertDialog(
        onDismissRequest = viewModel::closeForm,
        containerColor = galaxy.surface,
        shape = RoundedCornerShape(20.dp),
        title = { Text("Change server", style = MaterialTheme.typography.headlineSmall, color = galaxy.ink) },
        text = {
            Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
                Text(
                    "Running your own Wangku? Enter its address. Your account lives on that server.",
                    style = MaterialTheme.typography.bodyMedium,
                    color = galaxy.soft,
                )
                GalaxyTextField(
                    value = state.input,
                    onValueChange = viewModel::onInput,
                    label = "Server address",
                    hint = "https://wangku.example.com",
                    errorMessage = state.error,
                    keyboardType = KeyboardType.Uri,
                    modifier = Modifier.fillMaxWidth(),
                )
            }
        },
        confirmButton = {
            Column(verticalArrangement = Arrangement.spacedBy(12.dp)) {
                GalaxyButton(
                    text = if (state.saving) "Checking…" else "Save",
                    onClick = viewModel::save,
                    enabled = !state.saving,
                    modifier = Modifier.fillMaxWidth(),
                )
                if (state.custom) {
                    GalaxyButton(
                        text = "Use default",
                        onClick = viewModel::useDefault,
                        variant = GalaxyButtonVariant.Secondary,
                        modifier = Modifier.fillMaxWidth(),
                    )
                }
                GalaxyButton(
                    text = "Cancel",
                    onClick = viewModel::closeForm,
                    variant = GalaxyButtonVariant.Ghost,
                    modifier = Modifier.fillMaxWidth(),
                )
            }
        },
    )
}
