package id.wangku.app.data

import id.wangku.app.domain.ItemRecord
import id.wangku.app.domain.TransactionRecord
import id.wangku.app.data.local.toEntity
import id.wangku.app.data.local.toRecord
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

/** Entity↔domain mappers round-trip and null-correctness (Task 2 RED). */
class MappingTest {

    private fun rec(
        arah: String = "out",
        title: String? = "Makan siang",
        deleted: Boolean = false,
        items: List<ItemRecord> = emptyList(),
    ) = TransactionRecord(
        id = "11111111-2222-3333-4444-555555555555",
        arah = arah,
        tanggal = "2026-11-05",
        amount = 25000,
        title = title,
        kategoriId = "kat-1",
        pihak = "Warteg Bu Siti",
        dompet = "Tunai",
        catatan = null,
        photo = null,
        localPhotoPath = null,
        source = "manual",
        items = items,
        needsPush = false,
        deleted = deleted,
        createdAt = "2026-11-10T03:00:00.000Z",
        updatedAt = "2026-11-10T03:00:00.000Z",
    )

    @Test
    fun `record to entity and back is lossless`() {
        // items live in a child table, so the round trip carries them
        // explicitly: toEntity + item rows mapped back.
        val r = rec(items = listOf(ItemRecord(nama = "nasi goreng", qty = 1.0, unitPrice = 25000, lineTotal = 25000)))
        val back = r.toEntity().toRecord(r.items)
        assertEquals(r, back)
    }

    @Test
    fun `nullable fields stay null through the round trip`() {
        val r = rec(title = null).copy(kategoriId = null, pihak = null, dompet = null)
        val back = r.toEntity().toRecord()
        assertEquals(null, back.title)
        assertEquals(null, back.kategoriId)
        assertEquals(null, back.pihak)
        assertEquals(null, back.dompet)
        assertEquals(null, back.catatan)
        assertEquals(null, back.photo)
    }

    @Test
    fun `tombstones are data not errors`() {
        val back = rec(deleted = true).toEntity().toRecord()
        assertTrue(back.deleted)
    }
}
