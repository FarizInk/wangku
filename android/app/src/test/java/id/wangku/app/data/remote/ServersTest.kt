package id.wangku.app.data.remote

import id.wangku.app.data.FakeTokenStore
import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertThrows
import org.junit.Test
import java.net.ServerSocket
import kotlin.concurrent.thread

class ServersTest {

    @Test
    fun `typed addresses become https with one trailing slash`() {
        val cases = mapOf(
            "wangku.example.com" to "https://wangku.example.com/",
            "  https://wangku.example.com/// " to "https://wangku.example.com/",
            "https://example.com:8443/money" to "https://example.com:8443/money/",
            "https://me:secret@example.com/?a=1#b" to "https://example.com/",
            "localhost:3000" to "http://localhost:3000/",
            "http://10.0.2.2:3000" to "http://10.0.2.2:3000/",
        )
        for ((typed, address) in cases) assertEquals(typed, address, normalizeServerAddress(typed))
    }

    @Test
    fun `plain http elsewhere and nonsense are refused`() {
        for (typed in listOf("", "   ", "http://192.168.1.10", "http://example.com", "ftp://example.com", "my server", "https://")) {
            assertNull(typed, normalizeServerAddress(typed))
        }
    }

    @Test
    fun `a custom server is kept, the default is not stored`() {
        val store = FakeTokenStore()
        val servers = Servers(store, "https://home.example")

        servers.use("https://mine.example/")
        assertEquals("https://mine.example/", store.baseUrl)
        assertEquals("https://mine.example/", Servers(store, "https://home.example").address.value)

        servers.use(servers.default)
        assertNull(store.baseUrl)
        assertEquals("https://home.example/", servers.address.value)
    }

    @Test
    fun `an unusable stored address falls back to the default`() {
        val servers = Servers(FakeTokenStore(baseUrl = "http://"), "https://home.example/")
        assertEquals("https://home.example/", servers.address.value)
    }

    @Test
    fun `the server can't change under a signed-in session`() {
        val servers = Servers(FakeTokenStore(token = "t"), "https://home.example/")
        assertThrows(IllegalStateException::class.java) { servers.use("https://mine.example/") }
    }

    /** Answers one request with a raw HTTP response and returns the status and the request seen. */
    private fun answering(response: String): Pair<ServerStatus, String> {
        ServerSocket(0).use { socket ->
            var seen = ""
            val server = thread {
                socket.accept().use { peer ->
                    val reader = peer.getInputStream().bufferedReader()
                    seen = generateSequence { reader.readLine()?.takeIf(String::isNotEmpty) }.joinToString("\n")
                    peer.getOutputStream().write(response.toByteArray())
                }
            }
            val status = runBlocking { ServerCheck { true }.check("http://localhost:${socket.localPort}/") }
            server.join()
            return status to seen
        }
    }

    private fun http(status: String, body: String, headers: String = "") =
        "HTTP/1.1 $status\r\n${headers}Content-Length: ${body.length}\r\nConnection: close\r\n\r\n$body"

    @Test
    fun `only a healthy Wangku counts as online`() {
        val (status, request) = answering(http("200 OK", "{\"ok\":true}"))
        assertEquals(ServerStatus.Online, status)
        assertEquals("GET /healthz HTTP/1.1", request.lines().first())
        assertEquals("no token leaves the app", false, "authorization" in request.lowercase())

        assertEquals(ServerStatus.NotWangku, answering(http("200 OK", "<html>ok</html>")).first)
        assertEquals(ServerStatus.NotWangku, answering(http("404 Not Found", "")).first)
        assertEquals(ServerStatus.NotWangku, answering(http("302 Found", "", "Location: https://elsewhere.example/\r\n")).first)
        assertEquals(ServerStatus.Down, answering(http("502 Bad Gateway", "")).first)
    }

    @Test
    fun `no answer is the server's fault only with a network`() = runBlocking {
        val closed = ServerSocket(0).use { it.localPort }
        assertEquals(ServerStatus.Down, ServerCheck { true }.check("http://localhost:$closed/"))
        assertEquals(ServerStatus.Offline, ServerCheck { false }.check("http://localhost:$closed/"))
    }
}
