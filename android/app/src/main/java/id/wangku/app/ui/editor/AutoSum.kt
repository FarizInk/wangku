package id.wangku.app.ui.editor

import id.wangku.app.domain.ItemRecord

/** Auto-sum (design/04): amount tracks Σ items until the user edits it. */
object AutoSum {
    /** Returns the recomputed total, or null while the manual flag is on. */
    fun recompute(items: List<ItemRecord>, manual: Boolean): Long? {
        if (manual) return null
        return items.sumOf { item -> item.lineTotal ?: (item.qty.toLong() * item.unitPrice) }
    }
}
