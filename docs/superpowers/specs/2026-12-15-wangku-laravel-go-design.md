# Wangku backend → Laravel Go — design

Date: 2026-12-15 · Status: approved 2026-12-15

## Intent

Rewrite the Wangku backend (today: Bun + Hono + hono/jsx + htmx + SQLite,
~3,000 lines, 102 tests) on **Laravel Go** (Laravel's full-stack framework
for Go, beta v0.1.0, released 2026-12-02), and replace the Bun backend
completely.

**Why:** Fariz wants a lighter server — and wants to learn Laravel Go
through a real project (as Android taught Kotlin). Both reasons count: the
framework choice is fixed even if the memory target is missed.

Measured today: the Bun server sits at
**~140 MB RSS** after 200 requests to `/login` on an empty database. A Go
server ships as one binary and typically idles at a fraction of that. Wangku
runs on a small VPS for ≤ 20 users, so memory is the resource that matters.

## Goals

1. Full functional parity with the current backend: REST API for Android,
   web app (htmx), admin, receipt scan via 9Router, photo storage, APK
   download, sync.
2. **The installed Android APK keeps working unchanged** — no client rebuild.
3. The existing production SQLite database is opened as-is: no data
   migration, no logout of existing sessions, existing passwords still work.
4. Deploys as a single binary (plus `public/` assets if not embedded).
5. Memory: under the same 200-request `/login` measurement, RSS is
   **≤ 50 MB** (Bun baseline: ~140 MB). The measurement is 200 sequential
   `GET /login` on an empty DB, release build — the same thing measured on
   Bun (my call). Real `POST` logins are measured and reported separately:
   argon2id allocates ~64 MiB per check by design, so they spike temporarily
   on any stack; new/reset hashes keep the current argon2id parameters (my
   call — no security downgrade to win a benchmark).
6. Test coverage at least equivalent to the current 102 tests.

## Non-goals

- No new features, no UI redesign, no copy changes.
- No schema changes beyond additive bookkeeping tables the framework needs.
- No Android changes.
- No Inertia/React/Vue — the web stays server-rendered + htmx.
- No Postgres/MySQL; SQLite stays.

## Anti-goals (failure even if it "works")

- Android sync silently diverges (wrong `updated_at` format, missing `null`
  keys, different status codes) — LWW compares `updated_at` as strings, so a
  format drift corrupts sync without any error.
- Users get logged out or their passwords stop working after cutover.
- The web UI drifts from `design/` (Galaxy tokens, motion, ≥ 44px targets).
- Memory doesn't actually drop meaningfully.

## Constraints

- **Laravel Go is pre-1.0 beta.** APIs may break; docs at
  `laravel.com/go/docs/*` (could not be fetched automatically — 403; read in a
  browser). Pin the exact version in `go.mod`.
- Toolchain on this Mac: Go is **not installed**; the `laravel` binary on PATH
  is Herd-lite's installer 5.32.0, which may not know `--go`. Needs Go ≥ 1.27
  and the Laravel CLI from `laravel.com/install.sh` (check `which laravel`).
- Unknown whether Laravel Go provides **API-token (bearer) auth** and **rate
  limiting**. Where it doesn't, write them as plain `net/http` middleware.
- Contract (the Bun code under `backend/src/routes` + `services` is the
  source of truth; README has no complete API section):
  - Indonesian field names: `nama`, `arah`, `tanggal`, `pihak`, `dompet`,
    `kategori_id`, `catatan`, `metode_bayar`…
  - Timestamps exactly like JS `toISOString()`: `YYYY-MM-DDTHH:mm:ss.sssZ`
    (UTC, 3-digit ms, `Z`). `serverTime` too. Server rejects non-ISO-Z
    `updated_at` as today.
  - Every nullable field is present as `null` in responses; requests that send
    explicit `null` are accepted.
  - Same status codes, same error body shape, same English error messages.
  - Routes: `/api/auth/login`, `/api/auth/change-password`,
    `/api/transactions` (GET/POST), `/api/transactions/:id` (GET/DELETE),
    `/api/categories` (GET/POST), `/api/dompet`, `/api/sync/pull`,
    `/api/sync/push`, `/api/scan`, `/photo/:id`, `/healthz`; web: `/`,
    `/login`, `/logout`, `/baru`, `/trx`, `/trx/:id`, `/trx/:id/edit`,
    `/trx/:id/delete`, `/scan`, `/scan-upload`, `/rekap`, `/unduh`,
    `/unduh/apk`; admin: `/admin`, `/admin/users*`, `/admin/kategori*`,
    `/admin/settings`, `/admin/apk`.
- Auth data in place today: `sessions` table (token = `sessions.id`, used both
  as bearer token and as `wangku_session` cookie), passwords hashed
  **argon2id** in PHC string format (`Bun.password`). IDs are UUID strings.
- Data layout: `DATA_DIR/wangku.sqlite` (WAL), `DATA_DIR/uploads/`.
- **Docker Compose for both development and production** (Fariz,
  2026-12-16). Go, Node (Tailwind) and the Laravel CLI live in images, not on
  the host; `DATA_DIR` is a volume/bind mount so the existing production
  data directory is mounted as-is. Tests run in the dev container.
