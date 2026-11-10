package id.wangku.app.ui.components

import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Add
import androidx.compose.material3.FloatingActionButton
import androidx.compose.material3.Icon
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import id.wangku.app.ui.theme.LocalGalaxy

/** 56dp FAB, radius 20, brand fill + glow (design/03). */
@Composable
fun GalaxyFab(
    onClick: () -> Unit,
    modifier: Modifier = Modifier,
    contentDescription: String = "Add transaction",
) {
    val galaxy = LocalGalaxy.current
    FloatingActionButton(
        onClick = onClick,
        shape = RoundedCornerShape(20.dp),
        containerColor = galaxy.brand,
        contentColor = androidx.compose.ui.graphics.Color.White,
        modifier = modifier.size(56.dp),
    ) {
        Icon(Icons.Default.Add, contentDescription = contentDescription)
    }
}
