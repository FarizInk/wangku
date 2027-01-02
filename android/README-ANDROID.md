# Wangku Android

Offline-first expense tracker (Kotlin + Jetpack Compose, Galaxy design language). The primary store is Room on-device; the server is the sync partner (LWW), and receipt scanning posts to the server's `/api/scan`.

## Build & run (debug)

```bash
cd android
# one-time: JDK 17 + Android SDK required (ANDROID_HOME must point at the SDK)
./gradlew :app:assembleDebug
adb install -r app/build/outputs/apk/debug/app-debug.apk
```

Dev server: run the backend (`cd backend && docker compose up`); from the emulator its address is `http://10.0.2.2:3000/` (the default). The server can be changed on the sign-in screen, or from **Settings → Change server**, which signs out first. It has to be `https://` (plain http only for `localhost` and `10.0.2.2`) and answer `/healthz`; it is stored encrypted on-device.

## Releases

The app's version is the repo's `VERSION` file (`MAJOR.MINOR.PATCH`; rules in
the root `CLAUDE.md` "Versioning"). `versionName` is that text and
`versionCode` follows from it (`1.2.3` → 10203), so a new version always
installs over the old one.

A push to `main` that changes `VERSION` runs
`.github/workflows/android-release.yml`: unit tests, a signed APK, and a GitHub
release `android-v<VERSION>` with `wangku.apk`. A push that changes the app
(`android/app`, the Gradle files) without a new `VERSION` fails with "Bump
VERSION", so two different APKs never share a number; other `android/`
changes (this file) publish nothing. It can also be started by hand: Actions
→ Android release → Run workflow.

Each server hands out the APK released with its own version (`/unduh/apk`,
`/api/version`), so a server that lags behind never offers an app too new
for it.

### The version check

On every open, and on every return to the app, it asks its server's
`/api/version` (no token) and remembers the answer per server address;
offline it goes by the last one. Every request also sends
`X-Wangku-Version`, and a `426` answer locks the app at once.

- Server released with a newer app: a banner on Home ("Wangku 1.4.0 is
  available"), closed per version.
- App older than the server's `min_android` (`backend/version.MinAndroid`):
  the lock screen, "Update Wangku to keep going".
- Server older than the app's `MIN_SERVER` (`compat/Compat.kt`), or without
  `/api/version`: the lock screen, "Your server needs an update".

Locked, nothing is deleted: unsent entries stay on the phone and go out once
the app or the server is updated. "Change server" and "Log out" list them
before they would be lost. A `dev` server (no version of its own) never
offers updates nor counts as too old.

### Set up once

Repository → Settings → Secrets and variables → Actions:

| Kind | Name | Value |
|---|---|---|
| Secret | `WANGKU_KEYSTORE_BASE64` | `base64 -i wangku-release.jks` (from `android/`; on a Mac add `\| pbcopy`) |
| Secret | `WANGKU_STORE_PASSWORD` | the keystore's password |
| Secret | `WANGKU_KEY_ALIAS` | the key's alias |
| Secret | `WANGKU_KEY_PASSWORD` | the key's password |
| Variable | `WANGKU_BASE_URL` | the default server, `https://…/` |

Android installs an update only when it is signed with the same key. Keep a
backup of the `.jks` file and its passwords: without them every user has to
uninstall and start over. The keystore is never committed.

The web image workflow waits for `android-v<VERSION>` before it publishes, so
a server never links to an APK that isn't released yet.

### A fork, or a new key

```bash
cd android
keytool -genkeypair -v -keystore wangku-release.jks \
  -alias wangku -keyalg RSA -keysize 2048 -validity 10000 \
  -dname "CN=Wangku, O=Wangku, L=Jakarta, C=ID"
```

### Build one locally

The same names are read from the environment or from `android/local.properties`
(gitignored), with `WANGKU_STORE_FILE` as the path to the keystore, relative to
`android/app`. Then `./gradlew :app:assembleRelease` writes
`app/build/outputs/apk/release/app-release.apk`, with the version in `VERSION`.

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
│   │             SyncWorker (one-shot when there is a network, backoff)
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
- When: on opening or returning to the app, and after every save, edit or delete, as soon as there is a network. No periodic job.
- The local data belongs to one account on one server (`SessionManager`): signing out sends, then erases it, and asks before losing unsent entries. An expired session keeps it for the same account; anyone else signing in erases it, after the same question.
- A Room schema change needs a real migration: phones may hold unsent entries.
- Photos travel separately: a record saves locally with `photo = null` + a local JPEG; `SyncEngine` uploads it (`/api/scan`) after push and pull, then pushes the record again with `photo = photoId`, deleting the temp file only on success. A failed upload waits for the next sync.

## Monthly summary reminder

On the 1st at 08:00 phone time, `reminder/ReminderWorker` posts "Your
<Month> summary is ready" for the month that just ended. It has no amounts,
reads nothing and makes no network call. Tapping it opens the Recap on that
month, and the app syncs as on any open, so the figures include entries
made on the web. One WorkManager job (`monthly-reminder`) is set while
someone is signed in with the Settings switch on (the default). Signing
out or turning the switch off cancels it. The app start never replaces a
job already set: the job's own process start runs that code. Android 13
and up asks for the notification permission once, after the first sign-in.
Force-stopping the app clears its jobs until it is opened again (Android
rule). To try it on an emulator, run
`adb shell cmd jobscheduler run -f -n androidx.work.systemjobscheduler <package> <job id>`;
`adb shell dumpsys jobscheduler <package>` lists the job id.
