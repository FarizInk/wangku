# Wangku R8 rules

# --- Moshi codegen: keep generated adapters referenced reflectively via Moshi
-keep class **JsonAdapter { *; }
-keepnames class **JsonClass { *; }

# --- OkHttp / Retrofit
-dontwarn okhttp3.internal.platform.**
-dontwarn org.conscrypt.**
-dontwarn org.bouncycastle.**
-dontwarn org.openjsse.**

# --- Tink (androidx.security-crypto) brings compile-only annotations
-dontwarn com.google.errorprone.annotations.**
-dontwarn com.google.api.client.**
-dontwarn org.joda.time.**

# --- Room
-keep class androidx.room.RoomDatabase { *; }
