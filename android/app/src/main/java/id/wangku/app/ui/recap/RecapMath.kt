package id.wangku.app.ui.recap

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
}
