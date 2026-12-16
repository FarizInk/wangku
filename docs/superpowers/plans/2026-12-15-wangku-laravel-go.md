# Wangku on Laravel Go — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Revised 2026-12-16 (fresh start).** Wangku was never deployed: no data to migrate, no logged-in users to keep. The Android JSON API keeps its exact shape; everything behind it is idiomatic Laravel Go. Tasks 1–4 are done; Tasks R1–R2 replace their Bun-compatibility parts before Task 5.

**Goal:** Replace the Bun + Hono backend with a Laravel Go application that serves the same API, web app and admin, without the Android APK noticing.

**Architecture:** A Laravel Go app in `backend-go/` (module `app`), SQLite driver, server-rendered `html/template` views + htmx (no Inertia/React). Web login = Laravel Go session auth (`auth.Session`, database session driver). API = request guard (`auth.Via`) over an `api_tokens` table holding SHA-256 token hashes. Schema via Laravel Go schema-builder migrations. Each feature is ported test-first from the Bun tests; the API contract is pinned by golden JSON recorded once from Bun.

**Tech Stack:** Go 1.27, `go.laravel.com v0.3.0` (pinned), `go.laravel.com/db/sqlite`, bcrypt via `go.laravel.com/hash`, Tailwind v3 CLI (existing config), htmx + Lucide (vendored), Docker Compose for dev and prod.

**Spec:** `docs/superpowers/specs/2026-12-15-wangku-laravel-go-design.md`

**Framework reference:** the framework's docs ship in the module (`/gocache/mod/go.laravel.com@v0.3.0/docs/*.md` inside the dev container) and the app has `.agents/skills/writing-laravel-go-apps`. Per the app's `AGENTS.md`: **never guess Laravel Go APIs from Laravel PHP — read the installed docs.** Relevant: `authentication.md`, `session.md`, `hashing.md`, `schema.md`, `migrations.md`, `models.md`, `factories.md`, `seeding.md`, `testing.md`, `rate-limiting.md`, `views.md`, `csrf.md`.

## Global Constraints

- Laravel Go only — no plain `net/http` router, no other framework, no fallback to Bun (Fariz, hard line). Hand-rolled code only where Laravel Go has no feature, and then as Laravel Go middleware/guards/services.
- **Idiomatic first** (learning project): use the framework's auth, hash, schema builder, models, factories, validation and test helpers; no compatibility shims for Bun internals.
- **API contract = Bun's**, copied verbatim from `backend/src/routes` + `services`: every JSON field name, key presence, status code and `{"error": "<message>"}` body. Field names stay Indonesian (`nama`, `arah`, `tanggal`, `pihak`, `dompet`, `kategori_id`, `catatan`, `serverTime`; scan prefill `metode_bayar`…). Guests on `/api` → `401 {"error":"unauthorized"}` (`apierr.Render`).
- Timestamps emitted in API JSON: `YYYY-MM-DDTHH:mm:ss.sssZ` (UTC, 3 ms digits) via one helper, `clock.ISO`. Transaction `created_at`/`updated_at` are client-owned strings: stored byte-for-byte, echoed verbatim, compared as strings (LWW, server wins on tie); accepted pattern `^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?Z$`. All other model timestamps are `time.Time`, framework-managed; read the clock via `date.Now(r)`.
- Nullable fields are pointers; API JSON always emits the key, `null` when absent.
- API input is never trimmed or nulled (global `TrimStrings`/`ConvertEmptyStrings` are removed); web handlers trim explicitly where `web.tsx` does.
- Data: `DATA_DIR` (default `./data`) → `DATA_DIR/wangku.sqlite` (WAL) and `DATA_DIR/uploads/`. `CACHE_STORE=memory`, `QUEUE_CONNECTION=sync`.
- English codebase; UI markup/classes copied from `backend/src/views/*` so `design/` stays the source of truth; Galaxy `w-*` tokens only; light + dark checked.
- Docker Compose (Fariz): every Go/Node/Laravel CLI command runs as `docker compose run --rm app <cmd>` from `backend-go/` (export `HOST_UID=$(id -u) HOST_GID=$(id -g)` first); nothing is installed on the host.
- TDD; `docker compose run --rm app go test -count=1 ./...` green, `go vet ./...` and `gofmt -l .` clean before every commit; small imperative commits, no AI attribution; never `git push` without Fariz's approval.

