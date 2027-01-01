package id.wangku.app.ui.recap

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import id.wangku.app.domain.MonthCursor
import id.wangku.app.domain.TransactionRecord
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.flatMapLatest
import kotlinx.coroutines.flow.stateIn

/** What the Recap shows for one month; always worked out from the transactions. */
data class RecapUi(
    val month: String,
    val monthLabel: String,
    val totals: MonthTotals,
    val out: List<CategoryRow>,
    val income: List<CategoryRow>,
    val trend: List<TrendBar>,
)

/** The Recap's selected month and its summary, with the six months ending at it. */
@OptIn(ExperimentalCoroutinesApi::class)
class RecapViewModel(
    start: String,
    observeMonth: (String) -> Flow<List<TransactionRecord>>,
    names: Flow<Map<String, String>>,
) : ViewModel() {

    private val month = MutableStateFlow(start)

    val state: StateFlow<RecapUi> = month
        .flatMapLatest { selected ->
            val months = RecapMath.lastMonths(selected, TREND_MONTHS)
            val perMonth = combine(months.map(observeMonth)) { lists -> months.zip(lists).toMap() }
            combine(perMonth, names) { byMonth, categoryNames ->
                summarize(selected, byMonth, categoryNames)
            }
        }
        .stateIn(viewModelScope, SharingStarted.Eagerly, summarize(start, emptyMap(), emptyMap()))

    fun previousMonth() {
        month.value = MonthCursor.shift(month.value, -1)
    }

    fun nextMonth() {
        month.value = MonthCursor.shift(month.value, 1)
    }

    fun show(target: String) {
        month.value = target
    }

    private fun summarize(
        selected: String,
        byMonth: Map<String, List<TransactionRecord>>,
        categoryNames: Map<String, String>,
    ): RecapUi {
        val txs = byMonth[selected].orEmpty()
        val months = RecapMath.lastMonths(selected, TREND_MONTHS)
        return RecapUi(
            month = selected,
            monthLabel = "${RecapMath.monthName(selected)} ${selected.substringBefore("-")}",
            totals = RecapMath.totals(txs),
            out = RecapMath.categoryRows(txs, "out", categoryNames),
            income = RecapMath.categoryRows(txs, "in", categoryNames),
            trend = RecapMath.trendBars(
                months,
                months.associateWith { RecapMath.totals(byMonth[it].orEmpty()).out },
                selected,
            ),
        )
    }

    private companion object {
        const val TREND_MONTHS = 6
    }
}
