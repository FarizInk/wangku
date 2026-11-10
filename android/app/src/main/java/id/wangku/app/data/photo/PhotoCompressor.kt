package id.wangku.app.data.photo

import android.content.Context
import android.graphics.Bitmap
import android.graphics.BitmapFactory
import java.io.ByteArrayOutputStream
import java.io.File
import java.util.UUID
import kotlin.math.min

/**
 * Receipt photo compression (README android-2 note): target < 1MB, JPEG q70,
 * max side 1600. Files live in filesDir/receipts/<uuid>.jpg until upload.
 */
object PhotoCompressor {

    const val TARGET_MAX_SIDE = 1600
    const val TARGET_QUALITY = 70

    fun downscale(source: Bitmap, maxSide: Int = TARGET_MAX_SIDE): Bitmap {
        val longest = maxOf(source.width, source.height)
        if (longest <= maxSide) return source
        val ratio = maxSide.toFloat() / longest
        val w = (source.width * ratio).toInt()
        val h = (source.height * ratio).toInt()
        return Bitmap.createScaledBitmap(source, w.coerceAtLeast(1), h.coerceAtLeast(1), true)
    }

    fun toJpeg(source: Bitmap, quality: Int = TARGET_QUALITY): ByteArray {
        val sink = ByteArrayOutputStream()
        source.compress(Bitmap.CompressFormat.JPEG, quality, sink)
        return sink.toByteArray()
    }
}

/** Compression + storage + upload + patch (Review Focus #4 full dance). */
class PhotoPipeline(
    private val context: Context,
    private val upload: suspend (File) -> String, // returns photoId
) {

    private val receiptsDir: File
        get() = File(context.filesDir, "receipts").apply { mkdirs() }

    suspend fun storeJpeg(uri: android.net.Uri): File {
        val bmp = BitmapFactory.decodeStream(context.contentResolver.openInputStream(uri))
        val scaled = PhotoCompressor.downscale(bmp)
        val bytes = PhotoCompressor.toJpeg(scaled)
        return File(receiptsDir, "${UUID.randomUUID()}.jpg").apply { writeBytes(bytes) }
    }

    /** Upload each pending local photo → patch row; delete the file only on success. */
    suspend fun uploadPending(
        pending: List<PendingRow>,
        patch: suspend (txId: String, photoId: String) -> Unit,
    ) {
        for (row in pending) {
            val path = row.localPhotoPath ?: continue
            val file = File(path)
            if (!file.exists()) continue
            try {
                val photoId = upload(file)
                patch(row.id, photoId)
                file.delete()
            } catch (_: Exception) {
                // keep both record + file for the next cycle (spec §8 offline dance)
            }
        }
    }

    data class PendingRow(val id: String, val localPhotoPath: String?)
}
