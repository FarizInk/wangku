package id.wangku.app.core

/**
 * Rupiah money formatting/parsing — Indonesian convention (dot thousands,
 * no decimals), matching backend `lib/rupiah.ts`.
 */
object Rupiah {

    /** Strict form-field parse: digits only (amount input never holds dots). */
    fun parseExact(input: String): Long? {
        val cleaned = input.trim()
        return cleaned.toLongOrNull()?.takeIf { it >= 0 }
    }

    /** "Rp 25.000"; a negative amount puts the minus before "Rp", as the backend does. */
    fun format(amount: Long): String {
        val digits = if (amount < 0) amount.toString().drop(1) else amount.toString()
        val grouped = digits.reversed().chunked(3).joinToString(".").reversed()
        return (if (amount < 0) "-" else "") + "Rp " + grouped
    }

    /** Thousands for tight spots, as the web trend shows them: 412.500 → "413k". */
    fun compact(amount: Long): String =
        format(Math.round(amount / 1000.0)).removePrefix("Rp ") + "k"

    /** Accepts "412.500", "Rp 1.234.567", "412500"; null on garbage/negative. */
    fun parse(input: String): Long? {
        val cleaned = input
            .replace("Rp", "", ignoreCase = true)
            .replace("rp", "", ignoreCase = true)
            .replace(",", "")
            .replace(".", "")
            .replace(" ", "")
            .replace(" ", "")
            .trim()
        if (cleaned.isEmpty()) return null
        return cleaned.toLongOrNull()?.takeIf { it >= 0 }
    }
}
