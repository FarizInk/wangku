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

    fun format(amount: Long): String {
        val grouped = amount.toString().reversed().chunked(3).joinToString(".").reversed()
        // avoid a leading dot for amounts like 999 (reversed chunking can't, but be safe)
        return "Rp " + grouped.removePrefix(".")
    }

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
