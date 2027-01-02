package id.wangku.app.compat

import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.SharingStarted
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.combine
import kotlinx.coroutines.flow.stateIn
import kotlinx.coroutines.flow.update

/**
 * This app against its current server: asked on every open ([refresh]) and told
 * by any request the server refused with 426 ([updateRequired]). Answers are kept
 * per address, so switching servers never carries a lock over.
 */
class CompatMonitor(
    private val appVersion: String,
    private val minServer: String,
    private val address: StateFlow<String>,
    /** The server's answer; null when it can't be reached or fails (keep the last one). */
    private val fetch: suspend (String) -> ServerAnswer?,
    private val store: CompatStoreLike,
    scope: CoroutineScope,
) {
    private val answers = MutableStateFlow<Map<String, ServerAnswer>>(emptyMap())

    private fun answerFor(at: String, known: Map<String, ServerAnswer> = answers.value) = known[at] ?: store.load(at)

    /** The current server's answer, as last heard. */
    val answer: StateFlow<ServerAnswer> = combine(address, answers) { at, known -> answerFor(at, known) }
        .stateIn(scope, SharingStarted.Eagerly, answerFor(address.value))

    val state: StateFlow<Compat> = combine(address, answers) { at, known -> evaluate(appVersion, minServer, answerFor(at, known)) }
        .stateIn(scope, SharingStarted.Eagerly, evaluate(appVersion, minServer, answerFor(address.value)))

    /** The rule on the latest answer, without waiting for [state] to catch up. */
    fun current(): Compat = evaluate(appVersion, minServer, answerFor(address.value))

    private val _dismissed = MutableStateFlow(store.dismissed)

    /** The update whose banner was closed; a newer one shows again. */
    val dismissed: StateFlow<String?> = _dismissed.asStateFlow()

    suspend fun refresh() {
        val at = address.value
        val heard = fetch(at) ?: return
        remember(at, heard)
    }

    /** A request to [at] came back 426: the server needs [minAndroid] at least. */
    fun updateRequired(at: String, minAndroid: String) {
        val last = answerFor(at) as? ServerAnswer.Known
        remember(at, ServerAnswer.Known(last?.version ?: minAndroid, minAndroid, last?.apkUrl ?: LATEST_APK))
    }

    fun dismiss(version: String) {
        store.dismissed = version
        _dismissed.value = version
    }

    private fun remember(at: String, heard: ServerAnswer) {
        store.save(at, heard)
        answers.update { it + (at to heard) }
    }

    companion object {
        const val LATEST_APK = "https://github.com/FarizInk/wangku/releases/latest/download/wangku.apk"
    }
}
