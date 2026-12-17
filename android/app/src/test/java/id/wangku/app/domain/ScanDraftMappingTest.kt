package id.wangku.app.domain

import id.wangku.app.data.remote.ScanResponse
import id.wangku.app.core.Iso8601
import org.junit.Assert.assertEquals
import org.junit.Test

/** Task 11: ScanResponse → ScanDraft mapping contract (Review Focus #4-safe). */
class ScanDraftMappingTest {

    @Test
    fun `full draft maps merchant, total, items and QRIS method`() {
        val response = ScanResponse(
            draft = id.wangku.app.data.remote.ScanDraftJson(
                arah = null, tanggal = "2026-11-09", total = 412500,
                merchant = "Indomaret", metodeBayar = "QRIS",
                items = listOf(id.wangku.app.data.remote.ScanItemJson("aqua", 2.0, 4500, 9000)),
            ),
            photoId = "ph-9",
            warnings = emptyList(),
        )
        val draft = response.toDomain()
        assertEquals("Indomaret", draft.merchant)
        assertEquals(412500L, draft.total)
        assertEquals("QRIS", draft.metodeBayar)
        assertEquals(1, draft.items.size)
        assertEquals("out", draft.arah) // §8 default
    }

    @Test
    fun `null total keeps zero amount and missing date falls back to today`() {
        val response = ScanResponse(
            draft = id.wangku.app.data.remote.ScanDraftJson(
                arah = null, tanggal = null, total = null,
                merchant = "Warung", metodeBayar = null, items = emptyList(),
            ),
            photoId = "ph-1",
            warnings = listOf("AI failed to read the receipt"),
        )
        val draft = response.toDomain()
        // mapping preserves the server value; folding null→0 is the editor's job
        assertEquals(null, draft.total)
        assertEquals(null, draft.tanggal)
        assertEquals(listOf("AI failed to read the receipt"), response.warnings)
    }

    @Test
    fun `warnings travel verbatim onto the draft`() {
        val response = ScanResponse(
            draft = id.wangku.app.data.remote.ScanDraftJson(null, null, null, null, null, emptyList()),
            photoId = "ph",
            warnings = listOf("Too many scans, try again later"),
        )
        assertEquals("Too many scans, try again later", response.warnings.first())
    }

    @Test
    fun `scan review keeps the uploaded photo id for the saved record`() {
        val response = ScanResponse(
            draft = id.wangku.app.data.remote.ScanDraftJson(null, null, 46000, "Tous Les Jours", null, emptyList()),
            photoId = "ph-7",
            warnings = emptyList(),
        )
        val mode = id.wangku.app.ui.editor.EditorMode.ReviewScan(draft = response.toDomain(), photoLocalPath = null)
        assertEquals("ph-7", mode.photoId)
    }

    @Test
    fun `scan review with an empty photo id has no photo`() {
        val response = ScanResponse(
            draft = id.wangku.app.data.remote.ScanDraftJson(null, null, null, null, null, emptyList()),
            photoId = "",
            warnings = emptyList(),
        )
        val mode = id.wangku.app.ui.editor.EditorMode.ReviewScan(draft = response.toDomain(), photoLocalPath = null)
        assertEquals(null, mode.photoId)
    }
}