## Review Focus

1. **`updated_at` round-trip** — client values without ms (`…:00Z`) or with 6 digits are echoed exactly in pull; LWW compares them as strings like Bun. Test: Task 6, `TestPullEchoesClientUpdatedAtVerbatim`.
2. **Large and Indonesian values** — amounts above 2^31 (`3000000000`) and `Kopi Susu Gula Aren — 2×` survive JSON → SQLite → JSON. Test: Task 5, `TestBigAmountAndUnicodeRoundTrip`.
3. **Explicit `null` from the APK** — every optional field sent as `null` is accepted on push/POST and returned as `null` (not omitted, not `""`). Test: Task 5, `TestExplicitNullsAcceptedAndEchoed`.
4. **Token and session revocation** — expired tokens, deactivated users, changed or reset passwords lose access on the next request, web and API. Tests: Task R2, Task 12.
5. **Contract drift** — the golden replay (Task 8) fails on any key/null/type/status/message difference from Bun.

---

## File map (`backend-go/`)

```
main.go, bootstrap/app.go        options: sqlite driver, routes, middleware, auth.Session, services
routes/web.go, api.go, bare.go   route tables
models/                          user.go users.go(auth.ModelUsers) api_token.go category.go transaction.go item.go photo.go setting.go
clock/clock.go                   ISO(ctx) string, IsISOZ(s) bool
apitokens/apitokens.go           Issue, User (guard), Revoke*, UserOrSession (photo guard)
apierr/apierr.go                 JSON(status, msg) → {"error": msg}; Render (401 shape), MalformedBody
transactions/, categories/       services (upsert LWW, soft delete, list, summary, changedSince; categories)
scan/                            service, ai.go (Extractor + NineRouter), rupiah.go
uploads/                         upload dir, photo store/read
handlers/api/...                 auth, transactions, categories, dompet, sync, scan
handlers/web/...                 login, home, trx, scan, rekap, unduh
handlers/admin/...               dashboard, users, kategori, settings, apk
resources/views/                 layout.html + pages (ported from backend/src/views/*.tsx)
resources/css/styles.css, tailwind.config.js, public/
database/migrations/             schema-builder migrations, one per table + session.CreateTable
database/factories/              User, Category, Transaction factories
database/seeders/                admin bootstrap + seed categories (= seed.ts)
services/services.go             Services{AI scan.Extractor; UploadDir string}
tests/tests.go, tests/feature/*  feature tests; testdata/contract/*.json golden API responses
docker/Dockerfile, compose.yaml, compose.prod.yaml
```

---

### Task 1: Toolchain, scaffold, capability gate — ✅ done (11b6c64)
### Task 2: Schema migration, models, clock — ✅ done (61fdc07), schema/models superseded by R1
### Task 3: Passwords, sessions, guards, seeding — ✅ done (fd3b741, 3a5655b), auth superseded by R2
### Task 4: API auth — ✅ done (fca4962, c6f825b), handlers reworked in R2

`clock`, `apierr`, the removal of `TrimStrings`/`ConvertEmptyStrings`, the Docker setup and the API auth tests' expectations survive. Gate tests that exist only to prove Bun compatibility are rewritten or deleted in R1/R2.

### Task R1: Native schema, models, factories

**Files:** replace `database/migrations/0001_wangku_schema.{go,sql}` with schema-builder migrations; `models/*.go`; `database/factories/*.go`; delete `tests/fixtures/` (bun-schema.sql, `BunDB*`), the `../backend/src/db` mount in `compose.yaml`, Bun-schema tests in `tests/feature/db_test.go`/`gate_test.go`; `.env.example` (`SESSION_DRIVER=database`).

