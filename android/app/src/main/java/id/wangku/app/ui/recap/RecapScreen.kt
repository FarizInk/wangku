package id.wangku.app.ui.recap

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.compose.runtime.collectAsState
import id.wangku.app.core.Rupiah
import id.wangku.app.data.local.MonthSummary
import id.wangku.app.domain.TransactionRecord
import id.wangku.app.ui.components.GalaxyChip
import id.wangku.app.ui.motion.GalaxyMotion
import id.wangku.app.ui.theme.LocalGalaxy
import kotlinx.coroutines.flow.Flow

/** Recap pane (design/04 data display): expense bars, income, 6-month trend. */
@Composable
fun RecapScreen(
    months: List<String>,
    observeMonth: (String) -> Flow<MonthSummary>,
    observeTransactions: (String) -> Flow<List<TransactionRecord>>,
    categoryNamesFlow: Flow<Map<String, String>>,
) {
    val galaxy = LocalGalaxy.current
    val names by categoryNamesFlow.collectAsState(initial = emptyMap())

    Column(
        modifier = Modifier
            .fillMaxSize()
            .verticalScroll(rememberScrollState())
            .padding(16.dp),
        verticalArrangement = Arrangement.spacedBy(20.dp),
    ) {
        Text("Recap", style = MaterialTheme.typography.headlineSmall, color = galaxy.ink)
        months.lastOrNull()?.let { current ->
            CategoryBars(
                title = "Expenses by category",
                month = current,
                observeTransactions = observeTransactions,
                categoryNames = names,
            )
        }
    }
}

/** The composable name the route calls: an alias over RecapScreen. */
@Composable
fun RecapPane(
    months: List<String>,
    observeMonth: (String) -> Flow<MonthSummary>,
    observeTransactions: (String) -> Flow<List<TransactionRecord>>,
    categoryNamesFlow: Flow<Map<String, String>>,
) = RecapScreen(
    months = months,
    observeMonth = observeMonth,
    observeTransactions = observeTransactions,
    categoryNamesFlow = categoryNamesFlow,
)

/** Bars for one month's expenses (design/04: 6px track + hue bar + wipe). */
@Composable
private fun CategoryBars(
    title: String,
    month: String,
    observeTransactions: (String) -> Flow<List<TransactionRecord>>,
    categoryNames: Map<String, String>,
) {
    val galaxy = LocalGalaxy.current
    val flow = androidx.compose.runtime.remember(month) { observeTransactions(month) }
    val txs by flow.collectAsState(initial = emptyList())

    val rows = txs
        .filter { it.arah == "out" && !it.deleted }
        .groupBy { it.kategoriId ?: "—" }
        .map { (katId, list) -> (categoryNames[katId] ?: "Uncategorized") to list.sumOf { it.amount } }
        .sortedByDescending { it.second }
    val total = rows.sumOf { it.second }

    Text(title, style = MaterialTheme.typography.titleMedium, color = galaxy.ink)
    Box(
        modifier = Modifier
            .fillMaxWidth()
            .background(galaxy.surface, RoundedCornerShape(16.dp)),
    ) {
        Column {
            rows.forEach { (name, amount) ->
                Column(Modifier.padding(horizontal = 16.dp, vertical = 10.dp)) {
                    Row(verticalAlignment = Alignment.CenterVertically) {
                        GalaxyChip(text = name, bg = hueChip(RecapMath.katChipIndex(name), galaxy), fg = galaxy.ink)
                        Spacer(Modifier.weight(1f))
                        Text(Rupiah.format(amount), style = MaterialTheme.typography.bodyLarge, color = galaxy.ink)
                        Spacer(Modifier.padding(2.dp))
                        Text(
                            "${RecapMath.percents(rows).firstOrNull { it.first == name }?.second ?: 0}%",
                            style = MaterialTheme.typography.bodySmall,
                            color = galaxy.faint,
                        )
                    }
                    val reduced = id.wangku.app.ui.motion.LocalReducedMotion.current
                    val fraction = androidx.compose.animation.core.animateFloatAsState(
                        targetValue = if (total <= 0) 0f else (amount.toFloat() / total).coerceIn(0.02f, 1f),
                        animationSpec = if (reduced) androidx.compose.animation.core.snap() else
                            androidx.compose.animation.core.tween(
                                GalaxyMotion.WIPE_MS, easing = GalaxyMotion.Easing,
                            ),
                        label = "bar",
                    )
                    Box(
                        modifier = Modifier
                            .padding(top = 6.dp)
                            .fillMaxWidth()
                            .height(6.dp)
                            .background(galaxy.sunken, RoundedCornerShape(6.dp)),
                    ) {
                        Box(
                            modifier = Modifier
                                .fillMaxWidth(fraction.value)
                                .height(6.dp)
                                .background(hueBar(RecapMath.katChipIndex(name), galaxy), RoundedCornerShape(6.dp)),
                        )
                    }
                }
            }
            if (rows.isEmpty()) {
                Text(
                    "No expenses yet.",
                    style = MaterialTheme.typography.bodyMedium,
                    color = galaxy.soft,
                    modifier = Modifier.padding(16.dp),
                )
            } else {
                Row(
                    modifier = Modifier
                        .fillMaxWidth()
                        .background(galaxy.halo)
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
