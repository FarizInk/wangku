package id.wangku.app.ui.components

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Add
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.unit.dp
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import id.wangku.app.ui.theme.LocalGalaxy

/**
 * Direction badge chip (design/03): 24dp, radius 8, expense/income colors.
 * Also carries the status variants (admin/saved/inactive) as small labels.
 */
@Composable
fun GalaxyChip(
    text: String,
    modifier: Modifier = Modifier,
    bg: Color = LocalGalaxy.current.halo,
    fg: Color = LocalGalaxy.current.soft,
) {
    Box(
        modifier = modifier
            .background(bg, RoundedCornerShape(8.dp))
            .padding(horizontal = 8.dp, vertical = 2.dp),
    ) {
        Text(
            text = text,
            style = MaterialTheme.typography.bodySmall,
            color = fg,
        )
    }
}

/** One transaction list row per design/03 anatomy. */
@Composable
fun GalaxyRow(
    leadingChip: @Composable () -> Unit,
    title: String,
    subtitle: String?,
    trailingAmount: String,
    trailingAmountColor: Color,
    onClick: () -> Unit,
    deleteAction: @Composable (() -> Unit)? = null,
) {
    val galaxy = LocalGalaxy.current
    Row(
        modifier = Modifier
            .fillMaxWidth()
            .clickable(onClick = onClick)
            .padding(horizontal = 16.dp, vertical = 12.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        leadingChip()
        Spacer(modifier = Modifier.size(12.dp))
        Column(modifier = Modifier.weight(1f)) {
            Text(title, style = MaterialTheme.typography.bodyMedium, color = galaxy.ink, maxLines = 1)
            if (subtitle != null) {
                Text(subtitle, style = MaterialTheme.typography.bodySmall, color = galaxy.faint, maxLines = 1)
            }
        }
        Text(
            text = trailingAmount,
            style = MaterialTheme.typography.bodyLarge,
            color = trailingAmountColor,
        )
        if (deleteAction != null) {
            Spacer(modifier = Modifier.size(8.dp))
            deleteAction()
        }
    }
}