**Interfaces:**
- Migrations (in order, `migrations.All`): `users` (`id` UUID string PK, `username` unique, `password`, `remember_token` nullable, `role` string `admin|user`, `active` boolean default true, timestamps), `sessions` (framework table — with UUID user ids per `session.md`: `schema.Create` with `table.UUID("user_id")`), `api_tokens` (`id` UUID, `user_id` FK users cascade, `token_hash` char(64) unique, `last_used_at` nullable, `expires_at`, timestamps), `categories` (`id` UUID, `user_id` nullable FK, `arah` `in|out`, `nama`, `icon` nullable, timestamps, unique(`user_id`,`arah`,`nama`)), `photos` (`id` UUID, `user_id` FK, `filename`, `temp` boolean default true, timestamps), `transactions` (`id` string PK = client UUID, `user_id` FK, `arah`, `tanggal` string `YYYY-MM-DD`, `amount` bigInteger, `title`/`pihak`/`dompet`/`catatan` nullable strings, `kategori_id` nullable FK, `photo` nullable FK photos, `source` `manual|scan`, `deleted` boolean default false, `created_at`/`updated_at` **string** columns; indexes (`user_id`,`tanggal`) and (`user_id`,`updated_at`)), `items` (`id` UUID, `transaction_id` FK cascade, `nama`, `qty` double default 1, `unit_price` bigInteger default 0, `line_total` nullable bigInteger, `sort` integer default 0), `settings` (`key` string PK, `value` text). Column set comes from `backend/src/db/schema.sql` — read it, keep every column the services use, only types/keys become native.
- Models: `string` keys tagged `db:",uuid"` where the server creates the row; `time.Time` timestamps; `Transaction.CreatedAt/UpdatedAt string` (documented exception); `User` implements `auth.Authenticatable` (`Password` / `RememberToken` with `json:"-"`); `Setting` per Laravel Go's non-`id` key rules (Task 2 note: ORM requires an `ID` field).
- Factories: `factories.User` (password `password`, active, role user), `factories.Admin`, `factories.Category`, `factories.Transaction`.

- [ ] **Step 1: Failing tests:** `TestFreshMigrateCreatesWangkuTables` (all tables + unique/indexes via `PRAGMA`), `TestTransactionTimestampsStoredVerbatim` (`"2026-01-01T00:00:00Z"` and `"…00.123456Z"` survive create → find), `TestBigAmountColumn` (3000000000), `TestFactoriesCreateValidRows`; keep `clock` tests and WAL test.
- [ ] **Step 2: Run** → FAIL. **Step 3: Implement**, delete Bun fixtures/mount. **Step 4: Run** full suite → PASS (tests from T3/T4 that depend on removed pieces may be skipped with `t.Skip("rewritten in R2")` only if R2 rewrites them — list each in the report).
- [ ] **Step 5: Commit** `refactor(go): native schema-builder migrations, models, factories`

### Task R2: Native auth — bcrypt, session login, API tokens

**Files:** delete `passwords/`, `sessions/`; create `apitokens/apitokens.go`, `models/users.go`; rewrite `handlers/api/auth/auth.go`, `database/seeders/seeders.go`, `bootstrap/app.go` (drop `EncryptCookies` override; add `m.Web.Append(auth.Session[models.User]{Username: "username"})`, `Users: []laravel.UserProvider{laravel.Users[models.User](models.Users{})}`), `.env.example` (`SESSION_LIFETIME=43200`, `SESSION_COOKIE=wangku_session`); tests `tests/feature/auth_test.go`, `api_auth_test.go`.

**Interfaces:**
- `models.Users` embeds `auth.ModelUsers[User]`; `Find`/`FindForLogin` only return `active` users.
- `apitokens.Issue(ctx, user *models.User) (plain string, err error)` — 32 random bytes, hex/base64url plain token; stores SHA-256 hex + `expires_at = date.Now + 180 days`.
- `apitokens.User(r *web.Request) (*models.User, error)` — guard for `auth.Via`; bearer → hash → unexpired token → active user; updates `last_used_at` at most once per hour.
- `apitokens.RevokeAll(ctx, userID string)`, `apitokens.RevokeOthers(ctx, userID, keepPlain string)`, `apitokens.Current(r) string` (plain token of this request).
- `POST /api/auth/login`: same body/response/messages as Bun (`401 {"error":"invalid"}` for bad shape, unknown user, inactive user, wrong password); password checked with `auth.Validate[models.User]` (or `hash.Check`) — no session is started on `/api`.
- `POST /api/auth/change-password` behind `auth.Via(apitokens.User)`: Bun's messages; on success `hash.Make` + update + `apitokens.RevokeOthers`, 204.
- Seeder `seeders.Bootstrap`: admin with random 8-hex password printed once (bcrypt), seed categories from `seed.ts`; idempotent.

