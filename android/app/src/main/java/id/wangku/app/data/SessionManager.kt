package id.wangku.app.data

import id.wangku.app.data.local.LocalStore
import id.wangku.app.data.remote.ApiService
import id.wangku.app.data.remote.LoginRequest
import id.wangku.app.data.remote.TokenStoreLike
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import java.io.IOException

sealed interface SessionState {
    data object SignedOut : SessionState
    data class SignedIn(val username: String) : SessionState
}

sealed interface SignOutResult {
    data object Done : SignOutResult

    /** Still signed in: [count] entries never reached the server. */
    data class Unsent(val count: Int) : SignOutResult
}

/** Signing in would erase [count] unsent entries of the account that was here before. */
class UnsentEntriesException(val count: Int) : Exception("unsent entries of another account")

/**
 * Holds the signed-in state; the app's root routes on it. It also keeps one
 * account's data from reaching another: signing out erases the local data, and
 * data left behind by an expired session is erased when anyone else signs in.
 */
class SessionManager(
    private val tokenStore: TokenStoreLike,
    private val apiProvider: () -> ApiService,
    private val server: () -> String,
    private val local: LocalStore,
    /** Sends what is still queued; failing is fine, it leaves the entries unsent. */
    private val sync: suspend () -> Unit = {},
    /** Runs a block while no sync runs. */
    private val exclusively: suspend (suspend () -> Unit) -> Unit = { it() },
    /** Queues a sync again after a sign-out that didn't happen: stopping the running one unqueued it. */
    private val resumeSync: () -> Unit = {},
    /** Runs after the token is stored, before the UI sees SignedIn. */
    private val onSignedIn: () -> Unit = {},
) {

    private val _state = MutableStateFlow<SessionState>(
        if (tokenStore.token != null) SessionState.SignedIn(tokenStore.username ?: "user")
        else SessionState.SignedOut,
    )
    val state: StateFlow<SessionState> = _state

    init {
        // signed in by a version that didn't record the owner yet
        val username = tokenStore.username
        if (tokenStore.token != null && tokenStore.dataOwner == null && username != null) {
            tokenStore.dataOwner = owner(username)
        }
    }

    private fun owner(username: String) = "$username@${server()}"

    /** With [discardUnsent] false, fails with [UnsentEntriesException] rather than lose entries. */
    suspend fun login(username: String, password: String, discardUnsent: Boolean = false): Result<Unit> {
        if (!discardUnsent && tokenStore.dataOwner != owner(username)) {
            val unsent = local.unsent()
            if (unsent > 0) return Result.failure(UnsentEntriesException(unsent))
        }
        return try {
            val response = apiProvider().login(LoginRequest(username, password))
            val owner = owner(response.user.username)
            exclusively {
                if (tokenStore.dataOwner != owner) local.erase()
                tokenStore.dataOwner = owner
                tokenStore.username = response.user.username
                tokenStore.token = response.token
            }
            onSignedIn()
            _state.value = SessionState.SignedIn(response.user.username)
            Result.success(Unit)
        } catch (e: retrofit2.HttpException) {
            val message = when (e.code()) {
                401, 400 -> "Incorrect username or password"
                429 -> "Too many attempts. Try again in a minute."
                else -> "Server error (${e.code()})"
            }
            Result.failure(Exception(message))
        } catch (e: IOException) {
            Result.failure(Exception("Cannot reach the server"))
        }
    }

    /** Sends what is unsent, then erases this account's data and signs out. */
    suspend fun signOut(discardUnsent: Boolean = false): SignOutResult {
        if (!discardUnsent) sync()
        var result: SignOutResult = SignOutResult.Done
        exclusively {
            val unsent = if (discardUnsent) 0 else local.unsent()
            if (unsent > 0) {
                result = SignOutResult.Unsent(unsent)
            } else {
                tokenStore.clearSession()
                local.erase()
                tokenStore.dataOwner = null
            }
        }
        if (result == SignOutResult.Done) _state.value = SessionState.SignedOut else resumeSync()
        return result
    }

    /** The server no longer takes the token. Unsent work stays for the same account to come back to. */
    fun expire() {
        tokenStore.clearSession()
        _state.value = SessionState.SignedOut
    }
}
