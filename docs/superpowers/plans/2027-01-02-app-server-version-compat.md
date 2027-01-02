# App ↔ server version compatibility Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** One hand-set `VERSION` for the repo. The server says its version and the
Android version it needs. The app checks that on every open and on every request,
and shows an update banner or a lock screen.

**Architecture:** Go `version` package, a `/api/version` endpoint and an `/api`
gate middleware. On Android, a pure `evaluate` rule, a `CompatMonitor` that
fetches and remembers the server's answer, and an OkHttp interceptor that
sends the version and catches 426. Then Compose UI for the banner and the lock
screen. Workflows read `VERSION`.

**Tech Stack:** Laravel for Go v0.3.0, Kotlin/Compose, OkHttp 4.12, GitHub Actions.

**Spec:** `docs/superpowers/specs/2027-01-02-app-server-version-compat-design.md`

## Global Constraints

- `VERSION` holds `MAJOR.MINOR.PATCH` and starts at `1.1.0`. `MinAndroid = "1.1.0"` and `MIN_SERVER = "1.1.0"`.
- Header `X-Wangku-Version`. A too-old or unparsable version gets `426 {"error":"update_required","min_android":"<MinAndroid>"}`. A missing header passes.
- `/api/version` → `{"version","min_android","apk_url"}`. `apk_url` = `https://github.com/FarizInk/wangku/releases/download/android-v<version>/wangku.apk`, or the `releases/latest/download/wangku.apk` link when the version is `dev`.
- `versionCode = major*10000 + minor*100 + patch`, and `versionName = VERSION`.
- Copy is English, exactly as the spec words it. Contract goldens stay green.
- Agents never push.

## Review Focus

- Offline on open, with a remembered `AppTooOld` answer: still locked (it stays true). With nothing remembered: not locked. This is covered by `CompatMonitorTest`.
- The server address changes while locked: the answer from the old address must not lock the new one. Covered by `CompatMonitorTest.answerIsPerAddress`.
- `X-Wangku-Version` with a suffix such as `1.1.0-dev` is compared by its `X.Y.Z` part. Covered by the Go and Kotlin semver tests.
- A 404 from an old server's `/api/version` is `ServerTooOld`, but a 5xx keeps the remembered answer. Covered by the fetcher tests.
- A 426 from any request locks the app even without a fresh `/api/version`. Covered by `VersionInterceptorTest` plus `CompatMonitorTest`.

---

### Task 1: Server version, endpoint, gate, download link

**Files:**
- Create: `backend/version/version.go`, `backend/version/version_test.go`, `backend/handlers/api/version/version.go`, `backend/tests/feature/api_version_test.go`
- Modify: `backend/routes/api.go`, `backend/handlers/web/unduh/unduh.go`, `backend/tests/feature/admin_test.go:361`, `backend/docker/Dockerfile`, `backend/compose.prod.yaml`

**Produces:**
- `version.Current string` (default `"dev"`) and `version.MinAndroid = "1.1.0"`
- `version.Parse(s) (Semver, bool)`, `Semver.Less(Semver) bool`
- `version.APKURL() string`, and the `version.Gate{}` middleware

- [ ] Tests:
  - `TestParse`: accepts `1.2.3` and `1.2.3-dev`; rejects `1.2`, `abc`, `` and `dev`.
  - `TestLess`: `1.9.0` < `1.10.0`.
  - `TestAPKURL`: `dev` → the latest link; `1.2.0` → `android-v1.2.0`.
  - Feature: `GET /api/version` → 200 with the JSON shape.
  - Feature: with `X-Wangku-Version: 1.0.9` → `POST /api/auth/login` returns 426 with the body; `1.1.0` or no header → not 426; `garbage` → 426; `/api/version` with `0.1.0` → 200.
  - Feature: `/unduh/apk` Location = `version.APKURL()`.
- [ ] Implement. Register the version route outside the gate, and put the gate on the rest of `/api`.
- [ ] Dockerfile: `ARG WANGKU_VERSION=dev`, then `-ldflags="-s -w -X app/version.Current=${WANGKU_VERSION}"`. Prod compose build args: `WANGKU_VERSION: ${WANGKU_VERSION:-dev}`.
- [ ] `docker compose run --rm app go test -count=1 ./...`, plus vet and gofmt, all clean. Commit `feat(api): server version, /api/version and the Android version gate`.

### Task 2: Android version from VERSION, semver and the compat rule

**Files:**
- Create: `VERSION`, `android/app/src/main/java/id/wangku/app/compat/Semver.kt`, `compat/Compat.kt`, with tests in `app/src/test/java/id/wangku/app/compat/`
- Modify: `android/app/build.gradle.kts`

**Produces:**
- `Semver.parse(String): Semver?` and `compareTo`
- `sealed interface ServerAnswer { Unknown; Missing; data class Known(version: String, minAndroid: String, apkUrl: String) }`
- `sealed interface Compat { Ok; UpdateAvailable(version, apkUrl); AppTooOld(minAndroid, apkUrl); ServerTooOld(serverVersion: String?) }`
- `fun evaluate(app: String, minServer: String, answer: ServerAnswer): Compat`
- `const val MIN_SERVER = "1.1.0"` in `compat/Compat.kt`

- [ ] `CompatTest` covers each spec row:
  - Unknown → Ok
  - dev → Ok
  - Missing → ServerTooOld(null)
  - app 1.1.0 / min 1.2.0 → AppTooOld
  - server 1.0.5 with MIN_SERVER 1.1.0 → ServerTooOld("1.0.5")
  - server 1.2.0 with app 1.1.0 → UpdateAvailable
  - server 1.1.0 with app 1.2.0 → Ok
  - AppTooOld wins over UpdateAvailable