- [ ] **Step 1: Failing tests:** `TestLoginIssuesTokenThatAuthenticates`, `TestTokenStoredHashedOnly` (DB has no plain token), `TestExpiredTokenRejected` (`client.Travel(181 days)`), `TestInactiveUserTokenRejected`, `TestChangePasswordRevokesOtherTokensKeepsCurrent`, `TestWebSessionLoginAndInactiveUserLoggedOut` (route behind `auth.Authenticate` in a test router or via `/login` once T9 exists — here use a minimal `GET /me-web` test route), port all `api_auth_test.go` cases (status + raw body), keep `TestCredentialsAreNotTrimmed`, `TestInputIsNotTrimmedOrNulled`, `TestMalformedBodies`; seeder tests ported to bcrypt.
- [ ] **Step 2: Run** → FAIL. **Step 3: Implement.** **Step 4: Run** full suite → PASS; no `t.Skip` left from R1.
- [ ] **Step 5: Commit** `refactor(go): native bcrypt + session auth, hashed API tokens`

### Task 5: Transactions, categories, dompet API

**Files:** `transactions/service.go`, `categories/service.go`, `handlers/api/transactions/*.go`, `handlers/api/categories/*.go`, `handlers/api/dompet/dompet.go`, tests `transactions/service_test.go`, `categories/service_test.go`, `tests/feature/api_tx_test.go`

**Interfaces:**
- `transactions.Upsert(ctx, userID string, in Input) (Result, error)` — `"applied" | "stale"` as Bun `upsertTx`; LWW by string compare of `updated_at`, server wins on tie, newer upsert resurrects deleted; items replaced wholesale.
- `transactions.Get`, `ListByMonth(ctx, userID, month)`, `MonthSummary`, `SoftDelete(ctx, userID, id, updatedAt)`, `ChangedSince(ctx, userID, since, limit)`, `ListDompet(ctx, userID)`.
- `transactions.JSON` — `json` tags reproduce Bun's transaction object exactly (nested `items`, every key present, booleans/ints exactly as Bun emits them — internal `bool` columns are converted if Bun emits `0/1`).
- `categories.List(ctx, userID, arah *string)`, `CreateForUser` (duplicate → Bun's error), `RenameGlobal`. Category JSON = Bun's (timestamps via `clock.ISO` if emitted).
- Routes under `auth.Via(apitokens.User)`: `GET/POST /api/transactions`, `GET/DELETE /api/transactions/{id}`, `GET/POST /api/categories`, `GET /api/dompet`. `month` default from `date.Now(r)`. Add each endpoint's malformed-body mapping to `apierr.MalformedBody` (or replace that mechanism with a per-handler bind helper — reviewer's earlier note: string/path keyed mapping is fragile).

- [ ] **Step 1: Failing tests:** port `transactions.test.ts`, `categories.test.ts`, `api.tx.test.ts`, tx/category cases of `fixes.test.ts`; `TestBigAmountAndUnicodeRoundTrip`, `TestExplicitNullsAcceptedAndEchoed`.
- [ ] **Step 2–4:** FAIL → implement (models/query builder; raw `db` only for aggregates) → PASS.
- [ ] **Step 5: Commit** `feat(go): transactions, categories, dompet API`

### Task 6: Sync push/pull

**Files:** `handlers/api/sync/sync.go`, test `tests/feature/api_sync_test.go`

**Interfaces:** `GET /api/sync/pull?since=&limit=` → `{"transactions": [...], "serverTime"}` (defaults/caps from Bun); `POST /api/sync/push` `{"ops": [...]}` (≤ 500 else 400) → `{"results": [{"id","status"}], "serverTime"}`; per-op failure → `"error"`, others applied.

- [ ] **Step 1: Failing tests:** port `api.sync.test.ts` + sync cases of `fixes.test.ts`; `TestPullEchoesClientUpdatedAtVerbatim`.
- [ ] **Step 2–4:** FAIL → implement → PASS. **Step 5: Commit** `feat(go): sync push/pull with LWW + tombstones`

### Task 7: Photos, uploads, scan

**Files:** `uploads/uploads.go`, `scan/{service,ai,rupiah}.go`, `services/services.go`, `handlers/api/scan/scan.go`, `handlers/photos/photos.go`, routes, tests `scan/*_test.go`, `tests/feature/api_scan_test.go`, `tests/feature/photos_test.go`

