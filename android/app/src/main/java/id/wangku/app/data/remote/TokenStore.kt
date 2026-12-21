package id.wangku.app.data.remote

import android.content.Context
import androidx.security.crypto.EncryptedSharedPreferences
import androidx.security.crypto.MasterKey

/** Token + app settings in EncryptedSharedPreferences (alias wangku_secure). */
class TokenStore(context: Context) : TokenStoreLike {

    private val prefs = EncryptedSharedPreferences.create(
        context,
        "wangku_secure",
        MasterKey.Builder(context).setKeyScheme(MasterKey.KeyScheme.AES256_GCM).build(),
        EncryptedSharedPreferences.PrefKeyEncryptionScheme.AES256_SIV,
        EncryptedSharedPreferences.PrefValueEncryptionScheme.AES256_GCM,
    )

    override var token: String?
        get() = prefs.getString(KEY_TOKEN, null)
        set(value) {
            prefs.edit().putString(KEY_TOKEN, value).apply()
        }

    override var username: String?
        get() = prefs.getString(KEY_USERNAME, null)
        set(value) {
            prefs.edit().putString(KEY_USERNAME, value).apply()
        }

    /** Server URL override; null = use the gradle-provided default. */
    override var baseUrl: String?
        get() = prefs.getString(KEY_BASE_URL, null)
        set(value) {
            prefs.edit().putString(KEY_BASE_URL, value).apply()
        }

    override var dataOwner: String?
        get() = prefs.getString(KEY_DATA_OWNER, null)
        set(value) {
            prefs.edit().putString(KEY_DATA_OWNER, value).apply()
        }

    override fun clearSession() {
        prefs.edit().remove(KEY_TOKEN).remove(KEY_USERNAME).apply()
    }

    private companion object {
        const val KEY_TOKEN = "token"
        const val KEY_USERNAME = "username"
        const val KEY_BASE_URL = "base_url"
        const val KEY_DATA_OWNER = "data_owner"
    }
}
