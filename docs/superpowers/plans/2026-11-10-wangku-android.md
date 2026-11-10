# Wangku Android Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build the Wangku Android app — offline-first receipt-and-transaction tracker (Kotlin + Jetpack Compose) that syncs LWW with the existing backend, styled by the Galaxy design language, delivered as a side-loaded APK.

**Architecture:** Single-module Gradle app. Room is the primary store; all writes go to Room first, sync pushes outbox ops to the API. Retrofit+OkHttp/Moshi for the REST contract; WorkManager (via the sync manager) retries pushes; Coil renders receipt photos; ML-free — scanning posts to the server's `/api/scan`. MVVM by-screen ViewModels, no DI framework (manual graph in `App`), because the app is small and the plan wants zero magic on Fariz's first Kotlin codebase.

**Tech Stack:** Kotlin 2.1, Jetpack Compose (BOM 2025.x), Room 2.7, Retrofit 2.11 + OkHttp 4.12 + Moshi 1.15 with codegen, Coil 2.7, WorkManager 2.10, androidx-security-crypto for token storage, Navigation-Compose. Plus Jakarta Sans via `res/font` (AGP 8.x `android:font`). minSdk 26, targetSdk 35, Kotlin JVM target 17.

**Spec:** `docs/superpowers/specs/2026-11-10-wangku-design.md` (§6 data model, §8 scan flow, §9 screens, §10 sync, §11 auth) + `design/` folder — especially `design/05-android.md` (theme/typography/motion recipes), `design/02-tokens.md` (the hex values GalaxyLight/GalaxyDark must copy verbatim), `design/03-components.md` (input/button/FAB anatomy), `design/04-patterns.md` (entry form, vocabulary table). Backend contract lives in `backend/src/routes/api.*.ts` (source of truth for payloads) and README "Catatan untuk aplikasi Android".

## Global Constraints

- **Language policy (`CLAUDE.md`):** every string in the app is English; Indonesian only in domain data (categories from DB, "Rp" grouping via the `formatRupiah`-equivalent, metode_bayar values). UI copy follows `design/04-patterns.md` vocabulary table verbatim: "Add transaction", "Save", "Sign in", "Log out", "No … yet." etc.
- **API contract (immutable):** field names `arah ("in"/"out"), tanggal (YYYY-MM-DD), amount (Int, rupiah), title/kategori_id/pihak/dompet/catatan/nullable, photo (photoId|null), source ("manual"|"scan"), items[nama,qty,unit_price,line_total: Int?], updated_at (ISO-8601 UTC ending Z)`. Auth: `POST /api/auth/login {username,password} → {token,user}`; all `/api/*` need `Authorization: Bearer <token>`; `GET /photo/:id` also accepts the bearer.
- **Sync contract:** pull `GET /api/sync/pull?since=<iso>&limit=500 → {transactions: TransactionJSON[], serverTime}` (transactions include tombstones with `deleted: true`); push `POST /api/sync/push {ops: [{op:"upsert",transaction:TxInput} | {op:"delete",id,updated_at}]} → {results:[{id,status:"applied"|"stale"|"error"}]}` max 500 ops. LWW rule: `updated_at >=` stored server-side; a *stale* result means the server copy won — client must REPLACE its local row with the pulled server copy.
- **LWW client rule (spec §10):** client-generated UUID (v4) ids so web and Android agree on identity; `updated_at` is set on every successful local mutation, never on a failed one; never push a row whose local `updated_at` is older than the server's `updated_at` for the same id (check `lastKnownServerUpdatedAt` fetched by pull).
- **Galaxy values (verbatim from `design/02-tokens.md`):** dark theme: void #14101F, surface #1F1932, sunken #171226, ink #EDE9F7, soft #A79FC0, faint #70678C, halo #2C2446, brand #8B5CF6, brandStrong #9D74F8, expense #F093B1, expenseBg #3B1C2B, income #57C7B4, incomeBg #14332E. Light: void #F7F5FC, surface #FFFFFF, sunken #F1EEFA, ink #241B3C, soft #6E6584, faint #9C94B0, halo #EDE7F8, brand #6D3FD4, brandStrong #5B32B4, expense #C13A63, expenseBg #FBEBF0, income #1E7A6C, incomeBg #E3F4F1. Nebula: 200 #CBBDF4, 400 #8B5CF6, 500 #7A4DE0, 800 #4A2595, 950 #241649.
- **No raw `Color(0x…)` or hex outside `GalaxyTheme.kt`** (design/05 rule). No Material default colors — everything via `LocalGalaxy`.
- **Motion:** single easing `CubicBezierEasing(0.22f, 1f, 0.36f, 1f)`; rise 450ms, stagger 35ms cap 7, spring-pop dampingRatio 0.6, bar-wipe 700ms. Respect system reduced-motion (animator duration scale == 0 ⇒ use snap instantly).
- **Touch targets ≥ 44dp**; standard input height 48dp (`py-3` equivalent), sunken fill, radius 16dp; FAB 56dp radius 20dp.
- **Rupiah formatting:** `Rp 1.234.567` — dot as thousands separator, no decimals, negative amounts show `-` sign (client formats; parse tolerant of dots/spaces in scan result fields the server already parses).
- **Receipt photos:** compress client-side before upload to < 1MB (JPEG q70, max side 1600px — README §Android). Never store full-size originals; store only the compressed JPEG in `filesDir/receipts/` before upload. Offline photos: keep file locally + transaction saved with `photo = null` + `localPhotoPath` set; after upload succeeds, patch the transaction with `photo = photoId`.
- **Server URL config:** build-time default `http://10.0.2.2:3000/` for emulator; a settings screen lets the user change base URL (stored in DataStore) — production builds get the real host via `BASE_URL` gradle property.
- **English code comments/docs everywhere** (CLAUDE.md). Kotlin style: follow ktfmt defaults; files ≤ ~400 lines; no `!!` outside tests.

## Review Focus

