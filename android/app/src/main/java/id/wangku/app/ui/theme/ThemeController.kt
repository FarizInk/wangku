package id.wangku.app.ui.theme

import android.content.Context
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.stringPreferencesKey
import androidx.datastore.preferences.preferencesDataStore
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.map

private val Context.themeStore by preferencesDataStore(name = "wangku_theme")

/** User theme preference: system / light / dark (design/05 — mirrors web). */
enum class ThemeMode { SYSTEM, LIGHT, DARK }

class ThemeController(private val context: Context) {

    val mode: Flow<ThemeMode> = context.themeStore.data.map { prefs ->
        when (prefs[stringPreferencesKey(KEY)]) {
            "light" -> ThemeMode.LIGHT
            "dark" -> ThemeMode.DARK
            else -> ThemeMode.SYSTEM
        }
    }

    suspend fun setMode(mode: ThemeMode) {
        context.themeStore.edit { it[stringPreferencesKey(KEY)] = mode.name.lowercase() }
    }

    private companion object {
        const val KEY = "theme_mode"
    }
}
