package id.wangku.app.ui.home

import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.ChevronLeft
import androidx.compose.material.icons.filled.ChevronRight
import androidx.compose.material.icons.filled.Close
import androidx.compose.material.icons.filled.TrendingDown
import androidx.compose.material.icons.filled.TrendingUp
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.unit.dp
import androidx.compose.ui.window.Dialog
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import id.wangku.app.domain.TransactionRecord
import id.wangku.app.core.Rupiah
import id.wangku.app.ui.components.GalaxyChip
import id.wangku.app.ui.components.GalaxyFab
import id.wangku.app.ui.components.Emptiness
import id.wangku.app.ui.theme.LocalGalaxy
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.map

/** Home (design/04 wireframe): month rail, hero, day-grouped transaction list. */
@Composable
fun HomeScreen(
    viewModel: HomeViewModel,
    categoryNames: Map<String, String> = emptyMap(),
    onEdit: (String) -> Unit,
    onDelete: (TransactionRecord) -> Unit,
    onAdd: () -> Unit,
    syncCaption: String? = null,
    /** The update banner (design/05), above everything else when there is one. */
    banner: (@Composable () -> Unit)? = null,
    modifier: Modifier = Modifier,
) {
    val state by viewModel.uiState.collectAsStateWithLifecycle()
    val galaxy = LocalGalaxy.current

    Box(modifier = modifier.fillMaxSize()) {
        LazyColumn(
            modifier = Modifier.fillMaxSize(),
            contentPadding = androidx.compose.foundation.layout.PaddingValues(
                start = 16.dp, end = 16.dp, top = 12.dp, bottom = 96.dp,
            ),
            verticalArrangement = Arrangement.spacedBy(12.dp),
        ) {
            if (banner != null) item(key = "update") { banner() }
            item(key = "month") {
                Row(
                    modifier = Modifier.fillMaxWidth(),
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    IconButton(onClick = viewModel::previousMonth) {
                        Icon(Icons.Filled.ChevronLeft, contentDescription = "Previous month", tint = galaxy.soft)
                    }
                    Text(
                        state.monthLabel,
                        style = MaterialTheme.typography.labelSmall,
                        color = galaxy.ink,
                        modifier = Modifier.weight(1f),
                        textAlign = androidx.compose.ui.text.style.TextAlign.Center,
                    )
                    IconButton(onClick = viewModel::nextMonth) {
                        Icon(Icons.Filled.ChevronRight, contentDescription = "Next month", tint = galaxy.soft)
                    }
                }
            }
            item(key = "sync") {
                if (syncCaption != null) {
                    Text(
                        syncCaption,
                        style = MaterialTheme.typography.bodySmall,
                        color = galaxy.faint,
                        modifier = Modifier.padding(start = 20.dp),
                    )
                }
            }
            item(key = "hero") {
                Hero(galaxy.void, state.summary, state.monthLabel)
            }
            items(state.groups, key = { "g:" + it.label }) { group ->
                Column {
                    Text(
                        group.label,
                        style = MaterialTheme.typography.labelSmall,
                        color = galaxy.faint,
                        modifier = Modifier.padding(start = 4.dp, bottom = 6.dp),
                    )
                    Box(
                        modifier = Modifier
                            .background(galaxy.surface, RoundedCornerShape(16.dp)),
                    ) {
                        Column {
                            group.items.forEachIndexed { index, tx ->
                                TxRow(tx, categoryNames, onEdit, onDelete)
                                if (index != group.items.lastIndex) {
                                    Box(
                                        Modifier
                                            .padding(start = 16.dp)
                                            .fillMaxWidth()
                                            .height(1.dp)
                                            .background(galaxy.halo),
                                    )
                                }
                            }
                        }
                    }
                }
            }
            if (state.groups.isEmpty()) {
                item(key = "empty") {
                    Emptiness(
                        message = "No transactions this month yet.",
                        hint = "Tap + to add your first record.",
                        modifier = Modifier.padding(top = 24.dp),
                    )
                }
            }
        }

        GalaxyFab(onClick = onAdd, modifier = Modifier.align(Alignment.BottomEnd).padding(20.dp))
    }
}

