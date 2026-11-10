package id.wangku.app.ui.editor

import org.junit.Assert.assertEquals
import id.wangku.app.domain.ItemRecord
import org.junit.Test

/** Task 10 AutoSum (design/04: amount follows items until the user edits it). */
class AutoSumTest {

    @Test
    fun `sums qty x unit price when line total absent`() {
        val items = listOf(
            ItemRecord("a", qty = 2.0, unitPrice = 12500, lineTotal = null),
            ItemRecord("b", qty = 1.0, unitPrice = 9500, lineTotal = null),
        )
        assertEquals(34500L, AutoSum.recompute(items, manual = false))
    }

    @Test
    fun `manual flag stops the auto sum`() {
        val items = listOf(ItemRecord("a", qty = 2.0, unitPrice = 12500, lineTotal = null))
        assertEquals(null, AutoSum.recompute(items, manual = true))
    }

    @Test
    fun `line total wins when present`() {
        val items = listOf(ItemRecord("a", qty = 2.0, unitPrice = 12500, lineTotal = 20000))
        assertEquals(20000L, AutoSum.recompute(items, manual = false))
    }

    @Test
    fun `empty items zero the amount while still automatic`() {
        assertEquals(0L, AutoSum.recompute(emptyList(), manual = false))
    }

}
