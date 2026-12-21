package id.wangku.app.ui.login

import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.filled.Wallet
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Surface
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.text.input.PasswordVisualTransformation
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.lifecycle.compose.LifecycleStartEffect
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import id.wangku.app.ui.components.GalaxyButton
import id.wangku.app.ui.components.GalaxyButtonVariant
import id.wangku.app.ui.components.GalaxyConfirm
import id.wangku.app.ui.components.GalaxyTextField
import id.wangku.app.ui.components.entries
import id.wangku.app.ui.server.ServerForm
import id.wangku.app.ui.server.ServerStatusLine
import id.wangku.app.ui.server.ServerViewModel
import id.wangku.app.ui.server.shortAddress
import id.wangku.app.ui.theme.LocalGalaxy

/** Login (design/03+04): logo mark, two fields, primary button, error banner. */
@Composable
fun LoginScreen(
    viewModel: LoginViewModel,
    serverViewModel: ServerViewModel,
    modifier: Modifier = Modifier,
) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    val server by serverViewModel.state.collectAsStateWithLifecycle()
    val galaxy = LocalGalaxy.current
    LifecycleStartEffect(serverViewModel) {
        serverViewModel.recheck()
        onStopOrDispose {}
    }

    if (server.formOpen) ServerForm(serverViewModel, server)
    state.unsentElsewhere?.let { count ->
        GalaxyConfirm(
            title = "${entries(count)} not sent yet",
            message = "This phone holds changes from another account that its server doesn't have. " +
                "Signing in here loses them for good.",
            confirmLabel = "Sign in and lose them",
            onConfirm = viewModel::onDiscardUnsent,
            onCancel = viewModel::onKeepUnsent,
        )
    }

    Surface(modifier = modifier.fillMaxSize(), color = galaxy.void) {
        Column(
            modifier = Modifier
                .fillMaxSize()
                .verticalScroll(rememberScrollState())
                .padding(horizontal = 24.dp),
            verticalArrangement = Arrangement.Center,
        ) {
            Column(modifier = Modifier.fillMaxWidth(), horizontalAlignment = Alignment.CenterHorizontally) {
                Surface(
                    shape = RoundedCornerShape(20.dp),
                    color = galaxy.brand,
                    modifier = Modifier.size(56.dp),
                ) {
                    Icon(
                        Icons.Filled.Wallet,
                        contentDescription = null,
                        tint = Color.White,
                        modifier = Modifier.padding(14.dp),
                    )
                }
                Spacer(Modifier.height(16.dp))
                Text("Sign in to Wangku", style = MaterialTheme.typography.headlineSmall, color = galaxy.ink)
                Spacer(Modifier.height(4.dp))
                Text("Track your money, fast.", style = MaterialTheme.typography.bodyMedium, color = galaxy.soft)
                Spacer(Modifier.height(24.dp))
            }

            if (state.errorMessage != null) {
                Text(
                    text = state.errorMessage!!,
                    style = MaterialTheme.typography.bodyMedium,
                    color = galaxy.expense,
                    textAlign = TextAlign.Center,
                    modifier = Modifier
                        .fillMaxWidth()
                        .padding(bottom = 12.dp),
                )
            }

            GalaxyTextField(
                value = state.username,
                onValueChange = viewModel::onUsername,
                label = "Username",
                hint = "Username",
                modifier = Modifier.fillMaxWidth(),
            )
            Spacer(Modifier.height(12.dp))
            GalaxyTextField(
                value = state.password,
                onValueChange = viewModel::onPassword,
                label = "Password",
                hint = "Password",
                keyboardType = KeyboardType.Password,
                visualTransformation = PasswordVisualTransformation(),
                modifier = Modifier.fillMaxWidth(),
            )
            Spacer(Modifier.height(20.dp))
            GalaxyButton(
                text = if (state.busy) "Signing in…" else "Sign in",
                onClick = viewModel::onSubmit,
                enabled = !state.busy,
                modifier = Modifier.fillMaxWidth(),
            )
            Spacer(Modifier.height(16.dp))
            Text(
                text = shortAddress(server.address),
                style = MaterialTheme.typography.bodyMedium,
                color = galaxy.soft,
                textAlign = TextAlign.Center,
                modifier = Modifier.fillMaxWidth(),
            )
            Row(
                modifier = Modifier.fillMaxWidth(),
                horizontalArrangement = Arrangement.spacedBy(8.dp, Alignment.CenterHorizontally),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                ServerStatusLine(server.status, serverViewModel::recheck)
                GalaxyButton(
                    text = "Change server",
                    onClick = serverViewModel::openForm,
                    enabled = !state.busy,
                    variant = GalaxyButtonVariant.Ghost,
                )
            }
        }
    }
}
