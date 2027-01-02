package id.wangku.app.ui.compat

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import id.wangku.app.core.Rupiah
import id.wangku.app.data.local.TransactionEntity
import id.wangku.app.ui.theme.LocalGalaxy
import java.time.LocalDate
import java.time.format.DateTimeFormatter
import java.util.Locale

/** One entry the server doesn't have yet, as the lock screen and sign-out list it. */
data class UnsentRow(val id: String, val title: String, val date: String, val amount: Long, val out: Boolean, val deleted: Boolean)

private val DAY = DateTimeFormatter.ofPattern("d MMM yyyy", Locale.ENGLISH)

fun unsentRows(entities: List<TransactionEntity>, categoryNames: Map<String, String>): List<UnsentRow> =
    entities.map { tx ->
        UnsentRow(
            id = tx.id,
            title = tx.title ?: tx.pihak ?: tx.kategoriId?.let(categoryNames::get) ?: "Untitled",
            date = runCatching { LocalDate.parse(tx.tanggal).format(DAY) }.getOrDefault(tx.tanggal),
            amount = tx.amount,
            out = tx.arah == "out",
            deleted = tx.deleted,
        )
    }

/** Title, date and amount per entry; past [max] it says how many more. */
@Composable
fun UnsentList(rows: List<UnsentRow>, modifier: Modifier = Modifier, max: Int = Int.MAX_VALUE) {
    val galaxy = LocalGalaxy.current
    Column(modifier = modifier, verticalArrangement = Arrangement.spacedBy(8.dp)) {
        rows.take(max).forEach { row ->
            Row(verticalAlignment = Alignment.CenterVertically, modifier = Modifier.fillMaxWidth()) {
                Column(Modifier.weight(1f)) {
                    Text(
                        row.title,
                        style = MaterialTheme.typography.bodyMedium,
                        color = galaxy.ink,
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis,
                        textDecoration = if (row.deleted) TextDecoration.LineThrough else null,
                    )
                    Text(
                        if (row.deleted) "Deleted · ${row.date}" else row.date,
                        style = MaterialTheme.typography.bodySmall,
                        color = galaxy.faint,
                    )
                }
                Text(
                    Rupiah.format(row.amount),
                    style = MaterialTheme.typography.bodyMedium,
                    color = if (row.out) galaxy.ink else galaxy.income,
                )
            }
        }
        if (rows.size > max) {
            Text("and ${rows.size - max} more", style = MaterialTheme.typography.bodySmall, color = galaxy.soft)
        }
    }
}
