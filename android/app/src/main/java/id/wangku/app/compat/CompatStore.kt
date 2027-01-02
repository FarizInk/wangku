package id.wangku.app.compat

import android.content.Context

/** Remembers each server's last /api/version answer, for opens without network. */
interface CompatStoreLike {
    fun load(address: String): ServerAnswer
    fun save(address: String, answer: ServerAnswer)

    /** The version whose update banner was closed. */
    var dismissed: String?
}

class CompatStore(context: Context) : CompatStoreLike {

    private val prefs = context.getSharedPreferences("wangku_compat", Context.MODE_PRIVATE)

    override fun load(address: String): ServerAnswer {
        val saved = prefs.getString(KEY + address, null) ?: return ServerAnswer.Unknown
        if (saved == MISSING) return ServerAnswer.Missing
        val parts = saved.split('\n')
        return if (parts.size == 3) ServerAnswer.Known(parts[0], parts[1], parts[2]) else ServerAnswer.Unknown
    }

    override fun save(address: String, answer: ServerAnswer) {
        val value = when (answer) {
            ServerAnswer.Unknown -> null
            ServerAnswer.Missing -> MISSING
            is ServerAnswer.Known -> listOf(answer.version, answer.minAndroid, answer.apkUrl).joinToString("\n")
        }
        prefs.edit().putString(KEY + address, value).apply()
    }

    override var dismissed: String?
        get() = prefs.getString("dismissed", null)
        set(value) = prefs.edit().putString("dismissed", value).apply()

    private companion object {
        const val KEY = "answer:"
        const val MISSING = "missing"
    }
}
