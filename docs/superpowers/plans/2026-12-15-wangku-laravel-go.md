# Wangku on Laravel Go — Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Replace the Bun + Hono backend with a Laravel Go application that serves the same API, web app and admin from the same SQLite database, without the Android APK noticing.

**Architecture:** A new Laravel Go app in `backend-go/` (module `app`), SQLite driver, server-rendered `html/template` views + htmx (no Inertia/React). Auth is Wangku's own: request guards (`auth.Via`) over the existing `sessions` table for both bearer tokens (`/api`) and the `wangku_session` cookie (web). Each feature is ported test-first from the Bun tests; a differential harness diffs Bun vs Go JSON before cutover.

**Tech Stack:** Go ≥ 1.27, `go.laravel.com` (pin exact version in `go.mod`), `go.laravel.com/db/sqlite`, `golang.org/x/crypto/argon2`, Tailwind v3 CLI (existing config), htmx + Lucide (vendored, existing `public/` files).

**Spec:** `docs/superpowers/specs/2026-12-15-wangku-laravel-go-design.md`

**Framework reference:** the framework's own docs ship in the module (`$(go env GOMODCACHE)/go.laravel.com@<ver>/docs/*.md`) and the app has `.agents/skills/writing-laravel-go-apps`. Per the app's `AGENTS.md`: **never guess Laravel Go APIs from Laravel PHP — read the installed docs.** Signatures below come from those docs (version current on 2026-12-15); if the pinned version differs, the installed docs win.

## Global Constraints

- Laravel Go only — no plain `net/http` router, no other framework, no fallback to Bun (Fariz, hard line). Hand-rolled code only where Laravel Go has no feature, and then as Laravel Go middleware/guards/services.
- The Bun code in `backend/src` is the source of truth for behaviour; every JSON field name, status code and `{"error": "<message>"}` body is copied from it verbatim.
- Field names stay Indonesian: `nama`, `arah`, `tanggal`, `pihak`, `dompet`, `kategori_id`, `catatan`, `metode_bayar`, `serverTime`…
- Timestamps the server generates: `YYYY-MM-DDTHH:mm:ss.sssZ` (UTC, exactly 3 ms digits) — one helper, `clock.ISO(ctx)`. Client-sent `updated_at` is stored **byte-for-byte as received** (accepted pattern: `^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}(\.\d+)?Z$`).
- All model timestamp fields are `string` (not `time.Time`) so the ORM never auto-fills or reformats them; always read the clock via `date.Now(r)`.
- Nullable columns are pointer fields; JSON always emits the key, with `null` when absent.
- No changes to existing tables. Only additive framework tables (e.g. migrations bookkeeping).
- Framework session ≠ Wangku session: `SESSION_DRIVER=cookie`, `SESSION_COOKIE=wangku_web` (used only for CSRF + flash). Wangku's `wangku_session` cookie is excluded from encryption (`middleware.EncryptCookies{Except: []string{"wangku_session"}}`) and keeps max-age 30 days; sessions rows last 180 days.
- Passwords: argon2id PHC strings, verified with the parameters inside each stored hash; new hashes use the same parameters Bun used (m=65536, t=2, p=1 — confirm by parsing an existing hash in Task 3).
- `CACHE_STORE=memory` (rate limiter state is in-memory, as today).
- Data: `DATA_DIR` (default `./data`) → `DATA_DIR/wangku.sqlite` (WAL) and `DATA_DIR/uploads/`.
- English codebase; UI markup/classes copied from `backend/src/views/*` so `design/` stays the source of truth; Galaxy `w-*` tokens only; light + dark checked.
- Docker Compose for dev and prod (Fariz): `backend-go/compose.yaml` (dev: source bind-mounted, `laravel dev`/`go run`, `./data` → `/data`), `backend-go/compose.prod.yaml` (built image, `DATA_DIR` volume, `restart: unless-stopped`). Every Go/Node/Laravel CLI command in this plan runs as `docker compose run --rm app <cmd>` from `backend-go/`; nothing is installed on the host.
- TDD; `docker compose run --rm app go test ./...` from `backend-go/` green before every commit; small imperative commits, no AI attribution; never `git push` without Fariz's approval.

## Review Focus

