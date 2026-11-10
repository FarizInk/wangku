package id.wangku.app.ui.settings

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.RadioButton
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import id.wangku.app.ui.components.GalaxyButton
import id.wangku.app.ui.components.GalaxyTextField
import id.wangku.app.ui.theme.LocalGalaxy
import id.wangku.app.ui.theme.ThemeMode

/** Settings (design/04 vocabulary): server address, theme, sign out. */
@Composable
fun SettingsScreen(
    username: String,
    baseUrl: String,
    themeMode: ThemeMode,
    onBaseUrlChange: (String) -> Unit,
    onThemeModeChange: (ThemeMode) -> Unit,
    onSignOut: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val galaxy = LocalGalaxy.current
    Column(
        modifier = modifier
            .fillMaxSize()
            .verticalScroll(rememberScrollState())
            .padding(16.dp),
        verticalArrangement = Arrangement.spacedBy(16.dp),
    ) {
        Text("Settings", style = MaterialTheme.typography.headlineSmall, color = galaxy.ink)
        Text("Signed in as $username", style = MaterialTheme.typography.bodyMedium, color = galaxy.soft)

        GalaxyTextField(
            value = baseUrl,
            onValueChange = onBaseUrlChange,
            label = "Server address",
            hint = "https://wangku.example.com",
            modifier = Modifier.fillMaxWidth(),
        )

        Column {
            Text("Theme", style = MaterialTheme.typography.bodyMedium, color = galaxy.ink)
            listOf("Match system" to ThemeMode.SYSTEM, "Light" to ThemeMode.LIGHT, "Dark" to ThemeMode.DARK).forEach { (label, mode) ->
                Row(verticalAlignment = Alignment.CenterVertically) {
                    RadioButton(selected = themeMode == mode, onClick = { onThemeModeChange(mode) })
                    Text(label, style = MaterialTheme.typography.bodyMedium, color = galaxy.soft)
                }
            }
        }

        Spacer(Modifier.height(8.dp))
        GalaxyButton(text = "Log out", onClick = onSignOut, variant = id.wangku.app.ui.components.GalaxyButtonVariant.Secondary)
    }
}
