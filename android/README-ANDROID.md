# Wangku Android

Offline-first expense tracker (Kotlin + Jetpack Compose, Galaxy design language). The primary store is Room on-device; the server is the sync partner (LWW), and receipt scanning posts to the server's `/api/scan`.

## Build & run (debug)

```bash
cd android
# one-time: JDK 17 + Android SDK required (ANDROID_HOME must point at the SDK)
./gradlew :app:assembleDebug
adb install -r app/build/outputs/apk/debug/app-debug.apk
```

Dev server: run the backend (`cd backend && docker compose up`); from the emulator its address is `http://10.0.2.2:3000/` (the default). A logged-in user can change the server address in **Settings → Server address**; it is stored encrypted on-device.

## Release APK (distribution)

1. Generate a keystore (once, keep it private — it must never be committed):

   ```bash
   cd android
   keytool -genkeypair -v -keystore wangku-release.jks \
     -storepass <storepass> -keypass <keypass> \
     -alias wangku -keyalg RSA -keysize 2048 -validity 10000 \
     -dname "CN=Wangku, O=Wangku, L=Jakarta, C=ID"
   ```

2. Point `android/local.properties` (gitignored) at it:

   ```properties
   WANGKU_STORE_FILE=../wangku-release.jks
   WANGKU_STORE_PASSWORD=<storepass>
   WANGKU_KEY_ALIAS=wangku
   WANGKU_KEY_PASSWORD=<keypass>
   # production server, baked into the APK:
   WANGKU_BASE_URL=https://wangku.example.com/
   ```

3. Build and upload through the admin panel:

   ```bash
   ./gradlew :app:assembleRelease
   # → app/build/outputs/apk/release/app-release.apk (~2.8 MB with R8)
   ```

   Upload via **Admin panel → APK**; users download it from the landing page ("Download for Android") at `<base-url>/unduh/apk`.

4. Install on a phone: copy the APK, open it, allow "install unknown apps" for the file manager, install, sign in with the admin-provisioned account.

## Tests

```bash
./gradlew :app:testDebugUnitTest   # JVM suite (contract, LWW merge, Rupiah, ISO, motion)
./gradlew :app:connectedDebugAndroidTest   # needs an emulator
```

## Architecture map

```
app/src/main/java/id/wangku/app/
├── core/         Iso8601 (UTC-Z stamps), Rupiah (format/parse), Ids (UUID)
├── data/
│   ├── local/    Room: entities, DAOs, Stores (composed queries), outbox
│   ├── remote/   Retrofit contract, DTOs (snake_case aliases), TokenStore
│   ├── sync/     SyncEngine (push outbox → pull delta → LWW merge),
│   │             Merge.kt (pure LWW decisions), UseCases (upsert/delete),
│   │             SyncWorker (one-shot + periodic, backoff)
│   ├── photo/    PhotoCompressor (≤1600px JPEG q70) + PhotoPipeline
│   └──           SessionManager (login/logout state machine)
├── domain/       Records (Transaction/Item/Category), MonthCursor, TxFactory, ScanDraft mapping
└── ui/           theme (Galaxy tokens + typography), components (field/button/chip/row/FAB),
                  login, home, editor (shared manual/scan form), scan (CameraX), recap, settings
```

Manual DI (no framework): `WangkuApp` builds the graph; routes in `AppScaffold.kt` wire ViewModels.

## Sync rules (spec §10)

- Push before pull; outbox ops batched ≤ 500; `applied` ops leave, failures requeue.
- Pull delta `since = serverTime`; merge per row is `updated_at` comparison with the server winning ties (`>=`) — see `Merge.kt` + `SyncLwwTest`.
- Deleted rows arrive as tombstones and overwrite locally (drops queued ops for that id).
- Photos travel separately: a record saves locally with `photo = null` + a local JPEG; `SyncEngine` uploads it (`/api/scan`) after push and pull, then pushes the record again with `photo = photoId`, deleting the temp file only on success. A failed upload waits for the next sync.
