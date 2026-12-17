# Laravel Go capability gate — results (Task 1)

Date: 2026-12-16 · Branch: `feat/laravel-go`

## Versions

| Piece | Version |
| --- | --- |
| `go.laravel.com` (pinned in `backend-go/go.mod`) | **v0.3.0** |
| SQLite driver | `go.laravel.com/db/sqlite` (modernc.org/sqlite v1.62.0, pure Go, `CGO_ENABLED=0`) |
| Go (dev image `golang:1.27`) | go1.27.5 linux/arm64 |
| Node (copied from `node:24-bookworm-slim`) | v24.24.0, npm 11.21.3 |
| Laravel CLI (`laravel.com/install.sh`) | 0.5.5 (`laravel new --go`) |
| Docker / Compose (host) | 29.5.2 / 5.7 |
| Prod runtime image | `gcr.io/distroless/static-debian12:nonroot`, 51.5 MB |

The framework docs used are the ones in the pinned module
(`$(go env GOMODCACHE)/go.laravel.com@v0.3.0/docs`). They differ from
framework `main` in several files — always read the pinned copy.

## Gate results

`docker compose run --rm app go test ./tests/feature -run Gate -v` — all PASS.

| # | Gate | Result |
| --- | --- | --- |
| 1 | Bun schema read/written with `string` IDs + `string` timestamps (`TestGateReadsBunSchemaWithStringKeysAndTimestamps`) | PASS — raw row read (NULL title → nil, 3000000000 amount, 6-digit µs `created_at`); `model.Create` stores `updated_at` exactly `2026-01-01T00:00:00Z`; `sqlite_master` + `PRAGMA table_info(transactions)` identical before/after |
| 2 | Bearer guard over `sessions` (`TestGateBearerGuardFromSessionsTable`) | PASS — `auth.Via(guard)`: known token 200, unknown/missing 401 |
| 3 | Plain `wangku_session` cookie (`TestGatePlainCookieGuard`) | PASS — via `WithCookie` *and* via `SetCookie` (real browser path through `EncryptCookies`). Mutation check: removing the `Except` makes the browser path 401 |
| 4 | `null` keys + ISO ms timestamps (`TestGateNullKeysAndISO`) | PASS — raw body `{"title":null,"serverTime":"2026-12-15T01:02:03.004Z"}` after `TravelTo` |
| 5 | View + static (`TestGateViewRendersAndStaticServed`) | PASS — `web.View("gate", …)`, `GET /app.css` 200 `text/css`, `GET /login` 200 from the embedded view |
| 6 | Memory (prod image, `scripts/rss.sh 3000` after 200 `GET /login`) | **≈ 8.3 MiB** (8412–8483 KB over 3 runs) vs Bun ≈ 140 MB |

## API facts / differences from the plan (later tasks must know)

- **No `.Or(...)` on guards in v0.3.0.** `auth.Via[U](func(r *web.Request) (*U, error)) web.Middleware`
  is all there is; combine bearer + cookie inside one guard function if a route needs both.
- `auth.Via` rejects with `auth.ErrUnauthenticated`, rendered as
  `{"message":"Unauthenticated."}` (401) for JSON requests and a redirect to the
  route named `login` for browser requests. Bun's `{"error": …}` body needs its
  own handling (Task 4).
- `auth.Found(&v, err)` turns `sql.ErrNoRows` into `nil, nil`.
- Cookie exclusion: `m.Replace(middleware.EncryptCookies{Except: []string{"wangku_session"}})`
  in `bootstrap.Options().Middleware`.
- **Test client cookies:** `client.WithCookie(name, v)` marks the cookie *plain* and
  skips the encryption middleware, so it cannot prove a raw Bun cookie works.
  Use `client.SetCookie(name, v)` (on a `client.NewBrowser()` if needed) for the
  real browser path.
- **Views in debug mode are read from `resources/views` on disk**, ignoring the
  `Views` option. Tests that inject views (or want the binary's views) need
  `APP_DEBUG=false`.
- `laraveltest.RefreshDatabase` on SQLite always uses `sqlite::memory:` built
  from migrations. To test against a real file DB, `tests.OnDatabase(t, url)`
  builds a client without `RefreshDatabase` (no rollback; use a temp file —
  `tests.BunDatabase(t)` creates one from `tests/fixtures/bun-schema.sql`).
- `tests/fixtures/bun-schema.sql` is a verbatim copy of `backend/src/db/schema.sql`
  (sha256 `81c58340…f4792b962`) so tests work inside the container and after cutover.
- String-typed `created_at`/`updated_at` are never auto-filled: the model only
  touches them when typed `time.Time`/`*time.Time` (`model/model.go`, `touched` in `query.go`).
- `web.JSON` uses `json.Marshal`, which escapes `<`, `>`, `&` as `<`… —
  semantically equal JSON, but not byte-identical to Bun's `JSON.stringify` (Task 8 parity).
- Production `TrustHosts` answers only `APP_URL`'s host (others get 400) — set
  `APP_URL` to the public URL in deploy (Task 13).
- Dev server listens via `SERVER_HOST=0.0.0.0`, `SERVER_PORT=3000`; the API
  prefix is `/api` (routes in `routes/api.go` are registered without it).
- `public/app.css` is gitignored: run `npm ci && npm run css` in the container
  before `go test` (the gate tests `GET /app.css`).

## Production measurements (Task 13)

Date: 2026-12-17 · `docker compose -f compose.prod.yaml up -d --build` on
Docker Desktop (linux/arm64), final prod image (`wangku-go`, distroless
`static-debian12:nonroot`, runs as uid 65532).

| Measure | Value |
| --- | --- |
| Image size (`docker images`) | **54.9 MB** (content size 13.5 MB; the distroless base is 0.7 MB of it) |
| Memory idle, right after start (`docker stats --no-stream`) | 4.8 MiB |
| After `scripts/rss.sh 3000` (200 `GET /login`) | **8,896 KB ≈ 8.7 MiB** |
| After 20 `POST /api/auth/login` (bcrypt, all `200`) | **8.9 MiB** |
| Two more `rss.sh` rounds (600 requests in total) | 9,635 KB / 10,311 KB |

Bun used ≈ 140 MB for the same 200 `GET /login`. The 50 MB target is met by
a wide margin, so no `GOMEMLIMIT` / `GOGC` tuning is set.

Smoke test: `migrate` service ran 8 migrations and seeded (admin password
printed once); a second `up --force-recreate` printed "No pending migrations
found." and created no second admin. `app` became `(healthy)` via
`/app/wangku health:check`; `/healthz` → `200 {"ok":true}`; API login with the
seeded admin → token, `GET /api/categories` with it → `200`; a foreign
`Host` → `400`; `/login` cookies carry `Secure; HttpOnly; SameSite=Lax`;
`/data/wangku.sqlite` is owned by 65532. `scripts/backup.sh` produced a
snapshot that passed `PRAGMA integrity_check` and an uploads tarball; the
README restore pipeline (`tar … | docker compose cp -a - app:/data`) brought
the snapshot back with 65532 ownership.
