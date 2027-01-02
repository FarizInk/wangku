package id.wangku.app.compat

import id.wangku.app.data.remote.ApiClient
import okhttp3.Interceptor
import okhttp3.Response

/** The name the server reads the app's version from (backend/version). */
const val VERSION_HEADER = "X-Wangku-Version"

/**
 * Sends this app's version with every request, and reports a 426 (the server
 * no longer works with this version) with the min_android it names.
 */
class VersionInterceptor(
    private val version: String,
    private val onUpdateRequired: (minAndroid: String) -> Unit,
) : Interceptor {

    override fun intercept(chain: Interceptor.Chain): Response {
        val response = chain.proceed(chain.request().newBuilder().header(VERSION_HEADER, version).build())
        if (response.code == 426) {
            val min = runCatching { minAndroidIn(response.peekBody(4096).string()) }.getOrNull()
            if (min != null) onUpdateRequired(min)
        }
        return response
    }

    private fun minAndroidIn(body: String): String? =
        ApiClient.moshi.adapter(Map::class.java).fromJson(body)?.get("min_android") as? String
}
