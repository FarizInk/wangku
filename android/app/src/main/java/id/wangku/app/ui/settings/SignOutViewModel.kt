package id.wangku.app.ui.settings

import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import id.wangku.app.data.SessionManager
import id.wangku.app.data.SessionState
import id.wangku.app.data.SignOutResult
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.launch

sealed interface SignOutStep {
    data object Idle : SignOutStep
    data object ConfirmServerChange : SignOutStep
    data object Working : SignOutStep
    data class ConfirmLoss(val unsent: Int) : SignOutStep
}

/** Log out and Change server: both end the session, and neither loses entries unasked. */
class SignOutViewModel(
    private val session: SessionManager,
    /** Opens the server form, which waits on the sign-in screen. */
    private val openServerForm: () -> Unit,
    private val launchedIn: CoroutineScope? = null,
) : ViewModel() {

    private val _step = MutableStateFlow<SignOutStep>(SignOutStep.Idle)
    val step: StateFlow<SignOutStep> = _step

    private var changingServer = false

    fun logOut() {
        changingServer = false
        signOut(discardUnsent = false)
    }

    fun changeServer() {
        changingServer = true
        _step.value = SignOutStep.ConfirmServerChange
    }

    fun confirm() = signOut(discardUnsent = _step.value is SignOutStep.ConfirmLoss)

    fun cancel() {
        _step.value = SignOutStep.Idle
    }

    private fun signOut(discardUnsent: Boolean) {
        if (_step.value == SignOutStep.Working) return
        _step.value = SignOutStep.Working
        (launchedIn ?: viewModelScope).launch {
            val result = session.signOut(discardUnsent)
            // the session may have expired meanwhile: signed out, with the data kept
            val stillIn = session.state.value is SessionState.SignedIn
            _step.value = if (result is SignOutResult.Unsent && stillIn) {
                SignOutStep.ConfirmLoss(result.count)
            } else {
                if (changingServer) openServerForm()
                SignOutStep.Idle
            }
        }
    }
}