- [ ] gradle: read `rootProject.file("../VERSION")`, fail the build on a malformed value, compute `versionCode`, and drop `WANGKU_VERSION_CODE`.
- [ ] `./gradlew :app:testDebugUnitTest` passes. Commit `feat(android): version from VERSION and the compat rule`.

### Task 3: Fetch, remember, header, 426

**Files:**
- Create: `compat/CompatMonitor.kt`, `compat/VersionInterceptor.kt`, `compat/CompatStore.kt`, plus tests
- Modify: `data/remote/ApiClient.kt` (`okHttp(tokenProvider, version, onUpdateRequired)`), `WangkuApp.kt`

**Produces:**
- `interface CompatStoreLike { fun load(address: String): ServerAnswer; fun save(address: String, answer: ServerAnswer); var dismissed: String? }`
- `class CompatMonitor(appVersion, minServer, address: StateFlow<String>, fetch: suspend (String) -> ServerAnswer?, store, scope)`:
  - `state: StateFlow<Compat>`
  - `suspend fun refresh()`
  - `fun updateRequired(address: String, minAndroid: String)`
  - `bannerDismissed: StateFlow<String?>` and `fun dismiss(version: String)`
  - `fetch` returns null when the server is unreachable or answers 5xx.
- `fun fetchServerAnswer(client: OkHttpClient, address: String): ServerAnswer?` returns `Known` on 200, `Missing` on 404, and null otherwise.
- `VersionInterceptor(version: String, onUpdateRequired: (minAndroid: String) -> Unit)`

- [ ] Tests:
  - The monitor keeps the remembered answer when `fetch` returns null.
  - `answerIsPerAddress`.
  - `updateRequired` flips the state to AppTooOld.
  - Dismissing hides the banner for that version only.
  - The interceptor adds the header; a 426 body calls back with the min (checked through an OkHttp chain fake).
  - The fetcher: 200 → Known, 404 → Missing, 500 → null (checked through a fake `Interceptor` short-circuit).
- [ ] Wire it in `WangkuApp`:
  - `compat` is built after `servers`.
  - The okHttp client gets the interceptor.
  - `refresh` runs whenever the address changes.
- [ ] Tests pass. Commit `feat(android): check the server's version, send ours`.

### Task 4: Banner, lock screen, unsent list, Settings line

**Files:**
- Create: `ui/compat/UpdateBanner.kt`, `ui/compat/LockScreen.kt`, `ui/compat/UnsentList.kt`
- Modify: `data/local/WangkuDb.kt` (`unsentRows(): Flow<List<TransactionEntity>>`), `MainActivity.kt`, `AppScaffold.kt` (pass the banner to Home), `ui/home/HomeScreen.kt` (`banner` slot), `ui/settings/SettingsScreen.kt` (the ConfirmLoss list and "Version X · Server Y"), `design/05-android.md`

- [ ] Design spec first: add the "Update banner" and "Lock screen" recipes to `design/05-android.md`.
- [ ] `MainActivity`:
  - Call `compat.refresh()` on every STARTED.
  - When the state is `AppTooOld` or `ServerTooOld`, render `LockScreen` instead of Login or the scaffold, and don't start a sync.
  - `LockScreen(compat, host, current, signedIn, unsent, onDownload, onChangeServer, onLogOut)` uses the existing `SignOutViewModel` dialogs. Signed out, it uses `serverVm.openForm()` and `ServerForm`.
- [ ] Home banner: it shows for `UpdateAvailable` when `version != dismissed`. "Download" opens `apkUrl` with `ACTION_VIEW`; ✕ dismisses it.
- [ ] `./gradlew :app:testDebugUnitTest :app:assembleDebug` passes. Commit `feat(android): update banner and lock screen`.

### Task 5: Workflows and docs

**Files:**
- Modify: `.github/workflows/android-release.yml`, `.github/workflows/web-image.yml`, `CLAUDE.md`, `backend/README.md`, `android/README-ANDROID.md`, `README.md`
- Create: `.github/workflows/image-cleanup.yml`

- [ ] android-release:
  - Use `fetch-depth: 0`, and trigger on `VERSION` too.
  - The version step validates semver. If the tag exists, run `git diff --quiet android-v$V HEAD -- android/app android/build.gradle.kts android/settings.gradle.kts android/gradle VERSION`: a diff fails with "bump VERSION", and no diff sets skip.
  - Release under the tag `android-v$V` with the title "Wangku for Android $V".
- [ ] web-image:
  - Trigger on `VERSION` too. Read `V` and `MIN` (grep `MinAndroid = "` in `backend/version/version.go`), and fail if `MIN > V` by `sort -V`.
  - Poll `gh release view android-v$V` for up to 30 minutes.
  - Build arg `WANGKU_VERSION`. Tag `latest`, plus `$V` when `docker buildx imagetools inspect` says it's missing. Drop the `sha` tags.
- [ ] image-cleanup: `actions/delete-package-versions@v5`, with `package-type: container`, `min-versions-to-keep: 5` and `delete-only-untagged-versions: true`, weekly plus `workflow_dispatch`.
- [ ] Docs:
  - `CLAUDE.md` "Versioning" and "Git" sections, per the spec.
  - README deploy and rollback using version tags.
  - README-ANDROID releasing steps.
- [ ] Lint the YAML with ruby. Commit `ci: release by VERSION, version-tagged images, cleanup`.

### Task 6: Verify on the emulator, screenshots

- [ ] Run the dev server with `go run -ldflags "-X app/version.Current=<v>" .` for these cases:
  - `1.2.0` → the banner.
  - `MinAndroid` raised temporarily (not committed) or an app built at `1.0.9` → AppTooOld.
  - `1.0.5` → ServerTooOld.
- [ ] Use a `.dev` debug install. Take screenshots in light and dark. Restore everything.
