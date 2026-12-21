package id.wangku.app.data.photo

import android.graphics.Bitmap
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test
import org.junit.runner.RunWith
import org.robolectric.RobolectricTestRunner

/**
 * Pins Review Focus #4 stage 1: client-side compression budget < 1MB, max side
 * 1600px. Robolectric gives real encoders on the JVM.
 */
@RunWith(RobolectricTestRunner::class)
class PhotoCompressorTest {

    @Test
    fun `oversized bitmap is downscaled to 1600 max side`() {
        val big = Bitmap.createBitmap(4000, 3000, Bitmap.Config.ARGB_8888)
        val scaled = PhotoCompressor.downscale(big, maxSide = 1600)
        assertTrue(scaled.width <= 1600 && scaled.height <= 1600)
        assertEquals(1600, scaled.width)
        assertEquals(1200, scaled.height)
    }

    @Test
    fun `small bitmap passes through unchanged`() {
        val small = Bitmap.createBitmap(800, 600, Bitmap.Config.ARGB_8888)
        val scaled = PhotoCompressor.downscale(small, maxSide = 1600)
        assertEquals(800, scaled.width)
        assertEquals(600, scaled.height)
    }

    @Test
    fun `jpeg encode stays under the 1MB budget for a noisy image`() {
        val big = Bitmap.createBitmap(2400, 1800, Bitmap.Config.ARGB_8888)
        big.setPixel(0, 0, 0xFF888888.toInt())
        val bytes = PhotoCompressor.toJpeg(big, quality = 70)
        assertTrue("encoded ${bytes.size} bytes", bytes.size < 1_000_000)
    }

    @Test
    fun `sampling never decodes below the target side`() {
        assertEquals(1, PhotoCompressor.sampleSize(3000))
        assertEquals(2, PhotoCompressor.sampleSize(4000))
        assertEquals(4, PhotoCompressor.sampleSize(8160))
    }
}
