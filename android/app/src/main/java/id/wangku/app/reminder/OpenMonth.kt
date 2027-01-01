package id.wangku.app.reminder

import android.content.Intent

/** The intent extra a reminder uses to open the Recap on a month. */
const val OPEN_MONTH_EXTRA = "month"

private val MONTH_KEY = Regex("""^\d{4}-(0[1-9]|1[0-2])$""")

/** The `YYYY-MM` month an intent asks to open, or null when it asks for none. */
fun monthFrom(intent: Intent?): String? =
    intent?.getStringExtra(OPEN_MONTH_EXTRA)?.takeIf(MONTH_KEY::matches)
