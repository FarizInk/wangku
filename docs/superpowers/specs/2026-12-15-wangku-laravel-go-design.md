# Wangku backend → Laravel Go — design

Date: 2026-12-15 · Status: approved 2026-12-15 · **Revised 2026-12-16**
(fresh start, see "Revision")

## Revision 2026-12-16 — fresh start

Fariz: Wangku is **not deployed anywhere** yet; it only runs here in
development. There is no production database, no logged-in user and no
installed base to migrate — "full fresh, change and improve anything".
Decisions taken with Fariz on 2026-12-16:

- **The Android JSON API keeps its exact shape** (routes, field names,
  status codes, error bodies, timestamp format, bearer token): the APK and its
  Kotlin tests stay unchanged. Everything *behind* the API is free.
- **Internals go native Laravel Go**: built-in session auth for the web,
  bcrypt via `hash`, schema-builder migrations, idiomatic models. The
  Bun-compatibility layer from Tasks 1–4 (own `sessions` table, argon2id,
  raw `schema.sql`, Bun DB fixtures) is replaced.
- The Bun-vs-Go **parity harness is dropped**; the API contract is pinned by
  golden JSON recorded once from Bun. The "cutover" becomes "retire Bun".

Everything below describes the revised design.

## Intent

Rewrite the Wangku backend (today: Bun + Hono + hono/jsx + htmx + SQLite,
~3,000 lines, 102 tests) on **Laravel Go** (Laravel's full-stack framework
for Go; pinned `go.laravel.com v0.3.0`), and replace the Bun backend
completely.

**Why:** Fariz wants a lighter server — and wants to learn Laravel Go
through a real project (as Android taught Kotlin). Both reasons count: the
framework choice is fixed even if the memory target is missed. Because the
codebase is also a learning project, idiomatic Laravel Go wins over
compatibility tricks wherever the API contract allows.

Measured: Bun ~140 MB RSS after 200 `GET /login`; the Laravel Go prod
image ~8.3 MiB in the Task 1 gate.

## Goals

1. Full functional parity with the current backend: REST API for Android,
   web app (htmx), admin, receipt scan via 9Router, photo storage, APK
   download, sync.
2. **The Android APK keeps working unchanged** — no client rebuild, Kotlin
   tests untouched.
3. Idiomatic Laravel Go inside: framework auth, hashing, migrations, models,
   validation, test helpers.
4. Deploys via Docker Compose as one small image.
5. Memory: ≤ 50 MB RSS under the 200 × `GET /login` measurement (target,
   not gate).
6. Test coverage at least equivalent to the current 102 tests.

## Non-goals

- No new features, no UI redesign, no copy changes.
- No Android changes.
- No data migration from Bun (there is no data to migrate).
- No Inertia/React/Vue — the web stays server-rendered + htmx.
- No Postgres/MySQL; SQLite stays.

## Anti-goals (failure even if it "works")

- Android sync silently diverges (wrong `updated_at` format, missing `null`
  keys, different status codes) — LWW compares `updated_at` as strings, so a
  format drift corrupts sync without any error.
- The web UI drifts from `design/` (Galaxy tokens, motion, ≥ 44px targets).
- Compatibility shims kept "just in case" where a native feature exists.
- Memory doesn't actually drop meaningfully.

## Constraints

- **Laravel Go is pre-1.0 beta**; pin the exact version in `go.mod`. The
  framework's docs ship in the module (`go.laravel.com@<ver>/docs`); never
  guess the API from Laravel PHP.
- Toolchain: nothing on the host — Go, Node (Tailwind) and the Laravel CLI
  live in the Docker images. **Docker Compose for dev and prod** (Fariz).
- **API contract** (the Bun code under `backend/src/routes` + `services` is
  the source of truth for it):
  - Indonesian field names: `nama`, `arah`, `tanggal`, `pihak`, `dompet`,
    `kategori_id`, `catatan`, `metode_bayar`, `serverTime`…
  - Timestamps the server emits look exactly like JS `toISOString()`:
    `YYYY-MM-DDTHH:mm:ss.sssZ`. Client-sent transaction `updated_at` /
    `created_at` are stored and echoed **byte-for-byte**; LWW compares them
    as strings, server wins on tie. Non-ISO-Z `updated_at` is rejected.
  - Every nullable field is present as `null` in responses; explicit `null`
    in requests is accepted.
  - Same status codes, same `{"error": "<message>"}` bodies, same English
    messages, guest → `401 {"error":"unauthorized"}`.
  - Login response `{"token", "user": {"id","username","role"}}`; the token
    is an opaque string the APK sends as `Authorization: Bearer`. IDs in JSON
    are strings.
  - Routes: `/api/auth/login`, `/api/auth/change-password`,
    `/api/transactions` (GET/POST), `/api/transactions/:id` (GET/DELETE),
    `/api/categories` (GET/POST), `/api/dompet`, `/api/sync/pull`,
    `/api/sync/push`, `/api/scan`, `/photo/:id` (bearer **or** web login),
    `/healthz`.
