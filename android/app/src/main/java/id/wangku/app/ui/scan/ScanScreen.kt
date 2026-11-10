package id.wangku.app.ui.scan

import androidx.camera.core.CameraSelector
import androidx.camera.core.ImageCapture
import androidx.camera.core.ImageCaptureException
import androidx.camera.core.Preview
import androidx.camera.lifecycle.ProcessCameraProvider
import androidx.camera.view.PreviewView
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableLongStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalContext
import androidx.compose.ui.platform.LocalLifecycleOwner
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.dp
import androidx.compose.ui.viewinterop.AndroidView
import id.wangku.app.core.Iso8601
import id.wangku.app.ui.theme.LocalGalaxy
import kotlinx.coroutines.delay
import java.io.File

/**
 * Scan flow (spec §8): camera → compress → /api/scan → editor prefilled.
 * Failure is never a dead end: a blank editor opens with the photo attached.
 */
@Composable
fun ScanScreen(
    state: ScanUiState,
    onCapture: (File) -> Unit,
    onFallback: (String) -> Unit,
    modifier: Modifier = Modifier,
) {
    val galaxy = LocalGalaxy.current

    when (val s = state) {
        is ScanUiState.Capturing -> CameraPane(onCapture = onCapture)
        is ScanUiState.Reading -> Box(
            modifier = modifier.fillMaxSize(),
            contentAlignment = Alignment.Center,
        ) {
            Column(horizontalAlignment = Alignment.CenterHorizontally) {
                CircularProgressIndicator(color = galaxy.brand, modifier = Modifier.size(48.dp))
                Text(
                    "Reading the receipt…",
                    style = MaterialTheme.typography.bodyMedium,
                    color = galaxy.soft,
                    modifier = Modifier.padding(top = 12.dp),
                )
                Elapsed()
                Text(
                    "Slow? You can review by hand — nothing saves until you check it.",
                    style = MaterialTheme.typography.bodySmall,
                    color = galaxy.faint,
                    modifier = Modifier.padding(top = 8.dp, start = 32.dp, end = 32.dp),
                    textAlign = TextAlign.Center,
                )
            }
        }
        is ScanUiState.Failed -> {
            LaunchedEffect(s.localPhotoPath) { s.localPhotoPath?.let(onFallback) }
            Box(modifier = modifier.fillMaxSize())
        }
        is ScanUiState.Done -> {
            // MainActivity navigates to the editor on this state; nothing to draw.
            LaunchedEffect(s.result) { }
            Box(modifier = modifier.fillMaxSize())
        }
    }
}

/** Honest loading: a ticking elapsed seconds counter (spec §8). */
@Composable
private fun Elapsed() {
    var seconds by remember { mutableLongStateOf(0L) }
    LaunchedEffect(Unit) {
        while (true) {
            delay(1000)
            seconds++
        }
    }
    Text(
        "${seconds}s",
        style = MaterialTheme.typography.bodySmall,
        color = LocalGalaxy.current.faint,
        modifier = Modifier.padding(top = 4.dp),
    )
}

@Composable
private fun CameraPane(onCapture: (File) -> Unit) {
    val galaxy = LocalGalaxy.current
    val context = LocalContext.current
    val lifecycleOwner = LocalLifecycleOwner.current
    val imageCapture = remember { ImageCapture.Builder().build() }
    Box(modifier = Modifier.fillMaxSize()) {
        AndroidView(
            factory = { ctx ->
                val previewView = PreviewView(ctx)
                val providerFuture = ProcessCameraProvider.getInstance(ctx)
                providerFuture.addListener({
                    val provider = providerFuture.get()
                    val preview = Preview.Builder().build().also {
                        it.setSurfaceProvider(previewView.surfaceProvider)
                    }
                    try {
                        provider.unbindAll()
                        provider.bindToLifecycle(
                            lifecycleOwner,
                            CameraSelector.DEFAULT_BACK_CAMERA,
                            preview,
                            imageCapture,
                        )
                    } catch (_: Exception) {
                    }
                }, androidx.core.content.ContextCompat.getMainExecutor(ctx))
                previewView
            },
            modifier = Modifier.fillMaxWidth().fillMaxHeight(0.8f),
        )
        Box(
            modifier = Modifier
                .align(Alignment.BottomCenter)
                .padding(24.dp)
                .size(72.dp)
                .background(galaxy.brand, RoundedCornerShape(20.dp))
                .clickable {
                    val file = File(context.cacheDir, "scan-${Iso8601.now()}.jpg")
                    imageCapture.takePicture(
                        ImageCapture.OutputFileOptions.Builder(file).build(),
                        androidx.core.content.ContextCompat.getMainExecutor(context),
                        object : ImageCapture.OnImageSavedCallback {
                            override fun onImageSaved(results: ImageCapture.OutputFileResults) {
                                onCapture(file)
                            }

                            override fun onError(exception: ImageCaptureException) {
                                // camera hiccup — stay here; the user can tap again
                            }
                        },
                    )
                },
            contentAlignment = Alignment.Center,
        ) {
            Text("⬤", color = Color.White, style = MaterialTheme.typography.headlineSmall)
        }
    }
}
