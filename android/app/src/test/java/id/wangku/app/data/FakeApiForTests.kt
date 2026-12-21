package id.wangku.app.data

import id.wangku.app.data.remote.ApiService
import id.wangku.app.data.remote.CategoryJson
import id.wangku.app.data.remote.CategoryListResponse
import id.wangku.app.data.remote.ChangePasswordRequest
import id.wangku.app.data.remote.DompetResponse
import id.wangku.app.data.remote.LoginRequest
import id.wangku.app.data.remote.LoginResponse
import id.wangku.app.data.remote.NewCategoryRequest
import id.wangku.app.data.remote.PullResponse
import id.wangku.app.data.remote.PushRequest
import id.wangku.app.data.remote.PushResponse
import id.wangku.app.data.remote.ScanResponse
import id.wangku.app.data.remote.TxListResponse
import okhttp3.MultipartBody
import okhttp3.ResponseBody
import retrofit2.Response

/** Test fake over ApiService with call counters — no network, no mocking lib. */
open class FakeApiForTests : ApiService {

    var loginCalls = 0
    var pullCalls = 0
    var pushCalls = 0
    var scanCalls = 0
    var pullResponseOverride: PullResponse? = null
    var scanResponseOverride: ScanResponse? = null

    override suspend fun login(body: LoginRequest): LoginResponse {
        loginCalls++
        return if (body.password == "demo-admin-25") {
            LoginResponse(token = "token-abc", user = id.wangku.app.data.remote.UserJson("u1", body.username, "admin"))
        } else {
            throw retrofit2.HttpException(
                Response.error<LoginResponse>(401, ResponseBody.create(null, "unauthorized")),
            )
        }
    }

    override suspend fun changePassword(body: ChangePasswordRequest): Response<Unit> =
        Response.success(Unit)

    override suspend fun listTransactions(month: String): TxListResponse =
        TxListResponse(transactions = emptyList(), summary = id.wangku.app.data.remote.SummaryJson(0, 0))

    override suspend fun categories(arah: String): CategoryListResponse =
        CategoryListResponse(emptyList())

    override suspend fun createCategory(body: NewCategoryRequest): Response<CategoryJson> =
        Response.success(CategoryJson("new-1", body.arah, body.nama, true))

    override suspend fun dompets(): DompetResponse = DompetResponse(emptyList())

    override suspend fun pull(since: String, limit: Int): PullResponse {
        pullCalls++
        return pullResponseOverride ?: PullResponse(transactions = emptyList(), serverTime = "2026-11-10T00:00:00.000Z")
    }

    override suspend fun push(body: PushRequest): PushResponse {
        pushCalls++
        return PushResponse(results = body.ops.map { id.wangku.app.data.remote.PushResultJson(opId(it), "applied") })
    }

    override suspend fun scan(photo: MultipartBody.Part): ScanResponse {
        scanCalls++
        return scanResponseOverride
            ?: throw retrofit2.HttpException(
                Response.error<ScanResponse>(502, ResponseBody.create(null, "bad gateway")),
            )
    }

    override suspend fun photo(id: String): ResponseBody =
        ResponseBody.create(null, ByteArray(0))

    private fun opId(op: id.wangku.app.data.remote.PushOp): String = when (op) {
        is id.wangku.app.data.remote.PushOp.Upsert -> op.transaction.id
        is id.wangku.app.data.remote.PushOp.Delete -> op.id
    }
}

/** Token store shim standing in for EncryptedSharedPreferences (android dep). */
class FakeTokenStore(
    token: String? = null,
    username: String? = null,
    baseUrl: String? = null,
) : id.wangku.app.data.remote.TokenStoreLike {
    override var token: String? = token
    override var username: String? = username
    override var baseUrl: String? = baseUrl
    override var dataOwner: String? = null
    var cleared = false
        private set

    override fun clearSession() {
        token = null
        username = null
        cleared = true
    }
}

/** Local data as a counter: [unsent] entries, erased or not. */
class FakeLocalStore(var unsent: Int = 0) : id.wangku.app.data.local.LocalStore {
    var erased = 0
        private set

    override suspend fun unsent() = unsent

    override suspend fun erase() {
        erased++
        unsent = 0
    }
}
