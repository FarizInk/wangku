package id.wangku.app.ui.login

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import id.wangku.app.data.SessionManager
import id.wangku.app.data.UnsentEntriesException
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.launch

data class LoginUiState(
    val username: String = "",
    val password: String = "",
    val errorMessage: String? = null,
    val busy: Boolean = false,
    /** Unsent entries of the account that was here before; signing in would erase them. */
    val unsentElsewhere: Int? = null,
)

class LoginViewModel(
    private val session: SessionManager,
    private val launchedIn: kotlinx.coroutines.CoroutineScope? = null,
) : ViewModel() {

    private val scope: kotlinx.coroutines.CoroutineScope
        get() = launchedIn ?: viewModelScope

    private val _state = MutableStateFlow(LoginUiState())
    val state: StateFlow<LoginUiState> = _state

    fun onUsername(value: String) {
        _state.value = _state.value.copy(username = value, errorMessage = null)
    }

    fun onPassword(value: String) {
        _state.value = _state.value.copy(password = value, errorMessage = null)
    }

    fun onSubmit() = submit(discardUnsent = false)

    fun onDiscardUnsent() = submit(discardUnsent = true)

    fun onKeepUnsent() {
        _state.value = _state.value.copy(unsentElsewhere = null)
    }

    private fun submit(discardUnsent: Boolean) {
        val current = _state.value
        if (current.busy) return
        if (current.username.isBlank() || current.password.isBlank()) {
            _state.value = current.copy(errorMessage = "Username and password are required")
            return
        }
        _state.value = current.copy(busy = true, errorMessage = null, unsentElsewhere = null)
        scope.launch {
            val result = session.login(current.username.trim(), current.password, discardUnsent)
            result.fold(
                onSuccess = {
                    _state.value = LoginUiState() // signed in — SessionManager switches screens
                },
                onFailure = { e ->
                    _state.value = if (e is UnsentEntriesException) {
                        current.copy(busy = false, errorMessage = null, unsentElsewhere = e.count)
                    } else {
                        current.copy(busy = false, errorMessage = e.message, unsentElsewhere = null)
                    }
                },
            )
        }
    }
}
