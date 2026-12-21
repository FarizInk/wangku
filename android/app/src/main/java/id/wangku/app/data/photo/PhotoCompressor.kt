package id.wangku.app.data.photo

import android.content.Context
import android.graphics.Bitmap
import android.graphics.BitmapFactory
import android.graphics.Matrix
import android.media.ExifInterface
import android.net.Uri
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import java.io.ByteArrayOutputStream
import java.io.File
import java.io.IOException
import java.io.InputStream
import java.util.UUID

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

    /** The largest power of two that still decodes at least [maxSide] on the longest side. */
    fun sampleSize(longest: Int, maxSide: Int = TARGET_MAX_SIDE): Int {
        var size = 1
        while (longest / (size * 2) >= maxSide) size *= 2
        return size
    }

    fun toJpeg(source: Bitmap, quality: Int = TARGET_QUALITY): ByteArray {
        val sink = ByteArrayOutputStream()
        source.compress(Bitmap.CompressFormat.JPEG, quality, sink)
        return sink.toByteArray()
    }
}

/** Turns a picked or captured photo into the JPEG kept until its upload. */
class PhotoPipeline(private val context: Context) {

    private val receiptsDir: File
        get() = File(context.filesDir, "receipts").apply { mkdirs() }

    /** Decodes, downscales and stores [uri]; throws IOException when it is no readable image. */
    suspend fun storeJpeg(uri: Uri): File = withContext(Dispatchers.IO) {
        val bytes = PhotoCompressor.toJpeg(PhotoCompressor.downscale(decodeUpright(uri)))
        File(receiptsDir, "${UUID.randomUUID()}.jpg").apply { writeBytes(bytes) }
    }

    /** Subsampled first, so a 50MP gallery photo does not exhaust the heap; turned by its EXIF. */
    private fun decodeUpright(uri: Uri): Bitmap {
        val bounds = BitmapFactory.Options().apply { inJustDecodeBounds = true }
        open(uri).use { BitmapFactory.decodeStream(it, null, bounds) }
        val options = BitmapFactory.Options().apply {
            inSampleSize = PhotoCompressor.sampleSize(maxOf(bounds.outWidth, bounds.outHeight))
        }
        val bitmap = open(uri).use { BitmapFactory.decodeStream(it, null, options) }
            ?: throw IOException("not an image")
        val degrees = open(uri).use { ExifInterface(it) }.rotation()
        if (degrees == 0f) return bitmap
        val turn = Matrix().apply { postRotate(degrees) }
        return Bitmap.createBitmap(bitmap, 0, 0, bitmap.width, bitmap.height, turn, true)
    }

    private fun open(uri: Uri): InputStream =
        context.contentResolver.openInputStream(uri) ?: throw IOException("cannot open the photo")

    private fun ExifInterface.rotation(): Float =
        when (getAttributeInt(ExifInterface.TAG_ORIENTATION, ExifInterface.ORIENTATION_NORMAL)) {
            ExifInterface.ORIENTATION_ROTATE_90 -> 90f
            ExifInterface.ORIENTATION_ROTATE_180 -> 180f
            ExifInterface.ORIENTATION_ROTATE_270 -> 270f
            else -> 0f
        }
}
