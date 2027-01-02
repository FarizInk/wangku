package id.wangku.app.compat

import id.wangku.app.data.remote.ApiClient
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.runInterruptible
import okhttp3.OkHttpClient
import okhttp3.Request
import java.io.IOException
import java.util.concurrent.TimeUnit

/** A short-lived client for the open-time check: no token, no redirects. */
fun versionClient(): OkHttpClient = OkHttpClient.Builder()
    .callTimeout(5, TimeUnit.SECONDS)
    .followRedirects(false)
    .build()

/**
 * Asks [address]'s /api/version. A 404 means a server from before 1.1.0; a
 * failure, a 5xx or an answer that isn't Wangku's leaves the last one standing.
 */
suspend fun fetchServerAnswer(client: OkHttpClient, address: String): ServerAnswer? = runInterruptible(Dispatchers.IO) {
    try {
        client.newCall(Request.Builder().url(address + "api/version").build()).execute().use { response ->
            when {
                response.code == 404 -> ServerAnswer.Missing
                !response.isSuccessful -> null
                else -> {
                    val body = ApiClient.moshi.adapter(Map::class.java).fromJson(response.body?.string().orEmpty())
                    val version = body?.get("version") as? String
                    val min = body?.get("min_android") as? String
                    val apk = body?.get("apk_url") as? String
                    if (version != null && min != null && apk != null) ServerAnswer.Known(version, min, apk) else null
                }
            }
        }
    } catch (_: IOException) {
        null
    } catch (_: com.squareup.moshi.JsonDataException) {
        null
    } catch (_: com.squareup.moshi.JsonEncodingException) {
        null
    }
}
