package id.wangku.app.data.remote

import com.squareup.moshi.Moshi
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

/** Contract fixtures copied from the backend zod schemas (api.tx.ts). */
class ContractSerializationTest {

    private val moshi = Moshi.Builder().add(PushOpAdapter.FACTORY).build()
    private val txJsonAdapter = moshi.adapter(TxJson::class.java)
    private val pullAdapter = moshi.adapter(PullResponse::class.java)
    private val pushAdapter = moshi.adapter(PushRequest::class.java)

    @Test
    fun `transaction json parses with the exact contract shape`() {
        val json = """
        {
          "id": "11111111-2222-3333-4444-555555555555",
          "arah": "out",
          "tanggal": "2026-11-05",
          "amount": 25000,
          "title": "Makan siang",
          "kategori_id": null,
          "pihak": "Warteg",
          "dompet": "Tunai",
          "catatan": null,
          "photo": null,
          "source": "manual",
          "deleted": false,
          "created_at": "2026-11-10T03:00:00.000Z",
          "updated_at": "2026-11-10T03:00:00.000Z",
          "items": [
            {"nama": "nasi goreng", "qty": 1.0, "unit_price": 25000, "line_total": 25000}
          ]
        }
        """.trimIndent()
        val parsed = txJsonAdapter.fromJson(json)!!
        assertEquals("out", parsed.arah)
        assertEquals(25000L, parsed.amount)
        assertEquals("Makan siang", parsed.title)
        assertNull(parsed.kategoriId)
        assertNull(parsed.catatan)
        assertEquals("manual", parsed.source)
        assertEquals(false, parsed.deleted)
        assertEquals(1, parsed.items.size)
        assertEquals("nasi goreng", parsed.items[0].nama)
        assertEquals(25000L, parsed.items[0].unitPrice)
        assertEquals(25000L, parsed.items[0].lineTotal)
    }

    @Test
    fun `pull response carries tombstones and serverTime`() {
        val json = """
        {
          "transactions": [
            {
              "id": "tx-dead", "arah": "out", "tanggal": "2026-11-05",
              "amount": 1000, "title": null, "kategori_id": null, "pihak": null,
              "dompet": null, "catatan": null, "photo": null, "source": "manual",
              "deleted": true,
              "created_at": "2026-11-05T00:00:00.000Z", "updated_at": "2026-11-06T00:00:00.000Z",
              "items": []
            }
          ],
          "serverTime": "2026-11-10T03:30:00.000Z"
        }
        """.trimIndent()
        val parsed = pullAdapter.fromJson(json)!!
        assertEquals(true, parsed.transactions[0].deleted)
        assertEquals("2026-11-10T03:30:00.000Z", parsed.serverTime)
    }

    @Test
    fun `push request serializes both op kinds`() {
        val upsert = PushRequest(
            ops = listOf(
                PushOp.Upsert(
                    transaction = TxJson(
                        id = "tx-1", arah = "out", tanggal = "2026-11-05", amount = 25000,
                        title = "Makan siang", kategoriId = null, pihak = "Warteg", dompet = "Tunai",
                        catatan = null, photo = null, source = "manual", deleted = false,
                        createdAt = "2026-11-10T03:00:00.000Z",
                        updatedAt = "2026-11-10T03:00:00.000Z",
                        items = listOf(ItemJson(nama = "nasi goreng", qty = 1.0, unitPrice = 25000, lineTotal = 25000)),
                    ),
                ),
                PushOp.Delete(id = "tx-2", updatedAt = "2026-11-10T03:01:00.000Z"),
            ),
        )
        val json = pushAdapter.toJson(upsert)
        // both literals present, delete carries id+updated_at only
        assertEquals(true, json.contains("\"op\":\"upsert\"") || json.contains("\"op\": \"upsert\""))
        assertEquals(true, json.contains("\"op\":\"delete\"") || json.contains("\"op\": \"delete\""))
        val back = pushAdapter.fromJson(json)!!
        assertEquals(2, back.ops.size)
        assertEquals("tx-1", (back.ops[0] as PushOp.Upsert).transaction.id)
        assertEquals("tx-2", (back.ops[1] as PushOp.Delete).id)
        assertEquals("2026-11-10T03:01:00.000Z", (back.ops[1] as PushOp.Delete).updatedAt)
    }
}