/** Hero strip: nebula night sky, spent big + income inline (web parity). */
@Composable
private fun Hero(ignoredVoidColor: Color, summary: SummaryUi, labelLower: String) {
    val galaxy = LocalGalaxy.current
    Box(
        modifier = Modifier
            .fillMaxWidth()
            .background(
                brush = Brush.radialGradient(
                    colorStops = arrayOf(
                        0f to galaxy.nebula[3], // nebula-800
                        0.6f to galaxy.nebula[4], // nebula-950
                    ),
                    radius = 900f,
                ),
                shape = RoundedCornerShape(20.dp),
            )
            .padding(20.dp),
    ) {
        Column {
            Row(verticalAlignment = Alignment.CenterVertically) {
                Box(
                    modifier = Modifier
                        .size(40.dp)
                        .background(Color.White.copy(alpha = 0.1f), RoundedCornerShape(12.dp)),
                    contentAlignment = Alignment.Center,
                ) {
                    Icon(Icons.Filled.TrendingDown, contentDescription = null, tint = galaxy.nebula[0])
                }
                Spacer(Modifier.size(12.dp))
                Column {
                    Text(
                        text = summary.out,
                        style = MaterialTheme.typography.displayLarge,
                        color = Color.White,
                    )
                    Text(
                        text = "spent in ${labelLower.lowercase()}",
                        style = MaterialTheme.typography.bodySmall,
                        color = galaxy.nebula[0],
                    )
                }
            }
            Spacer(Modifier.height(12.dp))
            Row(verticalAlignment = Alignment.CenterVertically) {
                Icon(Icons.Filled.TrendingUp, contentDescription = null, tint = galaxy.nebula[1])
                Spacer(Modifier.size(8.dp))
                Text(
                    text = "+ ${summary.income} income",
                    style = MaterialTheme.typography.bodyMedium,
                    color = Color.White.copy(alpha = 0.8f),
                )
            }
        }
    }
}

@Composable
private fun TxRow(
    tx: TransactionRecord,
    categoryNames: Map<String, String>,
    onEdit: (String) -> Unit,
    onDelete: (TransactionRecord) -> Unit,
) {
    val galaxy = LocalGalaxy.current
    val chipBg = if (tx.arah == "out") galaxy.expenseBg else galaxy.incomeBg
    val chipFg = if (tx.arah == "out") galaxy.expense else galaxy.income
    val subtitle = tx.pihak?.takeIf { tx.title != null } ?: tx.kategoriId?.let(categoryNames::get)
    val interaction = rememberSource()
    Row(
        verticalAlignment = Alignment.CenterVertically,
        modifier = Modifier
            .fillMaxWidth()
            .clickable(interactionSource = interaction, indication = null) { onEdit(tx.id) }
            .padding(horizontal = 16.dp, vertical = 12.dp),
    ) {
        GalaxyChip(text = if (tx.arah == "out") "out" else "in", bg = chipBg, fg = chipFg)
        Spacer(Modifier.size(12.dp))
        Column(Modifier.weight(1f)) {
            Text(
                text = id.wangku.app.ui.home.txLabel(tx, categoryNames),
                style = MaterialTheme.typography.bodyMedium,
                color = galaxy.ink,
                maxLines = 1,
            )
            if (subtitle != null) {
                Text(
                    text = subtitle,
                    style = MaterialTheme.typography.bodySmall,
                    color = galaxy.faint,
                    maxLines = 1,
                )
            }
        }
        Text(
            text = Rupiah.format(tx.amount),
            style = MaterialTheme.typography.bodyLarge,
            color = if (tx.arah == "out") galaxy.ink else galaxy.income,
        )
        Spacer(Modifier.size(8.dp))
        IconButton(onClick = { onDelete(tx) }, modifier = Modifier.size(36.dp)) {
            Icon(
                Icons.Filled.Close,
                contentDescription = "Delete",
                tint = galaxy.faint,
                modifier = Modifier.size(16.dp),
            )
        }
    }
}

@Composable
private fun rememberSource(): androidx.compose.foundation.interaction.MutableInteractionSource =
    androidx.compose.runtime.remember { MutableInteractionSource() }
