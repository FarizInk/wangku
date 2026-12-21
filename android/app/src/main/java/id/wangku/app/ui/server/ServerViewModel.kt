package id.wangku.app.ui.server

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import id.wangku.app.data.remote.ServerStatus
import id.wangku.app.data.remote.Servers
import id.wangku.app.data.remote.normalizeServerAddress
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Job
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch

data class ServerUiState(
    val address: String,
    val custom: Boolean,
    val status: ServerStatus = ServerStatus.Checking,
    /** The change form, shown on the sign-in screen. */
    val formOpen: Boolean = false,
    val input: String = "",
    val error: String? = null,
    val saving: Boolean = false,
)

/** The server's address and health, for the sign-in screen and Settings. */
class ServerViewModel(
    private val servers: Servers,
    private val check: suspend (String) -> ServerStatus,
    private val launchedIn: CoroutineScope? = null,
) : ViewModel() {

    private val scope: CoroutineScope
        get() = launchedIn ?: viewModelScope

    private val _state = MutableStateFlow(ServerUiState(servers.address.value, isCustom(servers.address.value)))
    val state: StateFlow<ServerUiState> = _state

    private var checking: Job? = null

    private fun isCustom(address: String) = address != servers.default

    fun recheck() {
        checking?.cancel()
        _state.update { it.copy(status = ServerStatus.Checking) }
        checking = scope.launch {
            val status = check(servers.address.value)
            _state.update { it.copy(status = status) }
        }
    }

    fun openForm() = _state.update {
        it.copy(formOpen = true, input = if (it.custom) it.address else "", error = null, saving = false)
    }

    fun closeForm() = _state.update { it.copy(formOpen = false) }

    fun onInput(value: String) = _state.update { it.copy(input = value, error = null) }

    /** The built-in server needs no check: it is always a way back. */
    fun useDefault() = switchTo(servers.default)

    /** Keeps the typed address only when a Wangku server answers there. */
    fun save() {
        if (_state.value.saving) return
        val address = normalizeServerAddress(_state.value.input)
        if (address == null) {
            _state.update { it.copy(error = "Enter an https:// address, like https://wangku.example.com") }
            return
        }
        _state.update { it.copy(saving = true, error = null) }
        scope.launch {
            val error = when (check(address)) {
                ServerStatus.Online -> null
                ServerStatus.Offline -> "You're offline. Connect to check this address."
                ServerStatus.NotWangku -> "There is no Wangku server at this address."
                else -> "This server doesn't answer. Check the address, or try again later."
            }
            when {
                !_state.value.formOpen -> _state.update { it.copy(saving = false) }
                error != null -> _state.update { it.copy(saving = false, error = error) }
                else -> switchTo(address)
            }
        }
    }

    private fun switchTo(address: String) {
        servers.use(address)
        _state.update {
            it.copy(address = address, custom = isCustom(address), formOpen = false, saving = false, error = null)
        }
        recheck()
    }
}