**Interfaces:**
- `scan.Extractor` interface; `scan.NineRouter` (settings `ai_base_url`, `ai_api_key`, `ai_model`, 25 s timeout, `SCAN_PROMPT` verbatim from `backend/src/ai/nine-router.ts`, same fence-stripping/JSON-slice parsing). Tests swap `services.Services.AI` for a fake.
- `scan.ParseRupiah(s) (int64, bool)` = `lib/rupiah.ts`.
- `scan.Run(...)`; rate limit `rate.Attempt(r, "scan:"+userID, rate.PerHour(20))` with Bun's own 429 body.
- `POST /api/scan` (multipart `photo`, ≤ 10 MB) behind the API guard. `GET /photo/{id}`: **bearer or web login** — on the `web` route group (so `auth.Session` has run), guarded by `auth.Via(apitokens.UserOrSession)` which returns the bearer user when a bearer header is present, else `r.User[models.User]()`; verify this order against the installed docs and prove both paths + guest 401/redirect in tests. `GET /healthz` (Bun body). `os.MkdirAll(DATA_DIR/uploads)` at boot.

- [ ] **Step 1: Failing tests:** port `scan.test.ts`, `api.scan.test.ts`, `rupiah.test.ts`, photo cases of `fixes.test.ts`; `TestScanRateLimit21stIs429` with `client.Travel(time.Hour)` reset.
- [ ] **Step 2–4:** FAIL → implement → PASS. **Step 5: Commit** `feat(go): receipt scan via 9Router, photos, uploads`

### Task 8: Golden API contract (replaces the parity harness)

**Files:** `scripts/record-contract.sh` (runs the Bun server in an `oven/bun` container on a temp DATA_DIR, drives the scenario with curl, writes `tests/feature/testdata/contract/NN-name.json` = `{request, status, body}`), `tests/feature/contract_test.go`, `tests/feature/contract_normalize.go`

- Scenario: login ok/bad/inactive, change-password ok/wrong/short, categories list/create/duplicate, transaction POST with nulls/items/big amount, GET, list month, DELETE, push 3 ops (applied/stale/error), pull since, push 501 ops, unauthorized calls, malformed bodies, scan with AI not configured, `/healthz`.
- Normalise: generated IDs, tokens and server timestamps → placeholders by position; everything else (keys, key order irrelevant, `null` presence, JSON types, status, error strings) must match.
- The Go test replays the same requests against `tests.New(t)` and compares. Recording runs once now (Bun still exists) and the golden files are committed; the Go test never needs Bun.

- [ ] **Step 1:** Write recorder + scenario, record goldens. **Step 2:** Write replay test → any diff is a bug in the Go code: fix in the owning package with a regression test there. **Step 3:** PASS.
- [ ] **Step 4: Commit** `test(go): golden API contract recorded from Bun`

### Task 9: Web shell — layout, statics, login/logout

**Files:** `resources/views/{layout,login,landing}.html`, `resources/css/styles.css` + `tailwind.config.js` (copied, content globs → `resources/views/**/*.html`), `public/htmx.min.js`, `public/lucide.min.js`, `handlers/web/login/*.go`, `routes/web.go`, `package.json` (`css` script), tests `tests/feature/web_auth_test.go`, `tests/feature/statics_test.go`

**Interfaces:**
- Layout = `backend/src/views/layout.tsx` in `html/template` (theme boot script reading `localStorage("w-theme")`, ledger rail desktop / bottom nav mobile, motion classes); every form gets the CSRF field; htmx sends the CSRF header via `hx-headers` on `<body>`.
- `GET /login` named `login` behind `auth.RedirectIfAuthenticated`; `POST /login`: trim username, `auth.Validate` (inactive excluded by `models.Users`), `auth.Login(r, user, false)`, redirect `/`; failure re-renders Bun's error copy. `POST /logout` → `auth.Logout`. Protected pages behind `auth.Authenticate` (guest → `/login`). Login throttled per `authentication.md` (improvement; Bun had none — keep the copy).

- [ ] **Step 1: Failing tests:** port `web.auth.test.ts`, `statics.test.ts` (anonymous `GET /app.css` → 200, never redirected).
- [ ] **Step 2–4:** FAIL → implement; `npm run css` builds `public/app.css` → PASS.
- [ ] **Step 5: Visual check** light + dark, mobile and desktop width, side by side with the Bun server.
- [ ] **Step 6: Commit** `feat(go): web layout, statics, login/logout`

### Task 10: Web — home, transaction form, delete

**Files:** `resources/views/{home,form}.html`, `handlers/web/home/home.go`, `handlers/web/trx/*.go`, tests `tests/feature/web_home_test.go`, `tests/feature/web_form_test.go`