1. **Production DB opened by the new binary** — a DB created by the Bun `schema.sql` holding real rows must come through `laravel migrate` untouched (row counts, values, `PRAGMA table_info` identical). Test: Task 2, `TestMigrateKeepsExistingBunDatabase`.
2. **Already-logged-in users after cutover** — a browser holding the plaintext `wangku_session` cookie and an APK holding a bearer token from Bun must stay logged in. Test: Task 3, `TestPlainBunCookieStillAuthenticates`, `TestBunIssuedBearerTokenStillAuthenticates`.
3. **`updated_at` round-trip** — client values without ms (`…:00Z`) or with 6 digits must be echoed exactly in pull, and LWW must compare them as strings like Bun. Test: Task 6, `TestPullEchoesClientUpdatedAtVerbatim`.
4. **Large and Indonesian values** — amounts above 2^31 (e.g. `3000000000`) and strings like `Kopi Susu Gula Aren — 2×` survive JSON → SQLite → JSON. Test: Task 5, `TestBigAmountAndUnicodeRoundTrip`.
5. **Explicit `null` from the APK** — every optional field sent as `null` is accepted on push/POST and returned as `null` (not omitted, not `""`). Test: Task 5, `TestExplicitNullsAcceptedAndEchoed`.

---

## File map (`backend-go/`)

```
main.go, bootstrap/app.go        options: sqlite driver, routes, middleware, services
routes/web.go, api.go, bare.go   route tables (bare = /photo/{id}, /healthz, /unduh/apk)
models/                          user.go session.go category.go transaction.go item.go photo.go setting.go
clock/clock.go                   ISO(ctx) string, IsISOZ(s) bool
passwords/passwords.go           Verify(plain, phc) (bool, error), Hash(plain) (string, error)
sessions/sessions.go             Create, Find, Delete; guards Bearer, Cookie; cookie helpers
apierr/apierr.go                 JSON(status, msg) *web.Response  → {"error": msg}
transactions/                    service (upsert LWW, soft delete, list, summary, changedSince)
categories/                      service (list, create user category, rename global)
sync/                            handlers pull/push
scan/                            service, ai.go (Extractor interface + NineRouter), rupiah.go
uploads/                         upload dir, photo store/read
handlers/api/...                 auth, transactions, categories, dompet, scan
handlers/web/...                 login, home, trx, scan, rekap, unduh
handlers/admin/...               dashboard, users, kategori, settings, apk
resources/views/                 layout.html + pages (ported from backend/src/views/*.tsx)
resources/css/styles.css, tailwind.config.js, public/ (htmx, lucide, app.css build)
database/migrations/             0001_wangku_schema.go (= backend/src/db/schema.sql, IF NOT EXISTS)
database/seeders/                admin bootstrap + seed categories (= seed.ts)
services/services.go             Services{AI scan.Extractor; UploadDir string}
tests/tests.go, tests/feature/*  feature tests (ported), tests/fixtures/bun.sqlite builder
parity/                          differential harness (Task 8)
docker/Dockerfile, compose.yaml, compose.prod.yaml   dev + prod via Docker Compose
```

---

### Task 1: Toolchain, scaffold, capability gate

**Files:**
- Create: `backend-go/` via `laravel new backend-go --go`, then trim
- Create: `backend-go/tests/feature/gate_test.go`, `backend-go/scripts/rss.sh`
- Create: `docs/superpowers/notes/2026-12-15-laravel-go-gate.md` (results)

**Interfaces:**
- Produces: a booting app with `sqlite.Driver`, no Inertia/React/Vite, `tests.New(t)` helper; `scripts/rss.sh <port>` printing RSS in KB after 200 `GET /login`.

