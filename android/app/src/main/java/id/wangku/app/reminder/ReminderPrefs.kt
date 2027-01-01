package id.wangku.app.reminder

import android.content.Context
import androidx.datastore.preferences.core.booleanPreferencesKey
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.preferencesDataStore
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.map

private val Context.reminderStore by preferencesDataStore(name = "wangku_reminder")

/** The monthly reminder switch (on by default) and whether the app asked for the permission. */
class ReminderPrefs(private val context: Context) {

    val enabled: Flow<Boolean> = context.reminderStore.data.map { it[ENABLED] ?: true }

    val asked: Flow<Boolean> = context.reminderStore.data.map { it[ASKED] ?: false }

    suspend fun setEnabled(on: Boolean) {
        context.reminderStore.edit { it[ENABLED] = on }
    }

    suspend fun markAsked() {
        context.reminderStore.edit { it[ASKED] = true }
    }

    private companion object {
        val ENABLED = booleanPreferencesKey("monthly_enabled")
        val ASKED = booleanPreferencesKey("permission_asked")
    }
}
