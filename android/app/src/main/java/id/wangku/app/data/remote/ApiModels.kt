package id.wangku.app.data.remote

import com.squareup.moshi.Json
import com.squareup.moshi.JsonAdapter
import com.squareup.moshi.JsonClass
import com.squareup.moshi.JsonReader
import com.squareup.moshi.JsonWriter
import com.squareup.moshi.Moshi
import java.lang.reflect.Type

/**
 * Wire DTOs — field names carry @Json aliases because the server contract is
 * snake_case (immutable API surface; see CLAUDE.md domain-data clause).
 */
@JsonClass(generateAdapter = true)
data class ItemJson(
    @Json(name = "nama") val nama: String,
    @Json(name = "qty") val qty: Double,
    @Json(name = "unit_price") val unitPrice: Long,
    @Json(name = "line_total") val lineTotal: Long?,
)

@JsonClass(generateAdapter = true)
data class TxJson(
    @Json(name = "id") val id: String,
    @Json(name = "arah") val arah: String,
    @Json(name = "tanggal") val tanggal: String,
    @Json(name = "amount") val amount: Long,
    @Json(name = "title") val title: String?,
    @Json(name = "kategori_id") val kategoriId: String?,
    @Json(name = "pihak") val pihak: String?,
    @Json(name = "dompet") val dompet: String?,
    @Json(name = "catatan") val catatan: String?,
    @Json(name = "photo") val photo: String?,
    @Json(name = "source") val source: String,
    @Json(name = "deleted") val deleted: Boolean,
    @Json(name = "created_at") val createdAt: String,
    @Json(name = "updated_at") val updatedAt: String,
    @Json(name = "items") val items: List<ItemJson>,
)

@JsonClass(generateAdapter = true)
data class PullResponse(
    @Json(name = "transactions") val transactions: List<TxJson>,
    @Json(name = "serverTime") val serverTime: String,
)

@JsonClass(generateAdapter = true)
data class PushRequest(
    @Json(name = "ops") val ops: List<PushOp>,
)

@JsonClass(generateAdapter = true)
data class PushResultJson(
    @Json(name = "id") val id: String,
    @Json(name = "status") val status: String, // applied | stale | error
)

@JsonClass(generateAdapter = true)
data class PushResponse(
    @Json(name = "results") val results: List<PushResultJson>,
)

sealed interface PushOp {
    @JsonClass(generateAdapter = true)
    data class Upsert(val transaction: TxJson) : PushOp

    @JsonClass(generateAdapter = true)
    data class Delete(val id: String, @Json(name = "updated_at") val updatedAt: String) : PushOp
}

/** Two-shape union on the literal `op` key (server zod union mirrored). */
class PushOpAdapter(
    private val txAdapter: JsonAdapter<TxJson>,
) : JsonAdapter<PushOp>() {

    override fun toJson(writer: JsonWriter, value: PushOp?) {
        if (value == null) {
            writer.nullValue()
            return
        }
        writer.beginObject()
        when (value) {
            is PushOp.Upsert -> {
                writer.name("op").value("upsert")
                writer.name("transaction")
                txAdapter.toJson(writer, value.transaction)
            }
            is PushOp.Delete -> {
                writer.name("op").value("delete")
                writer.name("id").value(value.id)
                writer.name("updated_at").value(value.updatedAt)
            }
        }
        writer.endObject()
    }

    override fun fromJson(reader: JsonReader): PushOp? {
        reader.beginObject()
        var op: String? = null
        var transaction: TxJson? = null
        var deleteId: String? = null
        var deleteUpdatedAt: String? = null
        while (reader.hasNext()) {
            when (reader.nextName()) {
                "op" -> op = reader.nextString()
                "transaction" -> transaction = txAdapter.fromJson(reader)!!
                "id" -> deleteId = reader.nextString()
                "updated_at" -> deleteUpdatedAt = reader.nextString()
                else -> reader.skipValue()
            }
        }
        reader.endObject()
        return when (op) {
            "upsert" -> PushOp.Upsert(transaction!!)
            "delete" -> PushOp.Delete(deleteId!!, deleteUpdatedAt ?: error("delete op needs updated_at"))
            else -> error("unknown op: $op")
        }
    }

    override fun toString(): String = "PushOpAdapter"

    companion object {
        /** Factory — builds the tx delegate from the same Moshi instance. */
        val FACTORY = object : JsonAdapter.Factory {
            override fun create(
                type: Type,
                annotations: Set<Annotation>,
                moshi: Moshi,
            ): JsonAdapter<*>? =
                if (type == PushOp::class.java) {
                    PushOpAdapter(moshi.adapter(TxJson::class.java))
                } else {
                    null
                }
        }
    }
}

@JsonClass(generateAdapter = true)
data class LoginRequest(
    @Json(name = "username") val username: String,
    @Json(name = "password") val password: String,
)

@JsonClass(generateAdapter = true)
data class LoginResponse(
    @Json(name = "token") val token: String,
    @Json(name = "user") val user: UserJson,
)

@JsonClass(generateAdapter = true)
data class UserJson(
    @Json(name = "id") val id: String,
    @Json(name = "username") val username: String,
    @Json(name = "role") val role: String,
)

@JsonClass(generateAdapter = true)
data class CategoryJson(
    @Json(name = "id") val id: String,
    @Json(name = "arah") val arah: String,
    @Json(name = "nama") val nama: String,
    @Json(name = "mine") val mine: Boolean,
)

@JsonClass(generateAdapter = true)
data class CategoryListResponse(
    @Json(name = "categories") val categories: List<CategoryJson>,
)

@JsonClass(generateAdapter = true)
data class NewCategoryRequest(
    @Json(name = "arah") val arah: String,
    @Json(name = "nama") val nama: String,
)

@JsonClass(generateAdapter = true)
data class DompetResponse(
    @Json(name = "dompet") val dompet: List<String>,
)

@JsonClass(generateAdapter = true)
data class ScanDraftJson(
    @Json(name = "arah") val arah: String?,
    @Json(name = "tanggal") val tanggal: String?,
    @Json(name = "total") val total: Long?,
    @Json(name = "merchant") val merchant: String?,
    @Json(name = "metode_bayar") val metodeBayar: String?,
    @Json(name = "items") val items: List<ScanItemJson>,
)

@JsonClass(generateAdapter = true)
data class ScanItemJson(
    @Json(name = "nama") val nama: String,
    @Json(name = "qty") val qty: Double,
    @Json(name = "unit_price") val unitPrice: Long,
    @Json(name = "line_total") val lineTotal: Long?,
)

@JsonClass(generateAdapter = true)
data class ScanResponse(
    @Json(name = "draft") val draft: ScanDraftJson,
    @Json(name = "photoId") val photoId: String,
    @Json(name = "warnings") val warnings: List<String>,
)

@JsonClass(generateAdapter = true)
data class TxListResponse(
    @Json(name = "transactions") val transactions: List<TxJson>,
    @Json(name = "summary") val summary: SummaryJson,
)

@JsonClass(generateAdapter = true)
data class SummaryJson(
    @Json(name = "keluar") val keluar: Long,
    @Json(name = "masuk") val masuk: Long,
)

@JsonClass(generateAdapter = true)
data class ChangePasswordRequest(
    @Json(name = "oldPassword") val oldPassword: String,
    @Json(name = "newPassword") val newPassword: String,
)
