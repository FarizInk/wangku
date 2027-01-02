package id.wangku.app.ui.compat

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Close
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import id.wangku.app.ui.components.GalaxyButton
import id.wangku.app.ui.theme.LocalGalaxy

/** Home's note that the server was released with a newer app (design/05 "Update banner"). */
@Composable
fun UpdateBanner(
    version: String,
    current: String,
    onDownload: () -> Unit,
    onDismiss: () -> Unit,
    modifier: Modifier = Modifier,
) {
    val galaxy = LocalGalaxy.current
    val shape = RoundedCornerShape(16.dp)
    Column(
        modifier = modifier
            .fillMaxWidth()
            .background(galaxy.surface, shape)
            .border(1.dp, galaxy.halo, shape)
            .padding(start = 16.dp, top = 4.dp, end = 4.dp, bottom = 16.dp),
        verticalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Column(Modifier.weight(1f).padding(top = 12.dp)) {
                Text("Wangku $version is available", style = MaterialTheme.typography.bodyLarge, color = galaxy.ink)
                Text("You have $current.", style = MaterialTheme.typography.bodySmall, color = galaxy.soft)
            }
            IconButton(onClick = onDismiss) {
                Icon(Icons.Filled.Close, contentDescription = "Not now", tint = galaxy.soft)
            }
        }
        GalaxyButton("Download", onDownload, Modifier.padding(end = 12.dp))
    }
}
