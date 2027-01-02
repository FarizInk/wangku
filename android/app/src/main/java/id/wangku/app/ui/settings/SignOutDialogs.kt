package id.wangku.app.ui.settings

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.dp
import id.wangku.app.ui.compat.UnsentList
import id.wangku.app.ui.compat.UnsentRow
import id.wangku.app.ui.components.GalaxyButton
import id.wangku.app.ui.components.GalaxyButtonVariant
import id.wangku.app.ui.components.GalaxyConfirm
import id.wangku.app.ui.components.entries
import id.wangku.app.ui.server.shortAddress
import id.wangku.app.ui.theme.LocalGalaxy

/** The sign-out questions, for Settings and the lock screen alike. */
@Composable
fun SignOutDialogs(
    step: SignOutStep,
    address: String,
    unsent: List<UnsentRow>,
    onConfirm: () -> Unit,
    onCancel: () -> Unit,
) {
    when (step) {
        SignOutStep.ConfirmServerChange -> GalaxyConfirm(
            title = "Change server?",
            message = "You'll be signed out, and this phone's copy of your entries is removed. " +
                "They stay on ${shortAddress(address)}.",
            confirmLabel = "Sign out and change",
            onConfirm = onConfirm,
            onCancel = onCancel,
        )
        is SignOutStep.ConfirmLoss -> LossConfirm(step.unsent, unsent, onConfirm, onCancel)
        else -> {}
    }
}

/** What signing out now would lose, entry by entry (design/05 "Losing unsent entries"). */
@Composable
private fun LossConfirm(count: Int, rows: List<UnsentRow>, onConfirm: () -> Unit, onCancel: () -> Unit) {
    val galaxy = LocalGalaxy.current
    AlertDialog(
        onDismissRequest = onCancel,
        containerColor = galaxy.surface,
        shape = RoundedCornerShape(20.dp),
        title = { Text("${entries(count)} not sent yet", style = MaterialTheme.typography.headlineSmall, color = galaxy.ink) },
        text = {
            Column(verticalArrangement = Arrangement.spacedBy(16.dp)) {
                Text(
                    "The server doesn't have your latest changes. Signing out now loses them for good.",
                    style = MaterialTheme.typography.bodyMedium,
                    color = galaxy.soft,
                )
                if (rows.isNotEmpty()) UnsentList(rows, max = 5)
            }
        },
        confirmButton = {
            Column(verticalArrangement = Arrangement.spacedBy(12.dp), modifier = Modifier.padding(top = 4.dp)) {
                GalaxyButton("Cancel", onCancel, Modifier.fillMaxWidth(), GalaxyButtonVariant.Secondary)
                GalaxyButton("Sign out and lose them", onConfirm, Modifier.fillMaxWidth(), GalaxyButtonVariant.DestructiveGhost)
            }
        },
    )
}
