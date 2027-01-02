package id.wangku.app.data.remote

import okhttp3.MultipartBody
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.RequestBody.Companion.asRequestBody
import okhttp3.ResponseBody
import retrofit2.Response
import retrofit2.Retrofit
import retrofit2.converter.moshi.MoshiConverterFactory
import retrofit2.http.Body
import retrofit2.http.GET
import retrofit2.http.Multipart
import retrofit2.http.POST
import retrofit2.http.Part
import retrofit2.http.Path
import retrofit2.http.Query
import com.squareup.moshi.Moshi

/** The backend REST contract, 1:1 from api.*.ts (see Global Constraints). */
interface ApiService {

    @POST("api/auth/login")
    suspend fun login(@Body body: LoginRequest): LoginResponse

    @POST("api/auth/change-password")
    suspend fun changePassword(@Body body: ChangePasswordRequest): Response<Unit>

    @GET("api/transactions")
    suspend fun listTransactions(@Query("month") month: String): TxListResponse

    @GET("api/categories")
    suspend fun categories(@Query("arah") arah: String): CategoryListResponse

    @POST("api/categories")
    suspend fun createCategory(@Body body: NewCategoryRequest): Response<CategoryJson>

    @GET("api/dompet")
    suspend fun dompets(): DompetResponse

    @GET("api/sync/pull")
    suspend fun pull(@Query("since") since: String, @Query("limit") limit: Int = 500): PullResponse

    @POST("api/sync/push")
    suspend fun push(@Body body: PushRequest): PushResponse

    @Multipart
    @POST("api/scan")
    suspend fun scan(@Part photo: MultipartBody.Part): ScanResponse

    @GET("photo/{id}")
    suspend fun photo(@Path("id") id: String): ResponseBody
}

/** The multipart field /api/scan reads. */
fun photoPart(file: java.io.File): MultipartBody.Part =
    MultipartBody.Part.createFormData("photo", file.name, file.asRequestBody("image/jpeg".toMediaType()))

object ApiClient {

    /** Moshi shared instance — PushOp union via its factory. */
    val moshi: Moshi = Moshi.Builder().add(PushOpAdapter.FACTORY).build()

    /** TX adapter that ALWAYS writes nulls (server zod needs every field). */
    val txAdapter: com.squareup.moshi.JsonAdapter<TxJson> =
        Moshi.Builder().build().adapter(TxJson::class.java).serializeNulls()

    fun okHttp(
        tokenProvider: () -> String?,
        version: String,
        onUpdateRequired: (minAndroid: String) -> Unit,
    ): OkHttpClient =
        OkHttpClient.Builder()
            .addInterceptor(id.wangku.app.compat.VersionInterceptor(version, onUpdateRequired))
            .addInterceptor(AuthInterceptor(tokenProvider))
            // /api/scan answers after up to two 25s AI reads (backend/scan)
            .readTimeout(60, java.util.concurrent.TimeUnit.SECONDS)
            .build()

    fun create(baseUrl: String, client: OkHttpClient): ApiService =
        Retrofit.Builder()
            .baseUrl(if (baseUrl.endsWith("/")) baseUrl else "$baseUrl/")
            .client(client)
            .addConverterFactory(MoshiConverterFactory.create(moshi).withNullSerialization())
            .build()
            .create(ApiService::class.java)
}
