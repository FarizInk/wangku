# CLAUDE.md

Guidance for Claude Code working in this repository.

## What this is

**Wangku** — a private, personal finance tracker. One maintainer (Fariz), up
to ~20 invited users, **no app stores**: Android ships as a side-loaded APK,
the web app is a fallback, and this backend hosts both. The backend is
**Laravel for Go** (`backend-go/`), deployed with Docker Compose.

## Language policy (important)

The entire codebase is **English**: code identifiers, comments, commit
messages, docs, user-facing UI strings, API error messages — everything.
Indonesian is used only:

- in **conversation** between Fariz (the maintainer, Indonesian-speaking) and
  Claude — Claude replies in Indonesian;
- in **data-domain strings** that belong to the domain itself: the Rupiah
  formatter (`Rp 25.000`, Indonesian digit grouping, `backend-go/rupiah`), the
  AI receipt-parser prompt (it parses Indonesian receipts), and the
  Indonesian schema/API field names that are already contractual (`nama`,
  `arah`, `tanggal`, `pihak`, `dompet`… — see README "API surface"; changing
  them breaks the Android client).

Do not translate database records, route paths (`/rekap`, `/unduh`), cookie
names, or existing API field names. User-visible strings live in
`backend-go/resources/views/*` and `backend-go/handlers/*`; keep them consistent with the
vocabulary table in `design/04-patterns.md`.

## Repository layout

```
backend-go/ Laravel for Go + html/template + htmx + SQLite — web app, admin,
            REST API for Android; everything runs in Docker
backend/    the previous Bun + Hono backend — still the reference for the API
            contract and markup until it is deleted (do not develop it further)
android/    Kotlin + Compose client (side-loaded APK)
design/     Galaxy design language — the source of truth for look & feel
docs/       superpowers specs, plans and notes
scripts/    ops helpers (backup.sh, restore.sh — see backend-go/README.md)
```

## Design language

`design/README.md` is the **north star**: tokens, component anatomy,
patterns. When any UI work touches layout, color, type, motion, or copy:
read the relevant `design/*.md` file first, and change the spec file
*before* (or together with) the implementation. Never patch one platform's
style without updating the spec — implementations may not drift from
`design/`.

## Backend working rules

- **Nothing runs on the host.** Every Go/Node/Laravel command runs in the dev
  container from `backend-go/`, after
  `export HOST_UID=$(id -u) HOST_GID=$(id -g)` (or set them in
  `backend-go/.env`) so files stay owned by you:
  - tests: `docker compose run --rm app go test -count=1 ./...`
  - `docker compose run --rm app go vet ./...` and `… gofmt -l .` — clean
    before every commit
  - CLI: `docker compose run --rm app laravel <command>` (`migrate`,
    `db:seed`, `route:list`, `make:…`)
  - dev server: `docker compose up` (http://localhost:3000, air reload)
- `public/app.css` is gitignored — `docker compose run --rm app npm run css`
  after any class change in `resources/views` or `handlers/web` (Tailwind v3,
  `tailwind.config.js`). Tests `GET /app.css`, so build it before `go test`.
- **Framework docs**: read the pinned module's Markdown, never Laravel PHP
  or framework `main`:
  `/gocache/mod/go.laravel.com@v0.3.0/docs/*.md` inside the container. The
  `backend-go/.agents/skills/` skills point at the right pages.
- Tests are HTTP feature tests (`tests.New(t)`: migrated in-memory SQLite,
  rolled back; `tests.OnDatabase` for a real file) with framework fakes
  (`laraveltest.Env`, `FakeDisk`, `httpclienttest`, `client.Travel`); the
  clock is read via `date.Now(r)`, never `time.Now()`.
- **Contract goldens**: `tests/feature/contract_test.go` replays requests
  recorded from Bun (`tests/feature/testdata/contract/`). They must stay
  green — a diff there is a break for the Android client.
- Production: `docker compose -f compose.prod.yaml up -d --build`
  (distroless, migrate + seed before serving); see `backend-go/README.md`.
- TDD is the default: write the failing test first (see the superpowers
  skills), keep the suite green.

## Conventions

- Commits: small, imperative subject ("fix: …", "ui: …", "feat: …"), body
  explains the why when non-obvious.
- The **Galaxy theme**: all colors must come from `w-*` tokens or the fixed
  `nebula` scale — no raw Tailwind palette classes for core UI (category
  hue chips / bars are the allowed exception, see `design/02-tokens.md`).
- Both light and dark modes must be checked for any UI change (dev preview:
  toggle via the header button; boot script reads
  `localStorage("w-theme")`).
- Motion uses the single easing curve token — copy the keyframes in
  `styles.css`, don't invent new easings.
- Anything user-tappable is ≥ 44px (40px only for dense inline-edit inputs);
  inputs are `py-3` on `sunken` fill (see `design/03-components.md`).

## Pitfalls (learned the hard way)

- Guards are scoped by **route group** (`route.Middleware(…).Group(…)`,
  `route.Prefix("/admin")…`), never global middleware: a global guard once
  ate static file serving in Bun (login page without CSS). Files under
  `backend-go/public/` are public.
- The global `TrimStrings` / `ConvertEmptyStrings` middleware are removed:
  Bun never trimmed API input. Handlers trim explicitly where Bun did (web
  login username, form fields).
- `/healthz` runs `Without` the cookie/session/CSRF middleware — otherwise
  every uptime probe writes a `sessions` row.
- Production `TrustHosts` answers only `APP_URL`'s host (others `400`), and
  `X-Forwarded-*` count only from `TRUSTED_PROXIES` (pinned to the prod
  network gateway in `compose.prod.yaml`).
- Restoring SQLite: never drop a `wangku.sqlite` next to an old `-wal`; it
  gets replayed onto the restored file. `scripts/restore.sh` writes empty
  `-wal`/`-shm` with it.
- Views in debug mode (`APP_DEBUG=true`) are read from disk; the embedded
  views are used only with debug off.
- LWW sync compares `updated_at` as **strings**; write tests with explicit
  millisecond offsets to avoid same-tick flakes.
- Seed categories live in the DB; changing the seeder doesn't migrate
  existing databases.
- `Setting`'s key column is mapped through a field named `ID` (`db:"key"`):
  the ORM needs the key field to be called `ID`.
