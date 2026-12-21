package id.wangku.app.ui.settings

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.RadioButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import id.wangku.app.ui.components.GalaxyButton
import id.wangku.app.ui.components.GalaxyButtonVariant
import id.wangku.app.ui.components.GalaxyConfirm
import id.wangku.app.ui.components.entries
import id.wangku.app.ui.server.ServerStatusLine
import id.wangku.app.ui.server.ServerUiState
import id.wangku.app.ui.server.shortAddress
import id.wangku.app.ui.theme.LocalGalaxy
import id.wangku.app.ui.theme.ThemeMode

/** Settings (design/05): the server and its health, theme, log out. */
@Composable
fun SettingsScreen(
    username: String,
    server: ServerUiState,
    signOut: SignOutStep,
    themeMode: ThemeMode,
    version: String,
    onRecheck: () -> Unit,
    onChangeServer: () -> Unit,
    onThemeModeChange: (ThemeMode) -> Unit,
    onLogOut: () -> Unit,
    onConfirm: () -> Unit,
    onCancel: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val galaxy = LocalGalaxy.current
    val working = signOut == SignOutStep.Working
    Column(
        modifier = modifier
            .fillMaxSize()
            .verticalScroll(rememberScrollState())
            .padding(16.dp),
        verticalArrangement = Arrangement.spacedBy(24.dp),
    ) {
        Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
            Text("Settings", style = MaterialTheme.typography.headlineSmall, color = galaxy.ink)
            Text("Signed in as $username", style = MaterialTheme.typography.bodyMedium, color = galaxy.soft)
        }

        Column {
            Text("Server", style = MaterialTheme.typography.bodyMedium, color = galaxy.soft)
            Text(shortAddress(server.address), style = MaterialTheme.typography.bodyLarge, color = galaxy.ink)
            Text(
                if (server.custom) "Custom server" else "Default server",
                style = MaterialTheme.typography.bodySmall,
                color = galaxy.soft,
            )
            ServerStatusLine(server.status, onRecheck, Modifier.fillMaxWidth())
            GalaxyButton(
                text = "Change server",
                onClick = onChangeServer,
                enabled = !working,
                variant = GalaxyButtonVariant.Secondary,
            )
        }

        Column {
            Text("Theme", style = MaterialTheme.typography.bodyMedium, color = galaxy.soft)
            listOf("Match system" to ThemeMode.SYSTEM, "Light" to ThemeMode.LIGHT, "Dark" to ThemeMode.DARK).forEach { (label, mode) ->
                Row(verticalAlignment = Alignment.CenterVertically) {
                    RadioButton(selected = themeMode == mode, onClick = { onThemeModeChange(mode) })
                    Text(label, style = MaterialTheme.typography.bodyMedium, color = galaxy.ink)
                }
            }
        }

        GalaxyButton(
            text = if (working) "Signing out…" else "Log out",
            onClick = onLogOut,
            enabled = !working,
            variant = GalaxyButtonVariant.Secondary,
        )
        Text("Version $version", style = MaterialTheme.typography.bodySmall, color = galaxy.soft)
    }

    when (signOut) {
        SignOutStep.ConfirmServerChange -> GalaxyConfirm(
            title = "Change server?",
            message = "You'll be signed out, and this phone's copy of your entries is removed. " +
                "They stay on ${shortAddress(server.address)}.",
            confirmLabel = "Sign out and change",
            onConfirm = onConfirm,
            onCancel = onCancel,
        )
        is SignOutStep.ConfirmLoss -> GalaxyConfirm(
            title = "${entries(signOut.unsent)} not sent yet",
            message = "The server doesn't have your latest changes. Signing out now loses them for good.",
            confirmLabel = "Sign out and lose them",
            onConfirm = onConfirm,
            onCancel = onCancel,
        )
        else -> {}
    }
}
