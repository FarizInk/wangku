package id.wangku.app.ui.compat

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.safeDrawingPadding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Dns
import androidx.compose.material.icons.filled.ExpandLess
import androidx.compose.material.icons.filled.ExpandMore
import androidx.compose.material.icons.filled.SystemUpdate
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import id.wangku.app.compat.Compat
import id.wangku.app.compat.MIN_SERVER
import id.wangku.app.ui.components.GalaxyButton
import id.wangku.app.ui.components.GalaxyButtonVariant
import id.wangku.app.ui.components.entries
import id.wangku.app.ui.theme.LocalGalaxy

/**
 * Shown instead of the app while it and its server don't work together
 * (design/05 "Lock screen"). Nothing here deletes data: that takes "Change
 * server" or "Log out" and their confirmations.
 */
@Composable
fun LockScreen(
    compat: Compat,
    host: String,
    current: String,
    signedIn: Boolean,
    unsent: List<UnsentRow>,
    working: Boolean,
    onDownload: (String) -> Unit,
    onChangeServer: () -> Unit,
    onLogOut: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val galaxy = LocalGalaxy.current
    Column(
        modifier = modifier
            .fillMaxSize()
            .safeDrawingPadding()
            .verticalScroll(rememberScrollState())
            .padding(24.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
        verticalArrangement = Arrangement.spacedBy(16.dp, Alignment.CenterVertically),
    ) {
        val appTooOld = compat as? Compat.AppTooOld
        Icon(
            if (appTooOld != null) Icons.Filled.SystemUpdate else Icons.Filled.Dns,
            contentDescription = null,
            tint = galaxy.brand,
            modifier = Modifier.size(48.dp),
        )
        Text(
            if (appTooOld != null) "Update Wangku to keep going" else "Your server needs an update",
            style = MaterialTheme.typography.headlineSmall,
            color = galaxy.ink,
            textAlign = TextAlign.Center,
        )
        Text(
            reason(compat, host, current),
            style = MaterialTheme.typography.bodyMedium,
            color = galaxy.soft,
            textAlign = TextAlign.Center,
        )
        if (appTooOld != null) {
            GalaxyButton("Download the update", { onDownload(appTooOld.apkUrl) }, Modifier.fillMaxWidth())
            Text(
                "Updating keeps everything on this phone.",
                style = MaterialTheme.typography.bodySmall,
                color = galaxy.faint,
                textAlign = TextAlign.Center,
            )
        }
        Spacer(Modifier.size(8.dp))
        if (signedIn && unsent.isNotEmpty()) UnsentCard(unsent)
        GalaxyButton(
            "Change server",
            onChangeServer,
            Modifier.fillMaxWidth(),
            GalaxyButtonVariant.Secondary,
            enabled = !working,
        )
        if (signedIn) {
            GalaxyButton(
                if (working) "Signing out…" else "Log out",
                onLogOut,
                Modifier.fillMaxWidth(),
                GalaxyButtonVariant.Secondary,
                enabled = !working,
            )
        }
    }
}

private fun reason(compat: Compat, host: String, current: String): String = when (compat) {
    is Compat.AppTooOld -> "$host needs Wangku ${compat.minAndroid} or newer. You have $current."
    is Compat.ServerTooOld -> {
        val runs = compat.serverVersion?.let { "runs $it" } ?: "runs an older version"
        "This app needs a server on Wangku $MIN_SERVER or newer, and $host $runs. Ask whoever runs it to update it."
    }
    else -> ""
}

/** "3 entries not sent yet", opening to the list. */
@Composable
private fun UnsentCard(rows: List<UnsentRow>) {
    val galaxy = LocalGalaxy.current
    var open by rememberSaveable { mutableStateOf(false) }
    val shape = RoundedCornerShape(16.dp)
    Column(
        modifier = Modifier
            .fillMaxWidth()
            .background(galaxy.surface, shape)
            .border(1.dp, galaxy.halo, shape),
    ) {
        Row(
            verticalAlignment = Alignment.CenterVertically,
            modifier = Modifier
                .fillMaxWidth()
                .heightIn(min = 44.dp)
                .clickable(role = Role.Button, onClickLabel = if (open) "Hide" else "Show") { open = !open }
                .padding(horizontal = 16.dp, vertical = 12.dp),
        ) {
            Column(Modifier.weight(1f)) {
                Text("${entries(rows.size)} not sent yet", style = MaterialTheme.typography.bodyLarge, color = galaxy.ink)
                Text(
                    "They stay on this phone until they can be sent.",
                    style = MaterialTheme.typography.bodySmall,
                    color = galaxy.soft,
                )
            }
            Icon(if (open) Icons.Filled.ExpandLess else Icons.Filled.ExpandMore, contentDescription = null, tint = galaxy.soft)
        }
        if (open) UnsentList(rows, Modifier.padding(start = 16.dp, end = 16.dp, bottom = 16.dp))
    }
}
