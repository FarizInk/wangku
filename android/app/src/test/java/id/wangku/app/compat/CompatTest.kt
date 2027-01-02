package id.wangku.app.compat

import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class CompatTest {

    private val apk = "https://example.test/wangku.apk"
    private fun server(version: String, min: String = "1.1.0") = ServerAnswer.Known(version, min, apk)

    @Test fun parsesVersions() {
        assertEquals(Semver(1, 2, 3), Semver.parse("1.2.3"))
        assertEquals(Semver(1, 2, 3), Semver.parse("1.2.3-dev"))
        assertEquals(Semver(10, 0, 12), Semver.parse("10.0.12+7"))
        listOf("", "dev", "1.2", "1.2.3.4", "01.2.3", "a.b.c").forEach { assertNull(it, Semver.parse(it)) }
    }

    @Test fun comparesNumerically() {
        assert(Semver.parse("1.9.0")!! < Semver.parse("1.10.0")!!)
        assert(Semver.parse("2.0.0")!! > Semver.parse("1.99.99")!!)
    }

    @Test fun nothingKnownIsOk() = assertEquals(Compat.Ok, evaluate("1.1.0", "1.1.0", ServerAnswer.Unknown))

    @Test fun devServerIsOk() = assertEquals(Compat.Ok, evaluate("1.1.0", "9.0.0", server("dev", "1.0.0")))

    @Test fun devServerStillRefusesTooOldApps() =
        assertEquals(Compat.AppTooOld("1.2.0", apk), evaluate("1.1.0", "1.1.0", server("dev", "1.2.0")))

    @Test fun serverWithoutVersionIsTooOld() =
        assertEquals(Compat.ServerTooOld(null), evaluate("1.1.0", "1.1.0", ServerAnswer.Missing))

    @Test fun appBelowMinAndroidIsLocked() =
        assertEquals(Compat.AppTooOld("1.2.0", apk), evaluate("1.1.0", "1.1.0", server("1.2.0", "1.2.0")))

    @Test fun serverBelowMinServerIsLocked() =
        assertEquals(Compat.ServerTooOld("1.0.5"), evaluate("1.1.0", "1.1.0", server("1.0.5", "1.0.0")))

    @Test fun newerServerOffersTheUpdate() =
        assertEquals(Compat.UpdateAvailable("1.2.0", apk), evaluate("1.1.0", "1.1.0", server("1.2.0")))

    @Test fun olderButGoodEnoughServerIsOk() =
        assertEquals(Compat.Ok, evaluate("1.2.0", "1.1.0", server("1.1.0")))

    @Test fun sameVersionIsOk() = assertEquals(Compat.Ok, evaluate("1.1.0", "1.1.0", server("1.1.0")))

    @Test fun tooOldWinsOverUpdate() =
        assertEquals(Compat.AppTooOld("2.0.0", apk), evaluate("1.4.0", "1.1.0", server("2.1.0", "2.0.0")))
}
