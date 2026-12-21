package id.wangku.app.data.remote

import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import okhttp3.HttpUrl.Companion.toHttpUrlOrNull

/** Hosts that may speak plain http: this device and the emulator's host. */
private val LOCAL_HOSTS = setOf("localhost", "10.0.2.2")

/**
 * What the user typed as a server address, ready for Retrofit: https (http only
 * for [LOCAL_HOSTS]), no query, one trailing slash. Null when it isn't one.
 */
fun normalizeServerAddress(input: String): String? {
    val typed = input.trim()
    if (typed.isEmpty() || typed.any(Char::isWhitespace)) return null
    val url = if ("://" in typed) {
        typed.toHttpUrlOrNull()
    } else {
        "https://$typed".toHttpUrlOrNull()?.let {
            if (it.host in LOCAL_HOSTS) "http://$typed".toHttpUrlOrNull() else it
        }
    } ?: return null
    if (!url.isHttps && url.host !in LOCAL_HOSTS) return null
    val path = url.encodedPath.trimEnd('/')
    return url.newBuilder().username("").password("").query(null).fragment(null)
        .encodedPath("$path/").build().toString()
}

/** The server this app talks to: the user's own, or the one built in. */
class Servers(private val store: TokenStoreLike, builtIn: String) {

    val default: String = normalizeServerAddress(builtIn) ?: error("bad default server: $builtIn")

    private val _address = MutableStateFlow(store.baseUrl?.let(::normalizeServerAddress) ?: default)
    val address: StateFlow<String> = _address

    /** Switches to a normalized [address]. Only while signed out: the token belongs to the old one. */
    fun use(address: String) {
        check(store.token == null) { "sign out before changing the server" }
        store.baseUrl = address.takeIf { it != default }
        _address.value = address
    }
}