- [ ] **Step 1: Dev image.** `backend-go/docker/Dockerfile` with a `dev` stage: `golang:1.27` (or newer 1.27.x) + Node LTS + Laravel CLI (`curl -fsSL https://laravel.com/install.sh | sh`) + git; `backend-go/compose.yaml` service `app` (bind mount `.:/app`, `./data:/data`, `DATA_DIR=/data`, port `3000:3000`, Go module/build caches as named volumes). Verify `docker compose run --rm app go version` ≥ 1.27 and `laravel new --help` lists `--go`.
- [ ] **Step 2: Scaffold** `laravel new backend-go --go` inside a throwaway container with the repo root mounted (files owned by the host user), then add the Docker files from Step 1 into it. Replace `postgres.Driver` with `sqlite.Driver`; `DATABASE_URL=sqlite:` + absolute `DATA_DIR/wangku.sqlite`. Remove Inertia middleware, React pages, `resources/js`, Vite; delete the skeleton's `users`/`sessions`/`cache`/`jobs` migrations (they collide with Wangku tables). Set `.env`: `SESSION_DRIVER=cookie`, `SESSION_COOKIE=wangku_web`, `CACHE_STORE=memory`, `QUEUE_CONNECTION=sync`.
- [ ] **Step 3: Write gate tests** in `gate_test.go`, each against a temp copy of a DB built from `backend/src/db/schema.sql`:
  - `TestGateReadsBunSchemaWithStringKeysAndTimestamps` — a `models.Transaction` with `ID string`, `UpdatedAt string`, `Title *string` reads a row inserted by raw SQL and `model.Create` writes one; `updated_at` stored exactly `"2026-01-01T00:00:00Z"`; `PRAGMA table_info(transactions)` unchanged.
  - `TestGateBearerGuardFromSessionsTable` — route behind `auth.Via(guard)`; `client.WithToken(<sessions.id>).GetJSON(...)` → 200, unknown token → 401.
  - `TestGatePlainCookieGuard` — `client.WithCookie("wangku_session", <id>)` on a web route reads the raw value.
  - `TestGateNullKeysAndISO` — handler returns `{"title":null,"serverTime":"2026-12-15T01:02:03.004Z"}` after `client.Travel` to that instant; asserted on raw body.
  - `TestGateViewRendersAndStaticServed` — `web.View("gate", ...)` renders; `GET /app.css` 200.
- [ ] **Step 4: Run** `cd backend-go && docker compose run --rm app go test ./tests/feature -run Gate -v`. Expected: all PASS. If one cannot pass using Laravel Go features, **stop and report to Fariz** with Laravel Go-based options (no other framework).
- [ ] **Step 5: Measure** a `prod` stage image (multi-stage: build binary + `npm run css` → minimal runtime image) via `compose.prod.yaml`; `scripts/rss.sh` drives 200 requests and reads the container's memory from `docker stats --no-stream`; record the number. Not a gate unless it is ≥ Bun's ~140 MB (then stop and ask).
- [ ] **Step 6: Write the gate notes** (versions, RSS, any API differences from this plan) and commit:
  `git add backend-go docs/superpowers/notes && git commit -m "feat(go): Laravel Go scaffold + capability gate"`

### Task 2: Schema migration, models, clock

**Files:** `database/migrations/0001_wangku_schema.go`, `database/migrations/migrations.go`, `models/*.go`, `clock/clock.go`, `tests/fixtures/fixtures.go`, tests `tests/feature/db_test.go`, `clock/clock_test.go`

**Interfaces:**
- Produces: models `User{ID, Username, PasswordHash, Role, Active int, CreatedAt, UpdatedAt string}`, `Session{ID, UserID, CreatedAt, ExpiresAt string}`, `Category{ID string; UserID *string; Arah, Nama string; Icon *string; CreatedAt string}`, `Transaction{… all columns of schema.sql, nullable → pointers, Deleted int}`, `Item`, `Photo`, `Setting{Key, Value string}` (table names via `TableName()` where pluralisation differs: `items`, `photos`, `settings`).
- `clock.ISO(ctx context.Context) string` (`date.Now(ctx).UTC().Format("2006-01-02T15:04:05.000Z")`), `clock.IsISOZ(s string) bool` (regex from Global Constraints).
- `fixtures.BunDB(t) string` → path of a temp SQLite built with `backend/src/db/schema.sql` + sample rows.

