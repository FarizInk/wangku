package id.wangku.app.core

import java.time.Instant
import java.time.OffsetDateTime
import java.time.format.DateTimeFormatter
import java.time.format.DateTimeFormatterBuilder
import java.time.temporal.ChronoField
import java.util.Locale

/**
 * UTC-tight ISO-8601 timestamps — the server regex requires
 * `…Z` (design note: every updated_at in the app flows through this object).
 */
object Iso8601 {

    private val OUT: DateTimeFormatter = DateTimeFormatterBuilder()
        .appendPattern("uuuu-MM-dd'T'HH:mm:ss")
        .appendFraction(ChronoField.MILLI_OF_SECOND, 3, 3, true)
        .appendLiteral('Z')
        .toFormatter(Locale.ROOT)
        .withZone(java.time.ZoneOffset.UTC)

    private val IN: DateTimeFormatter = DateTimeFormatterBuilder()
        .append(DateTimeFormatter.ISO_OFFSET_DATE_TIME)
        .toFormatter(Locale.ROOT)
        .withZone(java.time.ZoneOffset.UTC)

    fun now(): String = OUT.format(Instant.now().atZone(java.time.ZoneOffset.UTC))

    /** Tolerant parser: offsets, 0-9 fractional digits, always → UTC Instant. */
    fun parse(value: String): Instant? = try {
        OffsetDateTime.parse(value, IN).toInstant()
    } catch (_: Exception) {
        null
    }
}
