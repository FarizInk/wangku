package id.wangku.app

import id.wangku.app.data.remote.ScanResponse

/** Scan result handed to the editor (draft + warnings + local photo path). */
data class ScanResultBundle(
    val response: ScanResponse,
    val warnings: List<String>,
    val localPhotoPath: String?,
)
