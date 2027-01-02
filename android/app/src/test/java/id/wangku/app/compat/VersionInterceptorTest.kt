package id.wangku.app.compat

import kotlinx.coroutines.test.runTest
import okhttp3.Interceptor
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Protocol
import okhttp3.Request
import okhttp3.Response
import okhttp3.ResponseBody.Companion.toResponseBody
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Test

class VersionInterceptorTest {

    /** Answers every call itself, so nothing touches the network. */
    private fun answering(code: Int, body: String, seen: MutableList<Request> = mutableListOf()) = Interceptor { chain ->
        seen += chain.request()
        Response.Builder()
            .request(chain.request())
            .protocol(Protocol.HTTP_1_1)
            .code(code)
            .message("x")
            .body(body.toResponseBody("application/json".toMediaType()))
            .build()
    }

    private fun call(client: OkHttpClient, url: String = "https://a.test/api/dompet") =
        client.newCall(Request.Builder().url(url).build()).execute().use { it.code }

    @Test fun sendsTheVersion() {
        val seen = mutableListOf<Request>()
        val client = OkHttpClient.Builder()
            .addInterceptor(VersionInterceptor("1.1.0") { error("no 426 here") })
            .addInterceptor(answering(200, "{}", seen))
            .build()
        call(client)
        assertEquals("1.1.0", seen.single().header(VERSION_HEADER))
    }

    @Test fun reportsA426WithItsMinimum() {
        var reported: String? = null
        val client = OkHttpClient.Builder()
            .addInterceptor(VersionInterceptor("1.1.0") { reported = it })
            .addInterceptor(answering(426, """{"error":"update_required","min_android":"1.3.0"}"""))
            .build()
        assertEquals(426, call(client))
        assertEquals("1.3.0", reported)
    }

    @Test fun ignoresA426ThatIsntOurs() {
        var reported: String? = null
        val client = OkHttpClient.Builder()
            .addInterceptor(VersionInterceptor("1.1.0") { reported = it })
            .addInterceptor(answering(426, "<html>upgrade</html>"))
            .build()
        call(client)
        assertNull(reported)
    }

    private fun fetcher(code: Int, body: String) =
        OkHttpClient.Builder().addInterceptor(answering(code, body)).build()

    @Test fun fetchReadsTheAnswer() = runTest {
        val answer = fetchServerAnswer(
            fetcher(200, """{"version":"1.2.0","min_android":"1.1.0","apk_url":"https://x.test/a.apk"}"""),
            "https://a.test/",
        )
        assertEquals(ServerAnswer.Known("1.2.0", "1.1.0", "https://x.test/a.apk"), answer)
    }

    @Test fun fetch404IsAnOldServer() = runTest {
        assertEquals(ServerAnswer.Missing, fetchServerAnswer(fetcher(404, """{"error":"not found"}"""), "https://a.test/"))
    }

    @Test fun fetchFailureKeepsTheLastAnswer() = runTest {
        assertNull(fetchServerAnswer(fetcher(502, "bad gateway"), "https://a.test/"))
        assertNull(fetchServerAnswer(fetcher(200, "<html>captive portal</html>"), "https://a.test/"))
    }
}
