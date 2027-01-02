package id.wangku.app.compat

import kotlinx.coroutines.ExperimentalCoroutinesApi
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.test.UnconfinedTestDispatcher
import kotlinx.coroutines.test.runTest
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

@OptIn(ExperimentalCoroutinesApi::class)
class CompatMonitorTest {

    private class FakeStore : CompatStoreLike {
        val saved = mutableMapOf<String, ServerAnswer>()
        override fun load(address: String) = saved[address] ?: ServerAnswer.Unknown
        override fun save(address: String, answer: ServerAnswer) { saved[address] = answer }
        override var dismissed: String? = null
    }

    private val a = "https://a.test/"
    private val b = "https://b.test/"
    private val apk = "https://example.test/wangku.apk"

    @Test fun offlineKeepsTheRememberedLock() = runTest(UnconfinedTestDispatcher()) {
        val store = FakeStore().apply { saved[a] = ServerAnswer.Known("2.0.0", "2.0.0", apk) }
        val monitor = CompatMonitor("1.1.0", "1.1.0", MutableStateFlow(a), { null }, store, backgroundScope)

        monitor.refresh()

        assertEquals(Compat.AppTooOld("2.0.0", apk), monitor.state.value)
    }

    @Test fun offlineWithNothingRememberedIsOk() = runTest(UnconfinedTestDispatcher()) {
        val monitor = CompatMonitor("1.1.0", "1.1.0", MutableStateFlow(a), { null }, FakeStore(), backgroundScope)
        monitor.refresh()
        assertEquals(Compat.Ok, monitor.state.value)
    }

    @Test fun refreshRemembersTheAnswer() = runTest(UnconfinedTestDispatcher()) {
        val store = FakeStore()
        val monitor = CompatMonitor(
            "1.1.0", "1.1.0", MutableStateFlow(a), { ServerAnswer.Known("1.2.0", "1.1.0", apk) }, store, backgroundScope,
        )
        monitor.refresh()
        assertEquals(Compat.UpdateAvailable("1.2.0", apk), monitor.state.value)
        assertEquals(ServerAnswer.Known("1.2.0", "1.1.0", apk), store.saved[a])
    }

    @Test fun answerIsPerAddress() = runTest(UnconfinedTestDispatcher()) {
        val address = MutableStateFlow(a)
        val monitor = CompatMonitor("1.1.0", "1.1.0", address, { null }, FakeStore(), backgroundScope)
        monitor.updateRequired(a, "2.0.0")
        assertEquals(true, monitor.state.value.locked)

        address.value = b

        assertEquals(Compat.Ok, monitor.state.value)
    }

    @Test fun a426LocksWithoutAFreshCheck() = runTest(UnconfinedTestDispatcher()) {
        val store = FakeStore().apply { saved[a] = ServerAnswer.Known("1.1.0", "1.1.0", apk) }
        val monitor = CompatMonitor("1.1.0", "1.1.0", MutableStateFlow(a), { null }, store, backgroundScope)
        assertEquals(Compat.Ok, monitor.state.value)

        monitor.updateRequired(a, "1.3.0")

        assertEquals(Compat.AppTooOld("1.3.0", apk), monitor.state.value)
    }

    @Test fun a426FromANeverCheckedServerStillLocks() = runTest(UnconfinedTestDispatcher()) {
        val monitor = CompatMonitor("1.1.0", "1.1.0", MutableStateFlow(a), { null }, FakeStore(), backgroundScope)
        monitor.updateRequired(a, "1.3.0")
        assertEquals(Compat.AppTooOld("1.3.0", CompatMonitor.LATEST_APK), monitor.state.value)
    }

    @Test fun currentReflectsARefreshAtOnce() = runTest(UnconfinedTestDispatcher()) {
        val monitor = CompatMonitor(
            "1.1.0", "1.1.0", MutableStateFlow(a), { ServerAnswer.Known("1.0.5", "1.0.0", apk) }, FakeStore(), backgroundScope,
        )
        assertEquals(Compat.Ok, monitor.current())
        monitor.refresh()
        assertEquals(Compat.ServerTooOld("1.0.5"), monitor.current())
    }

    @Test fun dismissingHidesOnlyThatVersion() = runTest(UnconfinedTestDispatcher()) {
        val store = FakeStore()
        val monitor = CompatMonitor("1.1.0", "1.1.0", MutableStateFlow(a), { null }, store, backgroundScope)
        assertNull(monitor.dismissed.value)
        monitor.dismiss("1.2.0")
        assertEquals("1.2.0", monitor.dismissed.value)
        assertEquals("1.2.0", store.dismissed)
    }
}