1. **Tombstone resurrection during pull** — a pull batch can contain a row the local DB has (id in pending outbox) with an older `updated_at`; merging must compare `updated_at` (equal ⇒ server wins, per LWW `>=`) or pending local edits silently vanish on Android. Test in Task 8.
2. **ISO-8601 formatting pitfalls** — server regex requires `…Z` (UTC) with optional millis; using `OffsetDateTime.now()` on a non-UTC device, or `SimpleDateFormat` with a local timezone, sends `+07:00` offsets the API rejects. Every `updated_at` must come from one shared `Iso8601.now()` helper. Test in Task 3.
3. **Rupiah input parsing** — users type `412.500`, `412500`, `Rp 412.500` in the amount field; the sync API needs Int. Parse must strip dots/spaces/currency prefixes and reject garbage without crashing (return `null`, field shows error). Test in Task 10.
4. **Photo lifecycle offline** — transaction saved offline with photo: local file exists, `photo=null` on the record; after the outbox upsert applies, the file upload must run and the record must be patched with `photo` id, and the local file cleaned only after upload confirmed. Losing this dance leaks disk or breaks the receipt view. Test in Task 9.
5. **Reduced motion** — when `Settings.Global.ANIMATOR_DURATION_SCALE == 0`, every Galaxy animation (rise, stagger, bar-wipe, pop) must render its end state instantly; forgetting this makes the app feel broken for accessibility users. Test in Task 5.

---

### Task 1: Project scaffold — Gradle, app module, Wangku theme boots

**Files:**
- Create: `android/settings.gradle.kts`, `android/build.gradle.kts`, `android/gradle.properties`, `android/gradle/libs.versions.toml` (version catalog), `android/app/build.gradle.kts`, `android/app/src/main/AndroidManifest.xml`, `android/app/proguard-rules.pro`
- Create: `android/app/src/main/java/id/wangku/app/MainActivity.kt` (empty Compose host), `android/app/src/main/java/id/wangku/app/WangkuApp.kt`
- Create: `android/app/src/main/res/values/themes.xml` (windowBackground = void color), `res/values-night/themes.xml`, `res/values/colors_galaxy.xml` (light values), `res/values-night/colors_galaxy.xml` (dark values), `res/xml/backup_rules.xml`
- Test: unit test `android/app/src/test/java/id/wangku/app/GalaxyTokensTest.kt` asserting light/dark hex values byte-equal the spec (`0xFF14101F.toInt()` etc. via the same constants `GalaxyTheme.kt` exposes)

**Interfaces:**
- Consumes: `design/02-tokens.md` hex values; `design/05-android.md` theme skeleton (data class + CompositionLocal).
- Produces: `id.wangku.app.WangkuApp` (Application subclass, holds manual graph later), `MainActivity` setting `setContent { WangkuTheme { ... } }`, and theme files `ui/theme/GalaxyTheme.kt` exporting `GalaxyLight`, `GalaxyDark`, `LocalGalaxy`, `WangkuTheme(systemDark: Boolean, content)` plus `GalaxyTypography` (Plus Jakarta Sans resource fonts mapped per design/05 table). Tooling: `./gradlew` wrapper at repo `android/` level, buildable with `./gradlew :app:assembleDebug` and testable with `./gradlew :app:testDebugUnitTest`.

