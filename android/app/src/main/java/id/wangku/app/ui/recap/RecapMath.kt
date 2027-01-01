package id.wangku.app.ui.recap

import id.wangku.app.domain.TransactionRecord

/** One category's share of a month, in one direction. */
data class CategoryRow(val name: String, val amount: Long, val percent: Int)

/** One month's column in the six-month spending trend. */
data class TrendBar(
    val month: String,
    val label: String,
    val amount: Long,
    val heightPercent: Int,
    val selected: Boolean,
)

/** A month's money out and in; [net] is what the month kept. */
data class MonthTotals(val out: Long, val income: Long) {
    val net: Long get() = income - out
}

/** Pure recap math — ported from the web rekap.tsx (KAT_COLORS hash). */
object RecapMath {

    fun percents(rows: List<Pair<String, Long>>): List<Pair<String, Int>> {
        val total = rows.sumOf { it.second }
        if (total <= 0 || rows.isEmpty()) return emptyList()
        return rows.map { (nama, jumlah) -> nama to Math.round((jumlah * 100.0) / total).toInt() }
    }

    /** 7 hue slots hashed by name (web parity — deterministic per name). */
    fun katChipIndex(name: String): Int {
        var h = 0u
        for (ch in name) h = (h * 31u + ch.code.toUInt())
        return (h % 7u).toInt()
    }

    /** The last [count] months ending at [endInclusive] (older → newer). */
    fun lastMonths(endInclusive: String, count: Int): List<String> {
        val (y, m) = endInclusive.split("-").map { it.toInt() }
        val ym = java.time.YearMonth.of(y, m)
        return (count - 1 downTo 0).map { back ->
            ym.minusMonths(back.toLong()).toString()
        }
    }

    fun totals(txs: List<TransactionRecord>): MonthTotals {
        val live = txs.filter { !it.deleted }
        return MonthTotals(
            out = live.filter { it.arah == "out" }.sumOf { it.amount },
            income = live.filter { it.arah == "in" }.sumOf { it.amount },
        )
    }

    fun categoryRows(txs: List<TransactionRecord>, arah: String, names: Map<String, String>): List<CategoryRow> {
        val sums = txs
            .filter { it.arah == arah && !it.deleted }
            .groupBy { it.kategoriId?.let(names::get) ?: UNCATEGORIZED }
            .map { (name, list) -> name to list.sumOf { it.amount } }
            .sortedByDescending { it.second }
        val shares = percents(sums).toMap()
        return sums.map { (name, amount) -> CategoryRow(name, amount, shares[name] ?: 0) }
    }

    fun trendBars(months: List<String>, outByMonth: Map<String, Long>, selected: String): List<TrendBar> {
        val top = months.maxOfOrNull { outByMonth[it] ?: 0L } ?: 0L
        return months.map { month ->
            val amount = outByMonth[month] ?: 0L
            TrendBar(
                month = month,
                label = monthName(month).take(3),
                amount = amount,
                heightPercent = if (top <= 0) 0 else Math.round(amount * 100.0 / top).toInt(),
                selected = month == selected,
            )
        }
    }

    /** "2026-11" → "November". */
    fun monthName(month: String): String = MONTHS[month.substringAfter("-").toInt() - 1]

    private const val UNCATEGORIZED = "Uncategorized"
    private val MONTHS = listOf(
        "January", "February", "March", "April", "May", "June",
        "July", "August", "September", "October", "November", "December",
    )
}
