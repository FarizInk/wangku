package id.wangku.app.ui.recap

import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.snap
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.ChevronLeft
import androidx.compose.material.icons.filled.ChevronRight
import androidx.compose.material3.Icon
import androidx.compose.material3.IconButton
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.selected
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import id.wangku.app.core.Rupiah
import id.wangku.app.ui.components.GalaxyChip
import id.wangku.app.ui.motion.GalaxyMotion
import id.wangku.app.ui.motion.LocalReducedMotion
import id.wangku.app.ui.theme.LocalGalaxy

/** Recap (design/05 "Recap"): one month's totals, categories and the six-month trend. */
@Composable
fun RecapScreen(
    state: RecapUi,
    onPrevious: () -> Unit,
    onNext: () -> Unit,
    onShow: (String) -> Unit,
) {
    val galaxy = LocalGalaxy.current
    Column(
        modifier = Modifier
            .fillMaxSize()
            .verticalScroll(rememberScrollState())
            .padding(16.dp),
        verticalArrangement = Arrangement.spacedBy(20.dp),
    ) {
        Row(modifier = Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
            IconButton(onClick = onPrevious) {
                Icon(Icons.Filled.ChevronLeft, contentDescription = "Previous month", tint = galaxy.soft)
            }
            Text(
                state.monthLabel,
                style = MaterialTheme.typography.labelSmall,
                color = galaxy.ink,
                modifier = Modifier.weight(1f),
                textAlign = TextAlign.Center,
            )
            IconButton(onClick = onNext) {
                Icon(Icons.Filled.ChevronRight, contentDescription = "Next month", tint = galaxy.soft)
            }
        }
        Totals(state.totals)
        CategoryCard("Expenses by category", state.out, "No expenses yet.")
        CategoryCard("Income by category", state.income, "No income yet.")
        Trend(state.trend, onShow)
    }
}

@Composable
private fun Totals(totals: MonthTotals) {
    val galaxy = LocalGalaxy.current
    Column(verticalArrangement = Arrangement.spacedBy(4.dp)) {
        Text("Spent", style = MaterialTheme.typography.bodySmall, color = galaxy.soft)
        Text(Rupiah.format(totals.out), style = MaterialTheme.typography.headlineMedium, color = galaxy.ink)
        Spacer(Modifier.height(8.dp))
        Row(horizontalArrangement = Arrangement.spacedBy(24.dp)) {
            Figure("Received", Rupiah.format(totals.income))
            Figure("Kept", if (totals.net > 0) "+${Rupiah.format(totals.net)}" else Rupiah.format(totals.net))
        }
    }
}

@Composable
private fun Figure(label: String, value: String) {
    val galaxy = LocalGalaxy.current
    Column {
        Text(label, style = MaterialTheme.typography.bodySmall, color = galaxy.soft)
        Text(value, style = MaterialTheme.typography.bodyLarge, color = galaxy.ink)
    }
}

/** A card of bar rows for one direction (design/04: 6px track + hue bar + wipe). */
@Composable
private fun CategoryCard(title: String, rows: List<CategoryRow>, empty: String) {
    val galaxy = LocalGalaxy.current
    val total = rows.sumOf { it.amount }
    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Text(title, style = MaterialTheme.typography.titleMedium, color = galaxy.ink)
        Column(
            modifier = Modifier
                .fillMaxWidth()
                .background(galaxy.surface, RoundedCornerShape(16.dp))
                .border(1.dp, galaxy.halo, RoundedCornerShape(16.dp)),
        ) {
            if (rows.isEmpty()) {
                Text(empty, style = MaterialTheme.typography.bodyMedium, color = galaxy.soft, modifier = Modifier.padding(16.dp))
            }
            rows.forEach { row -> BarRow(row, total) }
            if (rows.isNotEmpty()) {
                Row(
                    modifier = Modifier
                        .fillMaxWidth()
                        .background(galaxy.halo, RoundedCornerShape(bottomStart = 16.dp, bottomEnd = 16.dp))
                        .padding(horizontal = 16.dp, vertical = 10.dp),
                ) {
                    Text("Total", style = MaterialTheme.typography.titleMedium, color = galaxy.ink)
                    Spacer(Modifier.weight(1f))
                    Text(Rupiah.format(total), style = MaterialTheme.typography.titleMedium, color = galaxy.ink)
                }
            }
        }
    }
}

@Composable
private fun BarRow(row: CategoryRow, total: Long) {
    val galaxy = LocalGalaxy.current
    val hue = RecapMath.katChipIndex(row.name)
    val reduced = LocalReducedMotion.current
    val fraction by animateFloatAsState(
        targetValue = if (total <= 0) 0f else (row.amount.toFloat() / total).coerceIn(0.02f, 1f),
        animationSpec = if (reduced) snap() else tween(GalaxyMotion.WIPE_MS, easing = GalaxyMotion.Easing),
        label = "bar",
    )
    Column(Modifier.padding(horizontal = 16.dp, vertical = 10.dp)) {
        Row(verticalAlignment = Alignment.CenterVertically) {
            GalaxyChip(text = row.name, bg = hueChip(hue, galaxy), fg = galaxy.ink)
            Spacer(Modifier.weight(1f))
            Text(Rupiah.format(row.amount), style = MaterialTheme.typography.bodyLarge, color = galaxy.ink)
            Spacer(Modifier.width(6.dp))
            Text("${row.percent}%", style = MaterialTheme.typography.bodySmall, color = galaxy.faint)
        }
        Box(
            modifier = Modifier
                .padding(top = 6.dp)
                .fillMaxWidth()
                .height(6.dp)
                .background(galaxy.sunken, RoundedCornerShape(6.dp)),
        ) {
            Box(
                modifier = Modifier
                    .fillMaxWidth(fraction)
                    .height(6.dp)
                    .background(hueBar(hue, galaxy), RoundedCornerShape(6.dp)),
            )
        }
    }
}

/** Six columns of spending; tapping one opens that month. */
@Composable
private fun Trend(bars: List<TrendBar>, onShow: (String) -> Unit) {
    val galaxy = LocalGalaxy.current
    Column(verticalArrangement = Arrangement.spacedBy(8.dp)) {
        Text("Six months of spending", style = MaterialTheme.typography.titleMedium, color = galaxy.ink)
        Row(modifier = Modifier.fillMaxWidth()) {
            bars.forEach { bar ->
                val color = if (bar.selected) galaxy.brand else galaxy.soft
                Column(
                    modifier = Modifier
                        .weight(1f)
                        .widthIn(min = 44.dp)
                        .semantics { selected = bar.selected }
                        .clickable(role = Role.Tab) { onShow(bar.month) }
                        .padding(vertical = 4.dp),
                    horizontalAlignment = Alignment.CenterHorizontally,
                ) {
                    Text(
                        if (bar.amount > 0) Rupiah.compact(bar.amount) else "–",
                        style = MaterialTheme.typography.labelSmall,
                        color = color,
                        maxLines = 1,
                    )
                    Box(
                        modifier = Modifier.height(96.dp).width(20.dp).padding(top = 4.dp),
                        contentAlignment = Alignment.BottomCenter,
                    ) {
                        Box(
                            modifier = Modifier
                                .fillMaxWidth()
                                .fillMaxHeight((bar.heightPercent / 100f).coerceAtLeast(0.02f))
                                .background(if (bar.selected) galaxy.brand else galaxy.halo, RoundedCornerShape(6.dp)),
                        )
                    }
                    Text(bar.label, style = MaterialTheme.typography.labelSmall, color = color)
                }
            }
        }
    }
}
