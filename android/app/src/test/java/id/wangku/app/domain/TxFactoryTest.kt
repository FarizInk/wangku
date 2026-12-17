package id.wangku.app.domain

import id.wangku.app.core.Iso8601
import id.wangku.app.core.Ids
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

/** Task 10 factory + DTO mapping contracts (Review Focus #3 output side). */
class TxFactoryTest {

    private fun item(nama: String = "nasi goreng", qty: Double = 1.0, unit: Long = 25000, line: Long? = null) =
        ItemRecord(nama, qty, unit, line)

    @Test
    fun `newTx starts blank with a fresh uuid and manual source`() {
        val tx = TxFactory.newTx(clock = { NOW })
        assertTrue(IdRegex.matches(tx.id))
        assertEquals("out", tx.arah)
        assertEquals("manual", tx.source)
        assertEquals(0L, tx.amount)
        assertTrue(tx.items.isEmpty())
        assertEquals(TODAY, tx.tanggal) // injected clock
    }

    @Test
    fun `fromScanDraft maps merchant to pihak and fixes arah to out`() {
        val draft = ScanDraft(arah = null, tanggal = "2026-11-09", total = 412500, merchant = "Indomaret", metodeBayar = "QRIS", items = listOf(item(nama = "aqua", qty = 2.0, unit = 4500)))
        val tx = TxFactory.fromScanDraft(draft, photoId = "ph-1")
        assertEquals("Indomaret", tx.pihak)
        assertEquals("QRIS", tx.dompet)
        assertEquals(412500L, tx.amount)
        assertEquals("scan", tx.source)
        assertEquals("out", tx.arah)
        assertEquals("ph-1", tx.photo)
        assertEquals(1, tx.items.size)
    }

    @Test
    fun `draft without total keeps amount zero without crashing`() {
        val draft = ScanDraft(arah = null, tanggal = null, total = null, merchant = "Warung", metodeBayar = null, items = emptyList())
        val tx = TxFactory.fromScanDraft(draft, photoId = null, clock = { NOW })
        assertEquals(0L, tx.amount)
        assertEquals(TODAY, tx.tanggal) // falls back to today
    }

    @Test
    fun `buildTxInput stamps updated_at at save time and shapes the wire`() {
        val tx = TxFactory.newTx(clock = { TODAY }).copy(amount = 25000, title = "Makan siang")
        val input = TxFactory.buildTxInput(tx, now = { "2026-11-10T03:00:00.000Z" })
        assertEquals("2026-11-10T03:00:00.000Z", input.updatedAt)
        assertEquals("out", input.arah)
        assertEquals(25000, input.amount)
        assertEquals(TODAY, input.tanggal)
    }

    private object IdRegex {
        val matches: (String) -> Boolean = { s ->
            Regex("""^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$""").matches(s)
        }
    }

    private companion object {
        val TODAY = "2026-11-10"
        val NOW = "2026-11-10T03:00:00.000Z"
    }
}