- Behaviour to keep: scan rate limit 20/hour/user (in-memory, hourly
  window); 9Router call with 25 s timeout and the exact `SCAN_PROMPT`;
  LWW (server wins on tie), tombstones, upsert-newer resurrects deleted;
  photo endpoint accepts bearer **or** cookie; secure cookie in production.
- Project rules from `CLAUDE.md` still apply: English codebase, `design/` is
  the source of truth for UI, Galaxy `w-*` tokens only, TDD, small commits.
  `CLAUDE.md` / README "working rules" must be rewritten for the Go backend.

## Approaches considered

| | Approach | Trade-off |
|---|---|---|
| **A** ✅ chosen | Full rewrite on Laravel Go, replace Bun entirely | Biggest job, depends on a beta framework — but the only option that actually delivers one light process |
| B | Only the Android API on Laravel Go; web/admin stay on Bun | Smaller job, but two processes → *more* RAM, defeats the purpose |
| C | Throwaway spike (tx API + sync) first, then decide | Cheapest way to de-risk the beta; Fariz chose to go straight to A |

Since C was skipped, the plan's **first task is a capability check** (below)
that gates the rest.

## Decided

- **Approach A**, full replacement (Fariz).
- **Reasons: lightweight + learning Laravel Go** (Fariz). Memory ≤ 50 MB
  is a target, not a gate; Laravel Go stays as long as it beats Bun.
- Code should read as idiomatic Laravel Go (its router, validation, models,
  test helpers) wherever it can meet the contract, since the codebase is
  also Fariz's way to learn the framework; hand-rolled `net/http` only where
  the framework lacks something (my call, follows from the learning goal).
- Web stays **server-rendered `html/template` + htmx**, same markup and
  Tailwind classes, same `tailwind.config.js` and `styles.css` (my call — it
  is the only way to keep the UI identical without Inertia).
- **Auth = Laravel Go middleware over the existing `sessions` table**
  (Fariz): written as Laravel Go middleware + models, reading the current
  tokens, so nobody is logged out and the APK's stored token keeps working.
  Laravel Go's built-in auth is not used for login/session storage. Verify existing argon2id PHC hashes
  with `golang.org/x/crypto/argon2`; new hashes in the same format.
- Use the existing `schema.sql` as the first migration (`IF NOT EXISTS`), so a
  fresh DB and the production DB end up identical. Framework bookkeeping
  tables are allowed; no changes to existing tables (my call).
- **Parity harness** (my call): besides porting the 102 tests to `go test`, a
  differential test runs a scripted scenario (login, CRUD, sync push/pull with
  nulls and tombstones, categories, errors) against both the Bun and the Go
  server on copies of the same fixture DB and diffs the JSON responses
  (ignoring generated IDs/timestamps by rule). It runs until cutover; Bun is
  deleted only after it is green.
- Injectable clock and AI client, like `mkApp({ clock, ai })` today.
- Development happens in `backend-go/` next to `backend/`; at cutover
  `backend/` is removed and `backend-go/` renamed to `backend/` (my call —
  keeps the parity harness able to run both).

## First task: capability gate

Before porting anything, prove on a minimal Laravel Go app that:

1. it opens an **existing** SQLite file with TEXT UUID primary keys and our
   column names, reads/writes without altering the schema;
2. a custom middleware can authenticate from `Authorization: Bearer` and from
   the `wangku_session` cookie against our `sessions` table;
3. JSON responses can emit `null` keys and our exact timestamp format;
4. `html/template` views render and static `public/` files are served;
5. the test helper (`tests.New(t)`) can hit routes with an injected clock;
6. a release build's RSS under the 200-request measurement is recorded.

**Laravel Go is non-negotiable (Fariz, "garis keras").** There is no
fallback to plain Go, another framework, or staying on Bun. If any of 1–5
doesn't work out of the box, solve it *inside* Laravel Go (its middleware,
model, response and test extension points); only if even that is impossible,
stop and bring the specific blocker to Fariz — with Laravel Go-based options.

Item 6 is **not** a stop condition (Fariz): ≤ 50 MB is a target. As long as
Laravel Go is lighter than Bun (~140 MB), continue with Laravel Go; if it
misses 50 MB, try cheap tuning (`GOMEMLIMIT`, GC settings, unused framework
features off) at the end and report the final number. Only if it is *not*
lighter than Bun, stop and ask.

## Cutover

1. Parity harness green, all ported tests green, light + dark UI checked.
2. Back up production `DATA_DIR` (`scripts/backup.sh`).
3. Stop Bun, `docker compose up -d` (prod) with the same `DATA_DIR` mounted
   and the same port.
4. Smoke test from the real Android APK: login with an existing session,
   pull, push, scan, photo.
5. Keep the Bun build runnable for rollback until Fariz confirms.

## Left to the builder

- Package/folder layout inside `backend-go/`, Go libraries for argon2 and
  UUID, how Laravel Go's router/validation are used.
- Whether `public/` assets are embedded in the binary.
- Image layout (multi-stage, final image minimal), compose file split for
  dev vs prod, and the deploy script.
- Exact normalisation rules in the parity diff.
- Task order after the capability gate.
