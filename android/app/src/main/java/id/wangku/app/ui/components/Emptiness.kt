package id.wangku.app.ui.components

import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.height
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import id.wangku.app.ui.theme.LocalGalaxy

/** Empty state: one inviting line + a hint (design/04 — never scolding). */
@Composable
fun Emptiness(message: String, hint: String? = null, modifier: Modifier = Modifier) {
    val galaxy = LocalGalaxy.current
    Column(modifier = modifier, horizontalAlignment = Alignment.CenterHorizontally) {
        Text(message, style = MaterialTheme.typography.bodyMedium, color = galaxy.soft)
        if (hint != null) {
            Spacer(modifier = Modifier.height(4.dp))
            Text(hint, style = MaterialTheme.typography.bodySmall, color = galaxy.faint)
        }
    }
}
