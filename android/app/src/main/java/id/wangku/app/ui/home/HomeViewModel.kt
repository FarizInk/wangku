package id.wangku.app.ui.home

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import id.wangku.app.core.Iso8601
import id.wangku.app.core.Rupiah
import id.wangku.app.data.local.MonthSummary
import id.wangku.app.domain.MonthCursor
import id.wangku.app.domain.TransactionRecord
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.flatMapLatest
import kotlinx.coroutines.flow.stateIn

data class DayGroup(
    val label: String,
    val items: List<TransactionRecord>,
)

data class SummaryUi(
    val out: String,
    val income: String,
    val net: String,
    val netPositive: Boolean,
)

data class HomeUiState(
    val month: String = MonthCursor.current(),
    val monthLabel: String = "",
    val groups: List<DayGroup> = emptyList(),
    val summary: SummaryUi = SummaryUi("Rp 0", "Rp 0", "Rp 0", true),
)

private const val MONTH_NAMES = "JANUARY,FEBRUARY,MARCH,APRIL,MAY,JUNE,JULY,AUGUST,SEPTEMBER,OCTOBER,NOVEMBER,DECEMBER"
private const val DAY_SHORT = "Sun,Mon,Tue,Wed,Thu,Fri,Sat"
private const val MONTH_SHORT = "Jan,Feb,Mar,Apr,May,Jun,Jul,Aug,Sep,Oct,Nov,Dec"

/** Title fallback order per design/04 vocabulary: title → pihak → category → Untitled. */
fun txLabel(tx: TransactionRecord, categoryNames: Map<String, String>): String =
    tx.title ?: tx.pihak ?: tx.kategoriId?.let(categoryNames::get) ?: "Untitled"

class HomeViewModel(
    observeMonth: (String) -> kotlinx.coroutines.flow.Flow<List<TransactionRecord>>,
    observeSummary: (String) -> kotlinx.coroutines.flow.Flow<MonthSummary?>,
    categoryNames: kotlinx.coroutines.flow.Flow<Map<String, String>>,
    todayIso: () -> String = { Iso8601.now().substring(0, 10) },
) : ViewModel() {

    private val _month = MutableStateFlow(MonthCursor.current())
    val month: StateFlow<String> = _month

    fun previousMonth() {
        _month.value = MonthCursor.shift(_month.value, -1)
    }

    fun nextMonth() {
        _month.value = MonthCursor.shift(_month.value, 1)
    }

    @OptIn(ExperimentalCoroutinesApi::class)
    val uiState: StateFlow<HomeUiState> = combine(
        _month.flatMapLatest { observeMonth(it) },
        _month.flatMapLatest { observeSummary(it) },
        categoryNames,
        kotlinx.coroutines.flow.flowOf(todayIso()),
    ) { transactions, summary, names, today ->
        val groups = groupByDay(transactions, today)
        val summaryUi = SummaryUi(
            out = Rupiah.format(summary?.keluar ?: 0),
            income = Rupiah.format(summary?.masuk ?: 0),
            net = Rupiah.format((summary?.masuk ?: 0) - (summary?.keluar ?: 0)),
            netPositive = ((summary?.masuk ?: 0) - (summary?.keluar ?: 0)) >= 0,
        )
        HomeUiState(
            month = _month.value,
            monthLabel = monthLabel(_month.value),
            groups = groups,
            summary = summaryUi,
        )
    }.stateIn(viewModelScope, SharingStarted.WhileSubscribed(5000), HomeUiState())

    private fun groupByDay(txs: List<TransactionRecord>, today: String): List<DayGroup> {
        val yesterday = java.time.LocalDate
            .parse(today).minusDays(1).toString()
        val groups = linkedMapOf<String, MutableList<TransactionRecord>>()
        for (tx in txs) {
            groups.getOrPut(tx.tanggal) { mutableListOf() }.add(tx)
        }
        return groups.map { (date, items) ->
            DayGroup(
                label = when (date) {
                    today -> "Today"
                    yesterday -> "Yesterday"
                    else -> formatDate(date)
                },
                items = items,
            )
        }
    }

    private fun monthLabel(month: String): String {
        val (y, m) = month.split("-").map { it.toInt() }
        val names = MONTH_NAMES.split(",")
        return "${names[m - 1]} $y"
    }

    private val dayShort = DAY_SHORT.split(",")
    private val monthShort = MONTH_SHORT.split(",")

    private fun formatDate(iso: String): String {
        val d = java.time.LocalDate.parse(iso)
        return "${dayShort[d.dayOfWeek.value % 7]}, ${d.dayOfMonth} ${monthShort[d.monthValue - 1]} ${d.year}"
    }
}