- [ ] **Step 1: Failing tests:** `TestISOHasThreeMsDigits` (`ISO` at `…01.5s` → `"…01.500Z"`), `TestIsISOZ` (accepts `…00Z`, `…00.123Z`, `…00.123456Z`; rejects `…00+07:00`, `2026-01-01`), `TestMigrateFreshDBMatchesBunSchema` (table_info for all 7 tables equals Bun's), `TestMigrateKeepsExistingBunDatabase` (Review Focus 1), port `backend/tests/db.test.ts`.
- [ ] **Step 2: Run** tests → FAIL (undefined).
- [ ] **Step 3: Implement** migration as raw `schema.sql` statements executed in order (`IF NOT EXISTS` kept), models, clock.
- [ ] **Step 4: Run** tests → PASS.
- [ ] **Step 5: Commit** `feat(go): Wangku schema migration, models, ISO clock`

### Task 3: Passwords, sessions, guards, seeding

**Files:** `passwords/passwords.go`, `sessions/sessions.go`, `database/seeders/*.go`, `bootstrap/app.go` (EncryptCookies except), tests `passwords/passwords_test.go`, `tests/feature/auth_test.go`

**Interfaces:**
- `passwords.Verify(plain, phc string) (bool, error)`, `passwords.Hash(plain string) (string, error)` — `$argon2id$v=19$m=…,t=…,p=…$salt$hash`.
- `sessions.Create(ctx, userID string) (token string, err error)` (expires +180 days, `clock.ISO`), `sessions.Find(ctx, token string) (*models.User, error)` (active users, unexpired), `sessions.Delete(ctx, token string) error`.
- Guards: `sessions.Bearer(r *web.Request) (*models.User, error)`, `sessions.Cookie(r *web.Request) (*models.User, error)`; usage `auth.Via(sessions.Bearer)`, `auth.Via(sessions.Bearer).Or(sessions.Cookie)`.
- `sessions.SetCookie(resp *web.Response, r *web.Request, token string) *web.Response` (HttpOnly, SameSite Lax, Secure in production, max-age 30 days), `sessions.ClearCookie(...)`.
- Seeder `seeders.Bootstrap`: same behaviour as `backend/src/db/seed.ts` (admin with random 8-char password printed once; global categories).

- [ ] **Step 1: Failing tests:** `TestVerifiesHashMadeByBun` (fixture hash produced by `bun -e 'console.log(await Bun.password.hash("rahasia123",{algorithm:"argon2id"}))'`, committed as a constant), `TestHashRoundTrip`, `TestBunIssuedBearerTokenStillAuthenticates`, `TestPlainBunCookieStillAuthenticates` (Review Focus 2), `TestExpiredAndInactiveRejected`; port `backend/tests/auth.test.ts`.
- [ ] **Step 2: Run** → FAIL.
- [ ] **Step 3: Implement** with `golang.org/x/crypto/argon2.IDKey`, constant-time compare; guards query `sessions` joined to `users`.
- [ ] **Step 4: Run** → PASS.
- [ ] **Step 5: Commit** `feat(go): argon2id passwords, session tokens, bearer + cookie guards`

### Task 4: API auth

**Files:** `apierr/apierr.go`, `handlers/api/auth/auth.go`, `routes/api.go`, test `tests/feature/api_auth_test.go`

**Interfaces:**
- `apierr.JSON(status int, msg string) *web.Response` → `{"error": msg}`.
- Routes: `POST /api/auth/login` (public), `POST /api/auth/change-password` (behind `auth.Via(sessions.Bearer)`; guest → `401 {"error":"unauthorized"}`).
- API input: decode JSON body with the framework's binding, validate in the handler, and answer failures with `apierr.JSON` using Bun's exact messages (`"invalid"`, `"oldPassword/newPassword invalid (new must be ≥ 8 chars)"`, `"incorrect current password"`); never the framework's 422 shape on `/api`.

- [ ] **Step 1: Failing tests:** port `backend/tests/api.auth.test.ts` 1:1 (status + body asserted on raw JSON).
- [ ] **Step 2: Run** → FAIL. **Step 3: Implement.** **Step 4: Run** → PASS.
- [ ] **Step 5: Commit** `feat(go): API login + change-password`

### Task 5: Transactions, categories, dompet API

**Files:** `transactions/service.go`, `categories/service.go`, `handlers/api/transactions/*.go`, `handlers/api/categories/*.go`, `handlers/api/dompet/dompet.go`, tests `transactions/service_test.go`, `categories/service_test.go`, `tests/feature/api_tx_test.go`

**Interfaces:**
- `transactions.Upsert(ctx, userID string, in Input) (Result, error)` — `Result` is `"applied" | "stale"` as in Bun `upsertTx`; LWW by string compare of `updated_at`, server wins on tie, newer upsert resurrects deleted; items replaced wholesale.
- `transactions.Get(ctx, userID, id string) (*JSON, error)`, `transactions.ListByMonth(ctx, userID, month string) ([]JSON, error)`, `transactions.MonthSummary(ctx, userID, month string) (Summary, error)`, `transactions.SoftDelete(ctx, userID, id, updatedAt string) (Result, error)`, `transactions.ChangedSince(ctx, userID, since string, limit int) ([]JSON, error)`.
- `transactions.JSON` — struct whose `json` tags reproduce Bun's transaction object exactly (incl. nested `items`, every key present).
- `categories.List(ctx, userID string, arah *string)`, `categories.CreateForUser(ctx, userID string, in NewCategory) (models.Category, error)` (duplicate → Bun's error), `categories.RenameGlobal(ctx, id, nama string) error`, `transactions.ListDompet(ctx, userID string) ([]string, error)`.
- Routes under `auth.Via(sessions.Bearer)`: `GET/POST /api/transactions`, `GET/DELETE /api/transactions/{id}`, `GET/POST /api/categories`, `GET /api/dompet`. `month` default = current month from `date.Now(r)`.

- [ ] **Step 1: Failing tests:** port `transactions.test.ts`, `categories.test.ts`, `api.tx.test.ts`, and the transaction/category cases of `fixes.test.ts`; add `TestBigAmountAndUnicodeRoundTrip` (Review Focus 4) and `TestExplicitNullsAcceptedAndEchoed` (Review Focus 5: POST with every optional field `null` → 200, GET body has each key with `null`).
- [ ] **Step 2: Run** → FAIL. **Step 3: Implement** (model queries; raw `db` queries for summary aggregates). **Step 4: Run** → PASS.
- [ ] **Step 5: Commit** `feat(go): transactions, categories, dompet API`

### Task 6: Sync push/pull

**Files:** `handlers/api/sync/sync.go`, test `tests/feature/api_sync_test.go`

**Interfaces:**
- `GET /api/sync/pull?since=&limit=` → `{"transactions": [...], "serverTime": clock.ISO}` (defaults/caps copied from Bun).
- `POST /api/sync/push` `{"ops": [...]}` (≤ 500 else 400) → `{"results": [{"id","status"}], "serverTime"}`; per-op failure → `"error"` status, others still applied.

- [ ] **Step 1: Failing tests:** port `api.sync.test.ts` + sync cases of `fixes.test.ts`; add `TestPullEchoesClientUpdatedAtVerbatim` (Review Focus 3: push `…:00Z` and `…:00.123456Z`, pull returns them byte-equal; a later push with `…:00.5Z` vs stored `…:00.123456Z` decides by string compare exactly like Bun).
- [ ] **Step 2: Run** → FAIL. **Step 3: Implement.** **Step 4: Run** → PASS.
- [ ] **Step 5: Commit** `feat(go): sync push/pull with LWW + tombstones`

### Task 7: Photos, uploads, scan

**Files:** `uploads/uploads.go`, `scan/service.go`, `scan/ai.go`, `scan/rupiah.go`, `services/services.go`, `handlers/api/scan/scan.go`, `handlers/photos/photos.go`, `routes/bare.go`, tests `scan/*_test.go`, `tests/feature/api_scan_test.go`, `tests/feature/photos_test.go`

**Interfaces:**
- `scan.Extractor interface { Extract(ctx context.Context, photo []byte, mime string) (*RawReceipt, error) }`; `scan.NineRouter{}` implements it with settings `ai_base_url`, `ai_api_key`, `ai_model`, 25 s timeout, `SCAN_PROMPT` copied verbatim from `backend/src/ai/nine-router.ts`, same fence-stripping/JSON-slice parsing.
- `services.Services{AI scan.Extractor; UploadDir string}`; tests replace `services.From(client.Context()).AI` with a fake.
- `scan.ParseRupiah(s string) (int64, bool)` = `backend/src/lib/rupiah.ts` behaviour.
- `scan.Run(ctx, userID string, photo []byte, mime string) (Prefill, error)`; rate limit via `rate.Attempt(r, "scan:"+userID, rate.PerHour(20))`, but the 429 body is Bun's own (copy from `api.scan.ts`/`scan.ts`), not the framework's.
- `POST /api/scan` (multipart field `photo`, ≤ 10 MB) behind bearer; `GET /photo/{id}` in `Bare` routes behind `auth.Via(sessions.Bearer).Or(sessions.Cookie)`; `GET /healthz` in `Bare` (same body as Bun).

- [ ] **Step 1: Failing tests:** port `scan.test.ts`, `api.scan.test.ts`, `rupiah.test.ts`, photo cases of `fixes.test.ts`; `TestScanRateLimit21stIn429` uses `client.Travel(time.Hour)` to show the window resets.
- [ ] **Step 2: Run** → FAIL. **Step 3: Implement.** **Step 4: Run** → PASS.
- [ ] **Step 5: Commit** `feat(go): receipt scan via 9Router, photos, uploads`

### Task 8: Differential parity harness (API)

**Files:** `parity/parity_test.go`, `parity/scenario.go`, `parity/normalize.go`

**Interfaces:**
- Build tag `parity`; `docker compose run --rm app go test -tags parity ./parity` starts Bun (`oven/bun` container on `../backend`, defined as a `parity` profile service in `compose.yaml`) and the Go app on two copies of `fixtures.BunDB` with ports from env, logs in on both, runs one scenario, diffs.
- Scenario: login (ok/bad), change-password, categories list/create/duplicate, transaction POST with nulls/items/big amount, GET, list month, DELETE, push 3 ops (applied/stale/error), pull since, push 501 ops, unauthorized calls, scan with AI disabled (null-config path).
- `normalize.go`: replace generated UUIDs and server timestamps with placeholders by position; everything else (keys, key presence, types, status codes, error strings) must be equal.

- [ ] **Step 1: Write the harness and scenario.** **Step 2: Run** `go test -tags parity ./parity -v` → any diff is a bug in Go code: fix it in the owning package with a regression test there, re-run until PASS.
- [ ] **Step 3: Commit** `test(go): Bun-vs-Go API parity harness`

### Task 9: Web shell — layout, statics, login/logout

**Files:** `resources/views/layout.html`, `resources/views/login.html`, `resources/views/landing.html`, `resources/css/styles.css` + `tailwind.config.js` (copied, content globs → `resources/views/**/*.html`), `public/htmx.min.js`, `public/lucide.min.js`, `handlers/web/login/*.go`, `routes/web.go`, `package.json` (`css` script), tests `tests/feature/web_auth_test.go`, `tests/feature/statics_test.go`

**Interfaces:**
- Layout = `backend/src/views/layout.tsx` translated to `html/template` (boot theme script reading `localStorage("w-theme")`, ledger rail desktop / bottom nav mobile, motion classes); every form gets `{{csrfField}}`, htmx requests send the CSRF header via `hx-headers` on `<body>`.
- Web auth middleware: `auth.Via(sessions.Cookie)` with guest redirect to `/login` (same as Bun `requireLogin`).
- `POST /login` sets `wangku_session` via `sessions.SetCookie`; `POST /logout` deletes the session row and cookie.

- [ ] **Step 1: Failing tests:** port `web.auth.test.ts`, `statics.test.ts` (anonymous `GET /app.css` → 200, never redirected — the Hono pitfall in CLAUDE.md).
- [ ] **Step 2: Run** → FAIL. **Step 3: Implement**; `npm run css` builds `public/app.css`. **Step 4: Run** → PASS.
- [ ] **Step 5: Visual check** light + dark at mobile and desktop width against the Bun server side by side.
- [ ] **Step 6: Commit** `feat(go): web layout, statics, login/logout`

### Task 10: Web — home, transaction form, delete

**Files:** `resources/views/home.html`, `resources/views/form.html`, `handlers/web/home/home.go`, `handlers/web/trx/*.go`, tests `tests/feature/web_home_test.go`, `tests/feature/web_form_test.go`

**Interfaces:** routes `GET /`, `GET /baru`, `POST /trx`, `GET /trx/{id}/edit`, `POST /trx/{id}`, `POST /trx/{id}/delete`; reuse `transactions.*` and `categories.*` from Task 5; Indonesian date label (`Kam, 5 Nov 2026`) and `Rp 25.000` formatting as template functions `tanggalLabel`, `rupiah` (ported from `lib/rupiah.ts` + views).

- [ ] **Step 1: Failing tests:** port `web.home.test.ts`, `web.form.test.ts`, web cases of `fixes.test.ts` (edit keeps photo, new category from form).
- [ ] **Step 2: Run** → FAIL. **Step 3: Implement.** **Step 4: Run** → PASS. **Step 5:** visual check light + dark.
- [ ] **Step 6: Commit** `feat(go): web home + transaction form`

### Task 11: Web — scan + recap

**Files:** `resources/views/scan.html`, `resources/views/rekap.html`, `handlers/web/scan/scan.go`, `handlers/web/rekap/rekap.go`, test `tests/feature/web_scanrekap_test.go`

**Interfaces:** `GET /scan`, `POST /scan-upload` (htmx partial via `web.View(...).Fragment(...)`), `GET /rekap?month=`; reuse `scan.Run`, category bars + trend chart markup from `rekap.tsx`.

- [ ] **Step 1: Failing tests:** port `web.scanrekap.test.ts`. **Step 2–4:** FAIL → implement → PASS. **Step 5:** visual check.
- [ ] **Step 6: Commit** `feat(go): web scan + recap`

### Task 12: Admin + APK download

**Files:** `resources/views/admin/*.html`, `resources/views/unduh.html`, `handlers/admin/{dashboard,users,kategori,settings,apk}/*.go`, `handlers/web/unduh/unduh.go`, test `tests/feature/admin_test.go`

**Interfaces:** admin routes scoped to `/admin` prefix group with middleware `admin.Only` (role `admin`, else 403 — never applied outside `/admin`); `GET /unduh` (login), `GET /unduh/apk` (Bare, public as in Bun) serving `DATA_DIR/uploads/<apk_filename>` via `web.Download`.

- [ ] **Step 1: Failing tests:** port `admin.test.ts`. **Step 2–4:** FAIL → implement → PASS. **Step 5:** visual check.
- [ ] **Step 6: Commit** `feat(go): admin + APK download`

### Task 13: Memory, deploy, docs

**Files:** `backend-go/compose.prod.yaml`, `backend-go/docker/Dockerfile` (`prod` stage), `scripts/backup.sh` (paths), `backend-go/README.md`, root `README.md`, `CLAUDE.md` (backend working rules → `cd backend-go && docker compose run --rm app go test ./...`, `docker compose up` for dev, CSS build), `design/06-web.md` (implementation mapping: JSX → `html/template`), notes file from Task 1

- [ ] **Step 1:** Prod image; `scripts/rss.sh` (200 `GET /login`) and separately 20 `POST /api/auth/login`, memory from `docker stats`; record both, plus image size. If > 50 MB, try `GOMEMLIMIT` / `GOGC` as compose env and re-measure; record final numbers (target, not gate).
- [ ] **Step 2:** `compose.prod.yaml`: `APP_ENV=production`, `DATA_DIR=/data` on a bind mount of the host data dir, `restart: unless-stopped`, healthcheck on `/healthz`, non-root user that can write the mounted data; backup script points at the same host data dir.
- [ ] **Step 3:** Update docs listed above; `go test ./...` and `go test -tags parity ./parity` green.
- [ ] **Step 4: Commit** `docs(go): deploy unit, memory numbers, working rules`

### Task 14: Cutover (with Fariz)

Production steps need Fariz present; nothing here runs unattended.

- [ ] **Step 1:** Fariz backs up production `DATA_DIR` (`scripts/backup.sh`).
- [ ] **Step 2:** Stop Bun; `docker compose -f compose.prod.yaml up -d` with the same data dir mounted and the same port.
- [ ] **Step 3:** Smoke from the real APK: already-logged-in app pulls, pushes, scans, opens a photo; web: existing browser session still logged in.
- [ ] **Step 4:** After Fariz confirms: `git rm -r backend`, `git mv backend-go backend`, fix paths in docs/scripts/parity (parity harness retired), `docker compose run --rm app go test ./...` from `backend/`.
- [ ] **Step 5: Commit** `chore: Laravel Go backend replaces Bun`
