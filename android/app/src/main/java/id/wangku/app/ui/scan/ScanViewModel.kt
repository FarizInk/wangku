package id.wangku.app.ui.scan

import android.content.Context
import androidx.lifecycle.ViewModel
import androidx.lifecycle.viewModelScope
import id.wangku.app.data.photo.PhotoPipeline
import id.wangku.app.data.remote.ApiService
import id.wangku.app.data.remote.ScanResponse
import id.wangku.app.ScanResultBundle
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.launch
import okhttp3.MediaType.Companion.toMediaTypeOrNull

sealed interface ScanUiState {
    data object Capturing : ScanUiState
    data object Reading : ScanUiState
    data class Done(val result: ScanResultBundle) : ScanUiState
    data class Failed(val warnings: List<String>, val localPhotoPath: String?) : ScanUiState
}

class ScanViewModel(
    private val api: ApiService,
    private val pipeline: PhotoPipeline,
) : ViewModel() {

    private val _state = MutableStateFlow<ScanUiState>(ScanUiState.Capturing)
    val state: StateFlow<ScanUiState> = _state

    /** camera file → compress → upload → editor bundle (or the fallback). */
    fun onCaptured(file: java.io.File) {
        _state.value = ScanUiState.Reading
        viewModelScope.launch {
            var compressed: java.io.File? = null
            try {
                compressed = pipeline.storeJpeg(android.net.Uri.fromFile(file))
                val body = okhttp3.MultipartBody.Part.createFormData(
                    "photo",
                    compressed.name,
                    okhttp3.RequestBody.create("image/jpeg".toMediaTypeOrNull(), compressed),
                )
                val result = try {
                    api.scan(body)
                } catch (e: retrofit2.HttpException) {
                    fail(listOf("Server error (${e.code()})"), compressed)
                    return@launch
                } catch (e: java.io.IOException) {
                    fail(listOf("Cannot reach the server"), compressed)
                    return@launch
                }
                _state.value = ScanUiState.Done(
                    ScanResultBundle(result, result.warnings, compressed.absolutePath),
                )
            } catch (_: Exception) {
                fail(emptyList(), compressed)
            }
        }
    }

    private fun fail(warnings: List<String>, photo: java.io.File?): ScanUiState.Failed {
        val state = ScanUiState.Failed(warnings, photo?.absolutePath)
        _state.value = state
        return state
    }
}