- [ ] **Step 1: Install toolchain once** — `brew install --cask temurin@17` (or `brew install openjdk@17`), and Android SDK: `brew install --cask android-commandlinetools`, then `sdkmanager "platform-tools" "platforms;android-35" "build-tools;35.0.0" "cmdline-tools;latest"` with `ANDROID_HOME=/opt/homebrew/share/android-commandlinetools`. Generate the Gradle wrapper (`gradle wrapper --gradle-version 8.11.1`). Verify `java -version` shows 17 and `sdkmanager --list_installed` shows platform 35. (One-time environment step; if the user prefers Android Studio later, these remain valid.)
- [ ] **Step 2: Write `GalaxyTokensTest.kt`** — asserts `GalaxyLight.void == 0xFFF7F5FC.toInt()`, `GalaxyLight.brand == 0xFF6D3FD4.toInt()`, `GalaxyLight.income == 0xFF1E7A6C.toInt()`, `GalaxyDark.void == 0xFF14101F.toInt()`, `GalaxyDark.surface == 0xFF1F1932.toInt()`, `GalaxyDark.brand == 0xFF8B5CF6.toInt()`, `GalaxyDark.halo == 0xFF2C2446.toInt()`, plus surface/ink/soft/sunken pairs; 2 tests (light, dark), each iterating all 13 color slots against a `Map<String, ULong>` expected fixture copied verbatim from design/02-tokens.md.
- [ ] **Step 3: Run test** — `cd android && ./gradlew :app:testDebugUnitTest --tests "*GalaxyTokens*"`. Expected: FAIL (classes don't exist).
- [ ] **Step 4: Implement** — version catalog pins (kotlin 2.1.0, AGP 8.7.3, compose-bom 2025.01.01, room 2.7.0-alpha11, retrofit 2.11.0, moshi 1.15.1, okhttp 4.12.0, coil 2.7.0, workmanager 2.10.0, security-crypto 1.1.0-alpha06, datastore-preferences 1.1.1, navigation-compose 2.8.5). `GalaxyTheme.kt` per design/05 skeleton: `GalaxyColors` data class (13 slots + `nebula` list), `GalaxyLight`/`GalaxyDark` constants, `LocalGalaxy`, `WangkuTheme(dark: Boolean, content)` that maps to `MaterialTheme(colorScheme = darkColorScheme/lightColorScheme(...))` with Galaxy slots mapped into M3 roles (primary=brand, background=void, surface, onSurface=ink, onSurfaceVariant=soft, etc.) and `GalaxyTypography` (Plus Jakarta Sans res/font 400–800, body-strong & display-md with `fontFeatureSettings "tnum"`).
- [ ] **Step 5: Run test** — same command. Expected: PASS (both tests).
- [ ] **Step 6: Smoke-build the app** — `./gradlew :app:assembleDebug` produces `app/build/outputs/apk/debug/app-debug.apk` (~< 8 MB). MainActivity shows a temporary `Text("Wangku")` on `void` background — visual check on emulator later.
- [ ] **Step 7: Commit** — "feat(android): project scaffold + Galaxy theme (tokens verified against design/02)"

### Task 2: Room schema + DAO — the offline primary store

**Files:**
- Create: `android/app/src/main/java/id/wangku/app/data/local/TransactionEntity.kt`, `ItemEntity.kt`, `CategoryEntity.kt`, `SyncStateEntity.kt` (single-row: lastPullServerTime), `WangkuDb.kt` (RoomDatabase, version 1), `TransactionDao.kt`, `CategoryDao.kt`, `SyncDao.kt`
- Create: `android/app/src/main/java/id/wangku/app/domain/TransactionRecord.kt`, `ItemRecord.kt`, `CategoryRecord.kt` (pure domain models used by ViewModels — entity↔domain mappers in `data/local/Mappers.kt`)
- Test: `android/app/src/test/java/id/wangku/app/data/MappingTest.kt`; instrumented test `android/app/src/androidTest/java/id/wangku/app/data/TransactionDaoTest.kt` (Room on-device, in-memory)

**Interfaces:**
- Consumes: API field contract from Global Constraints (entities mirror it 1:1 — no creative renaming).
- Produces: `TransactionDao` with exactly these suspend calls: `observeMonth(userId, monthPrefix): Flow<List<TransactionRecord>>` (WHERE `deleted = 0 AND tanggal LIKE month || '%'` ORDER BY `tanggal DESC, created_at DESC`), `getById(id)`, `observeSummary(userId, monthPrefix): Flow<MonthSummary?>` (SUM amount by arah), `upsertAll(records)`, `upsertOne(record)`, `deleteHard(ids)` — used by pull to overwrite, `pendingOps(): List<TransactionEntity>` (rows where `needs_push = 1`), `markSynced(id, updatedAt)`, `softDeleteLocal(id, updatedAt)` (sets deleted=1, needs_push=1), `insertCategories(list)`, `observeCategories(arah)`. And `SyncDao`: `getServerTime(): String?`, `setServerTime(iso)`. `CategoryDao`: `observeAll(): Flow<List<CategoryRecord>>`, `replace(list)`.

- [ ] **Step 1: Write `MappingTest.kt`** (pure JVM): round-trip `TransactionRecord → TransactionEntity → TransactionRecord` equality; a helper `TransactionRecord.fromJsonShape()` mapping the API JSON shape (arah string, amount Int, items list, nullable fields) — asserts null-correctness: `title=null` ↔ absent UI; `deleted=true` row still maps (tombstones are data, not errors).
- [ ] **Step 2: Run** — `./gradlew :app:testDebugUnitTest --tests "*Mapping*"`. Expected: FAIL (types missing).
- [ ] **Step 3: Implement entities + mappers + DAOs** per Interfaces block; Room 2.7 with `@Upsert`, `@Transaction` item lists saved as child rows keyed by `transaction_id` (cascade delete); `SyncStateEntity` single row id=0. Room schema exported to `app/schemas/` via KSP config (`room.schemaLocation`).
- [ ] **Step 4: Write `TransactionDaoTest.kt`** (androidTest, in-memory Room): insert 3 records across 2 months → `observeMonth("2026-11")` returns exactly the 2 November rows newest-first (uses `runBlocking` + first()); `softDeleteLocal` sets `deleted=1, needs_push=1`, `pendingOps()` returns it; `upsertAll` with a tombstone row (deleted=true, newer updated_at) replaces the live row (id unchanged); summary sums only `deleted=0`.
- [ ] **Step 5: Run** — `./gradlew :app:connectedDebugAndroidTest` (emulator required; see step 6 note). Expected: PASS.
- [ ] **Step 6: Start emulator once, keep for session** — `brew install --cask android-platform-tools` provides `adb`; create AVD via `avdmanager create avd -n test -k "system-images;android-35;google_apis;arm64-v8a"` (image downloaded by sdkmanager in Task 1) and boot `emulator -avd test -no-window -no-audio &`. If emulator unavailable in CI-like session, mark this task's connected test as `@Ignore` with a TODO and rely on unit tests + later manual verification — record the ruling in the ledger.
- [ ] **Step 7: Commit** — "feat(android): Room store — transactions/items/categories, month queries, pending-op flags"

### Task 3: Time, Rupiah, UUID helpers (the two hard correctness corners)

**Files:**
- Create: `android/app/src/main/java/id/wangku/app/core/Iso8601.kt`, `Rupiah.kt`, `Ids.kt`
- Test: `android/app/src/test/java/id/wangku/app/core/Iso8601Test.kt`, `RupiahTest.kt`

**Interfaces:**
- Consumes: Global Constraints (server regex `^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?Z$`, Rupiah format).
- Produces: `object Iso8601 { fun now(): String; fun parse(s: String): Instant? }` — `now()` formats current instant in **UTC** with `DateTimeFormatter` pattern `uuuu-MM-dd'T'HH:mm:ss.SSS'Z'` (always millis, always trailing Z, locale ROOT); `parse` accepts 0–3 fractional digits and offsets (`+07:00`) converting to UTC Instant. `object Rupiah { fun format(amount: Int): String  // "Rp 1.234.567"; fun parse(input: String): Int? }` — parse strips "Rp", spaces, dots, commas-as-thousands, en-dash; returns null on empty/garbage/negative; accepts plain digits. `object Ids { fun newUuid(): String }` (delegates `UUID.randomUUID()`; exists only so tasks don't hardcode the source).

- [ ] **Step 1: Write `Iso8601Test.kt`** — `now()` output matches regex `^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}Z$` AND parses back to a value within 5s of `Instant.now()`; `parse("2026-11-10T03:20:00+07:00") == parse("2026-11-09T20:20:00Z")`; `parse("2026-11-10T03:20:00.5Z")` works (1 fractional digit); `parse("garbage") == null`. This pins Review Focus #2.
- [ ] **Step 2: Write `RupiahTest.kt`** — `format(412500) == "Rp 412.500"`, `format(1234567) == "Rp 1.234.567"`, `format(0) == "Rp 0"`; `parse("412.500") == 412500`, `parse("Rp 1.234.567") == 1234567`, `parse("412500") == 412500`, `parse("") == null`, `parse("abc") == null`, `parse("-5") == null`. This pins Review Focus #3 part 1.
- [ ] **Step 3: Run** — `./gradlew :app:testDebugUnitTest --tests "*Iso8601*" --tests "*Rupiah*"`. Expected: FAIL.
- [ ] **Step 4: Implement** the three objects (java.time only; no extra dependency).
- [ ] **Step 5: Run** — same command. Expected: PASS.
- [ ] **Step 6: Commit** — "feat(android): utc-tight ISO timestamps + Rupiah format/parse"

### Task 4: API client — Retrofit contract + auth token storage

**Files:**
- Create: `android/app/src/main/java/id/wangku/app/data/remote/ApiService.kt`, `ApiModels.kt` (request/response DTOs mirroring Global Constraints), `ApiClient.kt` (OkHttp + Moshi + Retrofit factory), `TokenStore.kt` (EncryptedSharedPreferences: token + username + baseUrl override)
- Create: `android/app/src/main/java/id/wangku/app/data/remote/PullResponse.kt`, `PushRequest.kt` (typed sync DTOs)
- Test: `android/app/src/test/java/id/wangku/app/data/remote/ContractSerializationTest.kt` (Moshi round-trip against JSON fixtures copied from the backend's zod schemas)

**Interfaces:**
- Consumes: backend endpoints enumerated in Global Constraints; `TokenStore` used by OkHttp `AuthInterceptor` (adds `Authorization: Bearer` except on `/api/auth/login`).
- Produces: `ApiService` interface: `@POST("api/auth/login") suspend fun login(@Body body: LoginRequest): LoginResponse`; `@GET("api/transactions") suspend fun listTransactions(@Query("month") month: String): TxListResponse`; `@GET("api/categories") suspend fun categories(@Query("arah") arah: String): CategoryListResponse`; `@GET("api/dompet") suspend fun dompets(): DompetResponse`; `@GET("api/sync/pull") suspend fun pull(@Query("since") since: String, @Query("limit") limit: Int = 500): PullResponse`; `@POST("api/sync/push") suspend fun push(@Body body: PushRequest): PushResponse`; `@Multipart @POST("api/scan") suspend fun scan(@Part photo: MultipartBody.Part): ScanResponse`; `@GET("photo/{id}") suspend fun photo(@Path("id") id: String): ResponseBody` (raw bytes for Coil-less fetch); `@POST("api/auth/change-password")`. `ApiClient.create(baseUrl: String, tokenProvider: () -> String?)` static factory. DTOs use Moshi codegen (`@JsonClass(generateAdapter=true)`), field names verbatim from the contract (they look Indonesian — that is the immutable API, per CLAUDE.md domain-data clause).

- [ ] **Step 1: Write `ContractSerializationTest.kt`** — three Moshi round-trip fixtures as raw JSON strings copied from the zod shapes: (a) `TxJson { id, arah: "out", tanggal: "2026-11-05", amount: 25000, title: "Makan siang", kategori_id: null, pihak: "Warteg", dompet: "Tunai", catatan: null, photo: null, source: "manual", deleted: false, created_at, updated_at: "2026-11-10T03:00:00.000Z", items: [{nama, qty, unit_price, line_total}] }` parses with nulls exactly where written and serializes back identically (key order irrelevant, values equal); (b) PullResponse with one tombstone (`deleted: true`) and `serverTime`; (c) PushRequest ops union serializes as `{"op":"upsert","transaction":...}` / `{"op":"delete","id","updated_at"}` (Moshi polymorphic via custom adapter with `@Json(name="op")` discriminator).
- [ ] **Step 2: Run** — `./gradlew :app:testDebugUnitTest --tests "*Contract*"`. Expected: FAIL (DTOs/adapter missing).
- [ ] **Step 3: Implement** DTOs + polymorphic PushOp adapter (sealed class `PushOp` with `@JsonClass` subclasses and a small `PushOpAdapter` choosing on the literal `op` key) + `ApiService` + `TokenStore` (EncryptedSharedPreferences alias `wangku_secure`) + `AuthInterceptor` + base-URL override resolution (TokenStore override else gradle default).
- [ ] **Step 4: Run** — same. Expected: PASS.
- [ ] **Step 5: Commit** — "feat(android): Retrofit API client wired to backend contract + secure token store"

### Task 5: Galaxy components — theme widgets + GalaxyTextField/Buttons/FAB + motion

**Files:**
- Create: `android/app/src/main/java/id/wangku/app/ui/components/GalaxyTextField.kt`, `GalaxyButton.kt`, `GalaxyFab.kt`, `GalaxyChip.kt` (direction badge), `GalaxyRow.kt` (transaction row per design/03 list-row anatomy), `SectionLabel.kt` (overline style), `Emptiness.kt` ("No … yet." + one-liner pattern)
- Create: `android/app/src/main/java/id/wangku/app/ui/motion/GalaxyMotion.kt` (easing constants, `MotionConfig` read from `LocalContext` animator scale, `riseIn`, `staggerSpec`, `popSpec`, `wipeSpec`)
- Test: `android/app/src/test/java/id/wangku/app/ui/motion/MotionMathTest.kt` (pure functions: stagger delay cap; reduced-motion ⇒ zero-duration)

**Interfaces:**
- Consumes: `LocalGalaxy`, `GalaxyTypography` (Task 1); design/03 anatomy (input 48dp sunken/ringed focus/border states, button variants, row layout with direction chip + right-aligned tabular amount).
- Produces: `GalaxyTextField(value, onValueChange, label: String, hint: String?, errorMessage: String?, keyboardType, visualTransformation, singleLine=true, modifier)` — label pinned ABOVE the field (`Text` caption/soft outside box, design rule: no float-in labels); 48dp `BasicTextField` in a `Box` with `RoundedCornerShape(16.dp)` + sunken fill + 1dp halo border → focused 2dp brand + ring; hover/pressed via `interactiveHighlight`. `GalaxyButton(text, onClick, variant: Primary/Secondary/Ghost/DestructiveGhost, leadingIcon, modifier)` 44dp, scale-press 0.99 via `animateFloatAsState`. `GalaxyFab(onClick)` 56dp radius 20dp brand + glow shadow. `GalaxyMotion` object: `val Easing = CubicBezierEasing(0.22f,1f,0.36f,1f)`, `staggerDelay(index, enabled)` caps at `min(index,6)*35.ms`, `reducedMotion(context)` reads `Settings.Global.getFloat(resolver, ANIMATOR_DURATION_SCALE, 1f) == 0f`.

- [ ] **Step 1: Write `MotionMathTest.kt`** — `staggerDelay(0)==0`, `staggerDelay(10)==6*35` (cap), `GalaxyMotion.reducedMotion(null-ish resolver stub) == true` for scale 0 fixture (function is pure: takes the float directly — `reducedMotion(scale: Float)`; wrapper fetches the setting). Pins Review Focus #5 at the math level.
- [ ] **Step 2: Run** — `./gradlew :app:testDebugUnitTest --tests "*Motion*"`. Expected: FAIL.
- [ ] **Step 3: Implement** components + motion kit exactly per Interfaces (every color via `LocalGalaxy` — dark+light verified by preview in Step 5 since Compose previews render both if annotated with both themes).
- [ ] **Step 4: Run** — test passes; then `./gradlew :app:assembleDebug` compiles.
- [ ] **Step 5: Visual check on emulator** — install debug APK, temporarily swap MainActivity content to a demo column (one of each component, light+dark via the toggle) and screenshot both themes: field 48dp sunken with brand ring on focus, button press scale, FAB glow, row anatomy. Compare against `design/03-components.md`; adjust until it matches.
- [ ] **Step 6: Commit** — "feat(android): Galaxy component kit + motion kit (reduced-motion aware)"

### Task 6: Login + settings (base URL) + MainViewModel session bootstrap

**Files:**
- Create: `android/app/src/main/java/id/wangku/app/ui/login/LoginScreen.kt`, `LoginViewModel.kt`; `android/.../ui/settings/SettingsScreen.kt` (base URL field, theme picker system/light/dark, sign out)
- Create: `android/.../data/SessionManager.kt` (token+username state flow; `login()`, `logout()`, `restore()`)
- Create: `android/.../MainActivity.kt` (rewrite: root `WangkuScaffold` with Navigation-Compose NavHost; decides Login vs Home routes from SessionManager)
- Create: `android/app/src/main/java/id/wangku/app/ui/theme/ThemeController.kt` (DataStore pref `theme_mode`: "system"|"light"|"dark"; flows into WangkuTheme)
- Test: `android/app/src/test/java/id/wangku/app/ui/login/LoginViewModelTest.kt` (fake ApiService)

**Interfaces:**
- Consumes: `ApiService.login`, `TokenStore`, `GalaxyButton/GalaxyTextField` (Tasks 4–5).
- Produces: `SessionManager` exposes `state: StateFlow<SessionState>` (sealed: Loading, SignedOut, SignedIn(username)), `login(user, pass): Result<Unit>` (stores token via TokenStore, fetches nothing else), `logout()`. `LoginViewModel(uiState, username, password, onSubmit, errorMessage)`. Nav routes: `"login"`, `"home"`, `"recap"`, `"scan"`, `"settings"`, `"editor?txId={id}"`, `"scanner"`.

- [ ] **Step 1: Write `LoginViewModelTest.kt`** — fake `ApiService.login` success stores token and `state` becomes SignedIn; wrong-password 401 maps `errorMessage == "Incorrect username or password"`; empty fields → local "Username and password are required" without calling API.
- [ ] **Step 2: Run** — expected FAIL; implement LoginViewModel + SessionManager + screens; Login layout follows design/03+04 (logo mark, two GalaxyTextFields, primary full-width button); error text renders in expense color banner.
- [ ] **Step 3: Run** — PASS. Then wire MainActivity: `NavHost` + start destination from `SessionState`; theme pref applies immediately.
- [ ] **Step 4: Visual smoke on emulator** — login against `http://10.0.2.2:3000` with a real (locally running) backend; wrong creds show the banner; success lands on empty Home placeholder text; settings persists a base-URL override; sign out returns to Login.
- [ ] **Step 5: Commit** — "feat(android): login, session, settings, navigation skeleton"

### Task 7: Home screen — month list + summary + navigation month rail

**Files:**
- Create: `android/app/src/main/java/id/wangku/app/ui/home/HomeScreen.kt`, `HomeViewModel.kt`; `android/.../ui/home/MonthRail.kt` (chevron prev/next + label)
- Create: `android/.../domain/MonthCursor.kt` (`current(): String = "2026-11"` shape, `shift(month, ±1)` Dec↔Jan wrap tested)
- Test: `android/app/src/test/java/id/wangku/app/domain/MonthCursorTest.kt`, `android/app/src/androidTest/java/id/wangku/app/ui/home/HomeScreenTest.kt` (Compose test w/ fake DAO flow)

**Interfaces:**
- Consumes: `TransactionDao.observeMonth/observeSummary` (Task 2), `Rupiah.format`, `GalaxyRow`, `MonthCursor`, motion stagger.
- Produces: `HomeViewModel(month: StateFlow<String>, transactions: Flow<List<DayGroup>>, summary: StateFlow<SummaryUi>)` where `DayGroup(label: String — "Today"/"Yesterday"/"Thu, 5 Nov 2026", items: List<TransactionRecord>)` and grouping mirrors web `groupByDay` (same fallback order title → pihak → category name → "Untitled"). Nav callbacks: `onEdit(txId)`, `onDeleteConfirm(tx)` triggers `SoftDeleteUseCase` (Task 8) — row delete icon posts a confirm dialog first (design/04).

- [ ] **Step 1: Write `MonthCursorTest.kt`** — `shift("2026-12", +1) == "2027-01"`, `shift("2026-01",-1)=="2025-12"`, `shift("2026-07",0)=="2026-07"`, `current()` returns current utc month. Mirrors web `shiftMonth` tests.
- [ ] **Step 2: Write `HomeScreenTest.kt`** (Compose UI test, fake flows): renders 2 groups with correct labels, hero shows `Rp 40.000` out + `+ Rp 0 income`, tapping a row's delete icon shows the confirm dialog, empty state shows "No transactions this month yet."
- [ ] **Step 3: Run** — expected FAILs; implement Screen/ViewModel with stagger entrance (cap 7), hero (nebula-950 radial gradient — `Brush.radialGradient(colorStops = ...)` replicated from web CSS with nebula800→950), month rail, grouped `LazyColumn`, sticky glance column omitted (mobile branch — design/04 bottom-nav branch is authoritative for Android).
- [ ] **Step 4: Run** — both PASS.
- [ ] **Step 5: Commit** — "feat(android): home — month list, hero, today/yesterday grouping, month nav"

### Task 8: Sync engine — pull/push with LWW + tombstones + outbox

**Files:**
- Create: `android/app/src/main/java/id/wangku/app/data/sync/SyncEngine.kt`, `Outbox.kt` (table-backed queue inside Room: `OutboxEntity(op: "upsert"|"delete", txId, payloadJson, createdAt)`), `SyncWorker.kt` (WorkManager wrapper, backoff exponential, network constraint), `SoftDeleteUseCase.kt`
- Modify: `android/.../data/local/WangkuDb.kt` (add OutboxEntity, version 1→2 with migration or fall back to destructive for early dev — choose fallbackMigration since no production installs exist; note in code comment)
- Test: `android/app/src/test/java/id/wangku/app/data/sync/SyncLwwTest.kt` (pure merge math with fake dao+api); `android/app/src/androidTest/.../SyncEngineTest.kt` optional connected variant

**Interfaces:**
- Consumes: `ApiService.pull/push`, `TransactionDao` (Task 2), `Iso8601` (Task 3), `SessionManager` token.
- Produces: `SyncEngine(api, db, tokenStore)` with `suspend fun syncNow(): SyncResult` — order: **push first** (local pending ops: outbox upserts serialize the full TxInput with freshly stamped `updated_at`; delete ops soft-deleted), then **pull** `since = SyncDao.getServerTime() ?: "1970-01-01T00:00:00.000Z"` full fetch limited 500, applying merge rule per transaction: if local row exists AND (`local.updated_at >= server.updated_at`) AND local.needs_push → keep local, **do not** overwrite (its outbox op still queued); else upsertAll server copy (tombstones overwrite live rows only when their `updated_at` is newer or local isn't pending — Review Focus #1). After pull store `serverTime`. Also emits `syncState: StateFlow<SyncState>` (Idle/Syncing/Done/Error with the small "syncing…" caption the design wants under the month rail).

- [ ] **Step 1: Write `SyncLwwTest.kt`** — four cases with fake in-memory DAO + fake Api: (a) pull row newer than local non-pending → local replaced; (b) pull row older than local pending → local kept, still queued; (c) pull row equal `updated_at` to local pending → **server wins** (`>=` rule), local pending op dropped, local replaced; (d) delete op from pull removes local live row AND clears any queued upsert for that id. This pins Review Focus #1 completely.
- [ ] **Step 2: Run** — FAIL; implement merge function `mergePull(local, server): Action` as a **pure function** (unit-testable without Room) + SyncEngine orchestration around it; Outbox ops consumed FIFO, batched ≤ 500 per push; a `status:"stale"`/`"error"` in PushResponse results for an upsert ⇒ requeue that op unless the pull in the same cycle revealed a newer server copy (then drop the op — server won).
- [ ] **Step 3: Run** — PASS unit tests.
- [ ] **Step 4: Integration smoke against the real server** — backend running locally; in-app: airplane mode ON (emulator: `adb shell svc wifi disable; svc data disable`), record a transaction; `syncNow()` fails silently; airplane OFF; WorkManager retries; row appears in the web Home for that user (verify via curl/cookie on :3000). Delete on web, pull on app → row becomes tombstone locally and disappears from Home. Record observed timing.
- [ ] **Step 5: Commit** — "feat(android): sync engine — outbox push, LWW pull merge, tombstones, WorkManager retry"

### Task 9: Receipt photos — capture/compress/upload + Coil display

**Files:**
- Create: `android/app/src/main/java/id/wangku/app/data/photo/PhotoPipeline.kt` (compress+store+upload+patch), `android/.../data/photo/PhotoCompressor.kt` (BitmapFactory downscale → JPEG q70 ≤1600px — pure function testable), `android/.../ui/components/ReceiptThumb.kt` (Coil AsyncImage with local file or `photo` id resolved via bearer header)
- Modify: `android/.../data/sync/SyncEngine.kt` — after a successful outbox upsert of a row with `localPhotoPath` and `photo == null`, run photo upload and patch the row (Task 9 owns the dance; SyncEngine just calls it)
- Test: `android/app/src/test/java/id/wangku/app/data/photo/PhotoCompressorTest.kt` (compress a generated test bitmap; assert output ≤ target size and dimensions)

**Interfaces:**
- Consumes: `ApiService.scan` (multipart) and `ApiService.photo` (bearer GET); `TransactionDao` patch — new DAO method `attachPhoto(id, photoId)` clearing `localPhotoPath` after success.
- Produces: `PhotoPipeline.compress(context, uri): File` (writes `filesDir/receipts/<uuid>.jpg` ≤ 1MB, ≤1600px — Review Focus #4 stage 1); `pipeline.uploadPending(context)` called by SyncEngine after push: for each row with `localPhotoPath != null` → `api.scan` → on success `attachPhoto(id, photoId)` + delete temp file; on failure leave both in place for retry. `ReceiptThumb(record)` renders Coil `AsyncImage` — local file when present else `baseUrl+/photo/+id` with OkHttp-credential loader.

- [ ] **Step 1: Write `PhotoCompressorTest.kt`** — generate 4000×3000 Bitmap filled random, `compress` via a seam taking `Bitmap` (pure): output dimensions ≤1600 and bytes ≤ 1_000_000; already-small image passes through unchanged dimension-wise. Pins Review Focus #4 stage 1. (Size assertion uses a real encoder on JVM Robolectric — if Robolectric unavailable, degrade to dimension-only assertions and note it.)
- [ ] **Step 2: Run** — FAIL; implement compressor (pure function on Bitmap) + pipeline + DAO method + Coil loader (OkHttp client with AuthInterceptor shared).
- [ ] **Step 3: Run** — PASS.
- [ ] **Step 4: Manual smoke** — record tx with photo offline; enable airplane mode ON during capture; go online; confirm server receives `/api/scan` (photo appears) and the transaction's `photo` id gets set via the following push (check DB via sqlite3 in backend/data); local thumbnail now loads from the server copy; local temp file gone.
- [ ] **Step 5: Commit** — "feat(android): receipt photo pipeline — compress, offline queue, upload+patch, Coil display"

### Task 10: Transaction editor — the shared form (manual + scan review)

**Files:**
- Create: `android/app/src/main/java/id/wangku/app/ui/editor/EditorScreen.kt`, `EditorViewModel.kt`, `DirectionToggle.kt`, `ItemsRepeater.kt`, `CategoryPicker.kt` (sheet with global+mine lists and "+ new category" inline field), `AmountField.kt` (leading "Rp", digits+dots display formatting via `Rupiah`)
- Create: `android/.../domain/TxFactory.kt` (`newTx(clock, arah)` → blank TransactionRecord with fresh UUID, today, manual source; `fromScanDraft(draft, photoId)` → prefilled record `source="scan"`; `buildTxInput(record): TxInputJson` — the exact mapping into the sync DTO, stamps `Iso8601.now()` on save)
- Test: `android/app/src/test/java/id/wangku/app/domain/TxFactoryTest.kt`, `android/app/src/test/java/id/wangku/app/ui/editor/AutoSumTest.kt`

**Interfaces:**
- Consumes: everything built so far (dao, api, Rupiah, GalaxyTextFields, categories from `CategoryDao.observeAll`, `PhotoPipeline` for attaching picked photos, `TransactionRecord`).
- Produces: `EditorViewModel(mode: EditorMode)` where `sealed interface EditorMode { data class Edit(val txId: String); object New; data class ReviewScan(val draft: ScanDraftJson, val photoLocalPath: String?) }` — Task 11's nav route resolves into these; `state: StateFlow<EditorUi>` (fields + items + errors); `save(): Result<Unit>` validates (amount ≥ 0 integer via `Rupiah.parse`, tanggal format, qty > 0 per item, title ≤ 200 chars) then `upsertOne` + enqueue outbox upsert + (if photo picked) set `localPhotoPath` — the SAME path handles manual-new, edit-existing, and scan-review (spec §6 "two entrances, one form"); `delete()` for edit-mode. `CategoryPicker` auto-creates user categories via `POST /api/categories` when online, queues locally otherwise. `AutoSum` object: `recompute(items, manualFlag)` — sum of `qty*unit_price` per line (using line_total when set) only while manual flag false.

- [ ] **Step 1: Write `TxFactoryTest.kt`** — `newTx` fills id (UUID), arah out, today (UTC-date), source manual, `updated_at` empty until save (assert `Iso8601.now()` called at save via injected clock — factory takes `now: () -> String` param); `fromScanDraft` maps merchant→pihak, metode_bayar→dompet, total→amount, arah fixed "out"; `buildTxInput` produces the exact DTO (field names assert-identical to Global Constraints, e.g. `arah == "out"`).
- [ ] **Step 2: Write `AutoSumTest.kt`** — 2 items (2×12.500, 1×9.500) → 34.500 when manualFlag false; manual flag true → returns existing amount untouched; line_total present on one row → that row uses it.
- [ ] **Step 3: Run** — FAIL; implement factory + AutoSum + EditorViewModel + screens per design/04 wireframe (direction pills; amount field largest with Rp prefix; category sheet is ModalBottomSheet radius 20 top; Save bottom-right primary; items inside "Details (optional)" collapsible section).
- [ ] **Step 4: Run** — PASS.
- [ ] **Step 5: Visual smoke** — new tx manual save → appears in Home; edit path prefills; scan path (Task 11 wires the camera) shows pre-filled form with the banner warnings area; save with airplane ON succeeds locally then syncs later. Note: the editor doubles as the detail view (spec §9 "detail transaksi = semua field + items + foto") — a separate read-only detail screen is deliberately not built in v1; tap row → editor.
- [ ] **Step 6: Commit** — "feat(android): transaction editor — one form for manual/scan, validation, auto-sum, category sheet"

### Task 11: Scan flow — camera capture → upload → review form

**Files:**
- Create: `android/app/src/main/java/id/wangku/app/ui/scan/ScanScreen.kt`, `ScanViewModel.kt` (CameraX preview + capture; result routes to Editor prefilled), `android/.../ui/scan/ScanProgress.kt` (honest loading: elapsed timer + "Reading the receipt…")
- Create: `android/.../domain/ScanDraft.kt` (maps ScanResponse JSON → draft record, warnings list surfaced verbatim)
- Test: `android/app/src/test/java/id/wangku/app/domain/ScanDraftTest.kt`

**Interfaces:**
- Consumes: `PhotoPipeline.compress`, `ApiService.scan`, `TxFactory.fromScanDraft`, `EditorScreen` (Task 10) opened with `draftPayload`.
- Produces: `ScanViewModel(state: Loading|Done(draft)|Failed(warnings))`; camera via CameraX `ImageCapture.takePicture` to temp file → compress → `api.scan` (multipart) → on success navigate `editor?draft=<json>` (pass via SavedStateHandle/EventBus — never through the sync DB: unsaved scans are not transactions yet); on HTTP 4xx/error/timeout ≥ 25s → navigate to a BLANK editor with the photo attached (`localPhotoPath` set) and warnings banner — spec §8's "manual form with photo attached, not a dead-end". Rate-limit/429 warning text passes through.

- [ ] **Step 1: Write `ScanDraftTest.kt`** — full draft JSON fixture (merchant, total `412500` Int, items 2, metode_bayar "QRIS") maps to record with pihak/dompet/amount set, arah "out", photo id passthrough; response with `total: null` → amount 0 and no crash; warnings array passthrough.
- [ ] **Step 2: Run** — FAIL; implement ScanDraft mapping + ScanScreen (CameraX `camera-camera2 1.4.1`, permission request via `rememberLauncherForActivityResult`, capture→compress→upload with the elapsed-time loading UI) + navigation wiring.
- [ ] **Step 3: Run** — PASS.
- [ ] **Step 4: Latency spike (spec §8 requirement)** — against the running backend with 9Router configured: capture→draft-received wall time for 5 receipts (small/medium/large), record median in the ledger; criterion scan < 30s. If exceeded, try smaller compress target (1200px, q60) and re-measure; record values either way.
- [ ] **Step 5: Commit** — "feat(android): scan flow — CameraX capture, upload, honest progress, dead-end-free fallback"

### Task 12: Recap screen + settings polish + bottom nav complete

**Files:**
- Create: `android/app/src/main/java/id/wangku/app/ui/recap/RecapScreen.kt`, `RecapViewModel.kt`, `CategoryBars.kt` (category chips + `bar-wipe` animated bars + trend mini-chart from month summaries)
- Modify: `android/.../MainActivity.kt` NavHost (complete: recap route), bottom NavBar with 3 destinations (Home/Recap/Scan) + floating Add, Settings from the top bar overflow
- Test: `android/app/src/test/java/id/wangku/app/ui/recap/RecapMathTest.kt`

**Interfaces:**
- Consumes: `TransactionDao.observeSummary(month)` for 6 months, categories, `GalaxyChip`, motion `wipeSpec`.
- Produces: `RecapViewModel` — `tren: Flow<List<MonthPoint>>` (month + keluar), `byCategory(arah)`. Bars: width fraction animated `animateFloatAsState(700ms, Easing)`; percent text right-aligned tabular; category chip hashes hue like web `KAT_COLORS` (7-slot hash of name — a pure `katColor(name)` ported and unit-tested).

- [ ] **Step 1: Write `RecapMathTest.kt`** — percentages of totals (86%/14% case from web test), `katColor("Food") == katColor("Food")` deterministic and `katColor` indexes into the 7-slot palette; 6-month series order older→newer.
- [ ] **Step 2: Run** — FAIL; implement screen + bars + trend (trend renders as simple `Canvas` columns, active month brand, others nebula-800 on dark / nebula-300/40 on light — port rekap colors) + bottom nav wiring.
- [ ] **Step 3: Both tests PASS.**
- [ ] **Step 4: Full-app walkthrough checklist on emulator** — login → home month nav across Dec/Jan wrap → add manual → add scanned → edit → delete-with-confirm → recap numbers match web for same month → offline create/delete → sync restore → light+dark everywhere → empty states. Screenshot each screen; note gaps.
- [ ] **Step 5: Commit** — "feat(android): recap + complete bottom navigation"

### Task 13: Release build — signing, minify, APK for distribution

**Files:**
- Modify: `android/app/build.gradle.kts` (release: `minifyEnabled true`, shrinkResources, R8 proguard rules for Moshi/OkHttp/Room; `versionCode/versionName`)
- Create: `android/app/keystore/.gitignore`-ed signing config read from `local.properties` (`WANGKU_STORE_FILE` etc., instructions in a comment); `android/README-ANDROID.md` — build & side-load instructions (Fariz-facing), the `bun run` equivalents: `./gradlew :app:assembleRelease`
- Create: `android/app/src/main/res/data_extraction_rules.xml`, `android/app/src/main/res/xml/network_security_config.xml` (cleartext only for 10.0.2.2/local dev hosts; production HTTPS domain allowed)
- Test: none new — verification is the artifact.

**Interfaces:**
- Consumes: everything.
- Produces: signed `app-release.apk` (< ~8 MB target) uploadable via `/admin/apk`; README-ANDROID documents: generate keystore (`keytool -genkeypair -v -keystore wangku.jks ...`), set `local.properties` values, build, upload through admin, landing download works.

- [ ] **Step 1: Configure release build** — R8 rules for Moshi codegen (keep generated adapters, `-keep class id.wangku.app.**JsonAdapter**`), OkHttp, Room, CameraX; `debuggable false`; verify `./gradlew :app:assembleRelease` builds clean.
- [ ] **Step 2: Produce keystore + local.properties config** (do NOT commit keystore; .gitignore it), sign release.
- [ ] **Step 3: Sanity matrix on release build** — install `assembleRelease` on emulator: login, home, one record with photo, recap; verify OkHttp HTTPS-only rule doesn't break local dev (network_security_config allows 10.0.2.2 cleartext).
- [ ] **Step 4: APK size check** — `ls -lh app-release.apk`; target < 10 MB; if larger, check `./gradlew :app:dependencyReport` for accidental multi-arch/native bloat; enable `resConfigs("en")`.
- [ ] **Step 5: Write `README-ANDROID.md`** — keystore + build + upload + install steps, screenshots optional.
- [ ] **Step 6: Commit** — "feat(android): release build config + distribution README"

---

## Out of scope (deferred, not silently dropped)

- Biometric unlock gate (design/05 lists it; ships in a later pass — first release keeps simple session persistence)
- Change-password screen in-app (API exists; admin reset path documented)
- Multi-wallet balance features (spec §3 non-goal)
- Android screenshots for the README (optional)

## Test runbook (executor's cheat sheet)

- `cd android && ./gradlew :app:testDebugUnitTest` — all JVM tests
- `./gradlew :app:connectedDebugAndroidTest` — needs emulator running
- Backend for integration steps: `cd backend && bun run dev` then app base URL `http://10.0.2.2:3000`
- Build APK: `./gradlew :app:assembleDebug` (dev) / `assembleRelease` (distribution)
