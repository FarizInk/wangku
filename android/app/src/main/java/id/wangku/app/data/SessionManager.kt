package id.wangku.app.data

import android.content.Context
import id.wangku.app.data.remote.ApiClient
import id.wangku.app.data.remote.ApiService
import id.wangku.app.data.remote.LoginRequest
import id.wangku.app.data.remote.TokenStoreLike
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import java.io.IOException

sealed interface SessionState {
    data object Loading : SessionState
    data object SignedOut : SessionState
    data class SignedIn(val username: String) : SessionState
}

/** Holds the signed-in state; the app's root routes on it. */
class SessionManager(
    private val tokenStore: TokenStoreLike,
    private val apiProvider: () -> ApiService,
    /** Runs after the token is stored, before the UI sees SignedIn. */
    private val onSignedIn: () -> Unit = {},
) {

    private val _state = MutableStateFlow<SessionState>(
        if (tokenStore.token != null) SessionState.SignedIn(tokenStore.username ?: "user")
        else SessionState.SignedOut,
    )
    val state: StateFlow<SessionState> = _state

    suspend fun login(username: String, password: String): Result<Unit> {
        return try {
            val response = apiProvider().login(LoginRequest(username, password))
            tokenStore.token = response.token
            tokenStore.username = response.user.username
            onSignedIn()
            _state.value = SessionState.SignedIn(response.user.username)
            Result.success(Unit)
        } catch (e: retrofit2.HttpException) {
            val message = when (e.code()) {
                401, 400 -> "Incorrect username or password"
                else -> "Server error (${e.code()})"
            }
            Result.failure(Exception(message))
        } catch (e: IOException) {
            Result.failure(Exception("Cannot reach the server"))
        }
    }

    fun logout() {
        tokenStore.clearSession()
        _state.value = SessionState.SignedOut
    }
}
