package id.wangku.app.data.remote

import okhttp3.Interceptor
import okhttp3.Response

/** Adds the bearer token to every API call except the login endpoint. */
class AuthInterceptor(private val tokenProvider: () -> String?) : Interceptor {

    override fun intercept(chain: Interceptor.Chain): Response {
        val request = chain.request()
        val isLogin = request.url.encodedPath.endsWith("api/auth/login")
        val token = tokenProvider()
        val outgoing = if (!isLogin && token != null) {
            request.newBuilder().header("Authorization", "Bearer $token").build()
        } else {
            request
        }
        return chain.proceed(outgoing)
    }
}
