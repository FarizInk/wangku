package id.wangku.app.data.remote

import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.runInterruptible
import okhttp3.OkHttpClient
import okhttp3.Request
import java.io.IOException
import java.util.concurrent.TimeUnit

enum class ServerStatus {
    Checking,
    Online,

    /** No answer, or an error from whatever stands in front of it. */
    Down,

    /** This phone has no network, which says nothing about the server. */
    Offline,

    /** Something answers there, but it isn't Wangku. */
    NotWangku,
}

/** Asks a server's /healthz, without the token, whether it is a healthy Wangku. */
class ServerCheck(private val hasNetwork: () -> Boolean) {

    // no redirects: the API's POSTs would not survive one
    private val client = OkHttpClient.Builder()
        .callTimeout(5, TimeUnit.SECONDS)
        .followRedirects(false)
        .build()

    suspend fun check(address: String): ServerStatus = runInterruptible(Dispatchers.IO) {
        try {
            client.newCall(Request.Builder().url(address + "healthz").build()).execute().use { response ->
                when {
                    response.code >= 500 -> ServerStatus.Down
                    response.isSuccessful && HEALTHY.matches(response.peekBody(64).string().trim()) -> ServerStatus.Online
                    else -> ServerStatus.NotWangku
                }
            }
        } catch (_: IOException) {
            if (hasNetwork()) ServerStatus.Down else ServerStatus.Offline
        }
    }

    private companion object {
        val HEALTHY = Regex("""\{\s*"ok"\s*:\s*true\s*\}""")
    }
}
