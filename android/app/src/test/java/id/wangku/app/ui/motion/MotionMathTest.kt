package id.wangku.app.ui.motion

import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

/** Pins design/05 motion recipes at the pure-math level (Review Focus #5). */
class MotionMathTest {

    @Test
    fun `stagger delay starts at zero and rises 35ms per item`() {
        assertEquals(0L, GalaxyMotion.staggerDelay(0))
        assertEquals(35L, GalaxyMotion.staggerDelay(1))
        assertEquals(70L, GalaxyMotion.staggerDelay(2))
    }

    @Test
    fun `stagger delay caps at 6 x 35`() {
        assertEquals(210L, GalaxyMotion.staggerDelay(6))
        assertEquals(210L, GalaxyMotion.staggerDelay(10))
        assertEquals(210L, GalaxyMotion.staggerDelay(99))
    }

    @Test
    fun `reduced motion flag is scale zero`() {
        assertTrue(GalaxyMotion.reducedMotion(0f))
        assertTrue(!GalaxyMotion.reducedMotion(1f))
    }
}