**Interfaces:** `GET /`, `GET /baru`, `POST /trx`, `GET /trx/{id}/edit`, `POST /trx/{id}`, `POST /trx/{id}/delete`; reuse `transactions.*`/`categories.*`; template funcs `tanggalLabel` (`Kam, 5 Nov 2026`) and `rupiah` (`Rp 25.000`). Web-created transactions get `created_at`/`updated_at` from `clock.ISO`.

- [ ] **Step 1: Failing tests:** port `web.home.test.ts`, `web.form.test.ts`, web cases of `fixes.test.ts`.
- [ ] **Step 2–4:** FAIL → implement → PASS. **Step 5:** visual check light + dark.
- [ ] **Step 6: Commit** `feat(go): web home + transaction form`

### Task 11: Web — scan + recap

**Files:** `resources/views/{scan,rekap}.html`, `handlers/web/scan/scan.go`, `handlers/web/rekap/rekap.go`, test `tests/feature/web_scanrekap_test.go`

**Interfaces:** `GET /scan`, `POST /scan-upload` (htmx partial via `web.View(...).Fragment(...)`), `GET /rekap?month=`; reuse `scan.Run`; category bars + trend chart markup from `rekap.tsx`.

- [ ] **Step 1: Failing tests:** port `web.scanrekap.test.ts`. **Step 2–4:** FAIL → implement → PASS. **Step 5:** visual check.
- [ ] **Step 6: Commit** `feat(go): web scan + recap`

### Task 12: Admin + APK download

**Files:** `resources/views/admin/*.html`, `resources/views/unduh.html`, `handlers/admin/{dashboard,users,kategori,settings,apk}/*.go`, `handlers/web/unduh/unduh.go`, `models/policies` or abilities per `authorization.md`, test `tests/feature/admin_test.go`

**Interfaces:** `/admin` group behind `auth.Authenticate` + an admin ability/middleware (role `admin`, else 403 — never applied outside `/admin`); create user (bcrypt), reset password (`hash.Make` + update → framework invalidates their web sessions; `apitokens.RevokeAll`), deactivate (`apitokens.RevokeAll`; web session dropped by `models.Users`); `GET /unduh` (login), `GET /unduh/apk` (public, as in Bun) serving `DATA_DIR/uploads/<apk_filename>` via `web.Download`.

- [ ] **Step 1: Failing tests:** port `admin.test.ts`; `TestResetPasswordLogsUserOutEverywhere`, `TestDeactivateRevokesTokens`. **Step 2–4:** FAIL → implement → PASS. **Step 5:** visual check.
- [ ] **Step 6: Commit** `feat(go): admin + APK download`

### Task 13: Memory, deploy, docs

**Files:** `compose.prod.yaml`, `docker/Dockerfile` (`prod` stage + entrypoint), `scripts/backup.sh`, `backend-go/README.md`, root `README.md`, `CLAUDE.md` (backend working rules for Go + Docker), `design/06-web.md` (JSX → `html/template` mapping), gate notes

- [ ] **Step 1:** Measure prod image: `scripts/rss.sh` (200 `GET /login`) and 20 `POST /api/auth/login`; record RSS + image size; if > 50 MB try `GOMEMLIMIT`/`GOGC`; record final numbers.
- [ ] **Step 2:** `compose.prod.yaml`: `APP_ENV=production`, `APP_URL`, `DATA_DIR=/data` volume, `restart: unless-stopped`, healthcheck `/healthz`, non-root user writing the volume; entrypoint runs `migrate` then `db:seed` (idempotent) before serving; `HOST_UID/HOST_GID` documented.
- [ ] **Step 3:** Update the docs listed above; full suite green.
- [ ] **Step 4: Commit** `docs(go): deploy, memory numbers, working rules`

### Task 14: Retire Bun (with Fariz)

- [ ] **Step 1:** Fariz smoke-tests the real APK (emulator/device) against `docker compose up` of the Go server: login, pull, push, scan, photo; web light + dark.
- [ ] **Step 2:** After Fariz confirms: `git rm -r backend`, `git mv backend-go backend`, remove `scripts/record-contract.sh`'s Bun dependency note (goldens stay), fix paths in docs/scripts; full suite green from `backend/`.
- [ ] **Step 3: Commit** `chore: Laravel Go backend replaces Bun`
