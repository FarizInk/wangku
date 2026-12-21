package id.wangku.app.data.remote

/** Abstraction over TokenStore so tests can swap it without Android runtime. */
interface TokenStoreLike {
    var token: String?
    var username: String?
    var baseUrl: String?

    /** Whose data the local database holds ("username@server"); outlives the session. */
    var dataOwner: String?
    fun clearSession()
}
