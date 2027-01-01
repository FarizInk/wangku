package id.wangku.app.ui.recap

import id.wangku.app.domain.TransactionRecord
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.flowOf
import kotlinx.coroutines.test.UnconfinedTestDispatcher
import kotlinx.coroutines.test.resetMain
import kotlinx.coroutines.test.setMain
import org.junit.After
import org.junit.Assert.assertEquals
import org.junit.Before
import org.junit.Test

@OptIn(ExperimentalCoroutinesApi::class)
class RecapViewModelTest {

    @Before fun main() = Dispatchers.setMain(UnconfinedTestDispatcher())
    @After fun reset() = Dispatchers.resetMain()

    private fun tx(month: String, arah: String, amount: Long, kat: String? = "f") = TransactionRecord(
        id = "$month$arah$amount", arah = arah, tanggal = "$month-10", amount = amount, title = null,
        kategoriId = kat, pihak = null, dompet = null, catatan = null, photo = null, localPhotoPath = null,
        source = "manual", items = emptyList(), needsPush = false, deleted = false, createdAt = "", updatedAt = "",
    )

    private val data = mapOf(
        "2026-11" to listOf(tx("2026-11", "out", 30000), tx("2026-11", "in", 100000)),
        "2026-12" to listOf(tx("2026-12", "out", 60000)),
    )

    private fun vm(start: String) = RecapViewModel(
        start = start,
        observeMonth = { m -> flowOf(data[m].orEmpty()) },
        names = flowOf(mapOf("f" to "Food")),
    )

    @Test
    fun `starts on the given month`() {
        val state = vm("2026-11").state.value
        assertEquals("2026-11", state.month)
        assertEquals("November 2026", state.monthLabel)
    }

    @Test
    fun `previous and next month wrap the year`() {
        val vm = vm("2027-01")
        vm.previousMonth()
        assertEquals("2026-12", vm.state.value.month)
        vm.nextMonth()
        vm.nextMonth()
        assertEquals("2027-02", vm.state.value.month)
    }

    @Test
    fun `show jumps to a trend month`() {
        val vm = vm("2026-12")
        vm.show("2026-08")
        assertEquals("2026-08", vm.state.value.month)
        assertEquals("2026-08", vm.state.value.trend.last().month)
        assertEquals(6, vm.state.value.trend.size)
    }

    @Test
    fun `totals and categories follow the selected month`() {
        val vm = vm("2026-11")
        assertEquals(MonthTotals(30000, 100000), vm.state.value.totals)
        assertEquals(listOf(CategoryRow("Food", 30000, 100)), vm.state.value.out)
        assertEquals(listOf(CategoryRow("Food", 100000, 100)), vm.state.value.income)
        vm.nextMonth()
        assertEquals(MonthTotals(60000, 0), vm.state.value.totals)
        assertEquals(listOf(50, 100), vm.state.value.trend.takeLast(2).map { it.heightPercent })
        assertEquals(true, vm.state.value.trend.last().selected)
    }
}