- Web routes and copy stay as today: `/`, `/login`, `/logout`, `/baru`,
  `/trx`, `/trx/:id`, `/trx/:id/edit`, `/trx/:id/delete`, `/scan`,
  `/scan-upload`, `/rekap`, `/unduh`, `/unduh/apk`; admin `/admin`,
  `/admin/users*`, `/admin/kategori*`, `/admin/settings`, `/admin/apk`.
- Data layout: `DATA_DIR/wangku.sqlite` (WAL), `DATA_DIR/uploads/`.
- Behaviour to keep: scan rate limit 20/hour/user; 9Router call with 25 s
  timeout and the exact `SCAN_PROMPT`; LWW + tombstones + upsert-newer
  resurrects deleted; secure cookies in production; deactivated users lose
  access immediately (web and API).
- Project rules from `CLAUDE.md` still apply: English codebase, `design/` is
  the source of truth for UI, Galaxy `w-*` tokens only, TDD, small commits.

## Approaches considered

| | Approach | Trade-off |
|---|---|---|
| **A** ✅ chosen | Full rewrite on Laravel Go, replace Bun entirely | Biggest job, beta framework — the only option that delivers one light process |
| B | Only the Android API on Laravel Go; web/admin stay on Bun | Two processes → more RAM |
| C | Throwaway spike first | Fariz chose to go straight to A |

## Decided

- **Approach A**, full replacement; reasons lightweight + learning (Fariz).
  Memory ≤ 50 MB is a target, not a gate.
- **Laravel Go is non-negotiable (Fariz, "garis keras").** No fallback to
  plain Go, another framework, or Bun. Missing features are written *inside*
  Laravel Go (middleware, guards, services); a true blocker goes to Fariz
  with Laravel Go-based options.
- **Web auth = Laravel Go built-in session auth** (Fariz chose "Laravel Go
  middleware"; with the fresh start that is now the framework's own):
  `auth.Session[models.User]{Username: "username"}`, `SESSION_DRIVER=database`
  (framework `sessions` table), `auth.Validate` + active check +
  `auth.Login`, `auth.Logout`, `auth.Authenticate` with a `login` route.
  Session lifetime 30 days (like Bun's cookie). Inactive users are excluded by
  a custom `auth.ModelUsers` type, so a deactivated user is logged out on
  their next request.
- **API auth = request guard over an `api_tokens` table** (the documented
  Laravel Go pattern for stateless clients): login creates a random token,
  stores only its SHA-256 hash with `expires_at` (+180 days), returns the
  plain token once. `auth.Via(apitokens.User)`; inactive users and expired
  tokens fail. Improvement over Bun: change-password revokes the user's other
  API tokens, an admin password reset or deactivation revokes all of them.
- **Passwords: bcrypt via `hash.Make` / `hash.Check`**; length ≤ bcrypt's
  limit enforced with `hash.Password` where validation runs.
- **Schema: Laravel Go schema-builder migrations**, one per table, designed
  for Wangku (not a copy of Bun's SQL). Keys: UUID v7 strings
  (`string` + `db:",uuid"`) for server-created rows; transactions keep the
  client-supplied UUID. Model timestamps are `time.Time` and
  framework-managed — **except** transaction `created_at`/`updated_at`, which
  are client-owned contract strings (TEXT, never reformatted). Any timestamp
  that appears in API JSON is formatted by one helper, `clock.ISO`.
- **API input is never trimmed or nulled** (global `TrimStrings` /
  `ConvertEmptyStrings` removed, Task 4); web handlers trim explicitly, as
  `web.tsx` does.
- Web stays **server-rendered `html/template` + htmx**, same markup and
  Tailwind classes, same `tailwind.config.js` and `styles.css`.
- **API contract pinned by golden files**: one scripted scenario is recorded
  once from the Bun server (in a container) into `testdata/contract/*.json`
  (status + body, generated IDs/timestamps normalised); the Go suite replays
  it and must match key sets, `null`s, types, status codes and error strings.
  No live dual-server harness.
- Injectable clock (`date.Now(r)` / `client.Travel`) and AI client
  (`services.Services`).
- Development in `backend-go/`; when everything is green, `backend/` is
  deleted and `backend-go/` renamed to `backend/`.

## Capability gate (Task 1 — done 2026-12-16)

Passed: SQLite with string keys, bearer and cookie guards, `null` keys +
ISO timestamps, `html/template` views + static files, `tests.New(t)` with
time travel; prod RSS ~8.3 MiB (Bun ~140 MB). Notes:
`docs/superpowers/notes/2026-12-15-laravel-go-gate.md`.

## Retiring Bun (replaces "Cutover")

1. All Go tests and the contract replay green; light + dark UI checked
   against the Bun server side by side.
2. Smoke test with the real APK (emulator or device) against the Go server
   in Docker: login, pull, push, scan, photo.
3. With Fariz: delete `backend/`, rename `backend-go/` → `backend/`, update
   `CLAUDE.md`, README and scripts.

## Left to the builder

- Package/folder layout inside `backend-go/`.
- Whether `public/` assets are embedded in the binary.
- Image layout, compose split, entrypoint (migrate + seed).
- Normalisation rules for the golden contract files.
