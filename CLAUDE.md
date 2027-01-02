# CLAUDE.md

Guidance for Claude Code working in this repository.

## What this is

**Wangku** — a private, personal finance tracker. One maintainer (Fariz), up
to ~20 invited users, **no app stores**: Android ships as a side-loaded APK,
the web app is a fallback, and this backend hosts both. The backend is
**Laravel for Go** (`backend/`), deployed with Docker Compose.

## Language policy (important)

The entire codebase is **English**: code identifiers, comments, commit
messages, docs, user-facing UI strings, API error messages — everything.
Indonesian is used only:

- in **conversation** between Fariz (the maintainer, Indonesian-speaking) and
  Claude — Claude replies in Indonesian;
- in **data-domain strings** that belong to the domain itself: the Rupiah
  formatter (`Rp 25.000`, Indonesian digit grouping, `backend/rupiah`), the
  AI receipt-parser prompt (it parses Indonesian receipts), and the
  Indonesian schema/API field names that are already contractual (`nama`,
  `arah`, `tanggal`, `pihak`, `dompet`… — see README "API surface"; changing
  them breaks the Android client).

Do not translate database records, route paths (`/rekap`, `/unduh`), cookie
names, or existing API field names. User-visible strings live in
`backend/resources/js/pages`, `backend/resources/js/components` and
`backend/handlers/*`; keep them consistent with the
vocabulary table in `design/04-patterns.md`.

## Repository layout

```
backend/    Laravel for Go + Inertia + Svelte 5 + Vite + SQLite — web app, admin,
            REST API for Android; everything runs in Docker
android/    Kotlin + Compose client (side-loaded APK)
design/     Galaxy design language — the source of truth for look & feel
docs/       superpowers specs, plans and notes
scripts/    ops helpers (backup.sh, restore.sh — see backend/README.md)
VERSION     the repo's one version (see "Versioning")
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
  container from `backend/`, after
  `export HOST_UID=$(id -u) HOST_GID=$(id -g)` (or set them in
  `backend/.env`) so files stay owned by you:
  - tests: `docker compose run --rm app go test -count=1 ./...`
  - `docker compose run --rm app go vet ./...` and `… gofmt -l .` — clean
    before every commit
  - CLI: `docker compose run --rm app laravel <command>` (`migrate`,
    `db:seed`, `route:list`, `make:…`)
  - dev server: `docker compose up` (http://localhost:3000, air reload)
- `public/build` is gitignored — `docker compose run --rm app npm run build`
  before `go test` (the `app.html` Vite manifest is read in tests). A fresh
  clone needs `docker compose run --rm app npm ci` first;
  `docker compose up` also starts the `vite` dev server (HMR on :5173).
- **Framework docs**: read the pinned module's Markdown, never Laravel PHP
  or framework `main`:
  `/gocache/mod/go.laravel.com@v0.3.0/docs/*.md` inside the container. The
  `backend/.agents/skills/` skills point at the right pages.
- Tests are HTTP feature tests (`tests.New(t)`: migrated in-memory SQLite,
  rolled back; `tests.OnDatabase` for a real file) with framework fakes
  (`laraveltest.Env`, `FakeDisk`, `httpclienttest`, `client.Travel`); the
  clock is read via `date.Now(r)`, never `time.Now()`.
- **Contract goldens**: `tests/feature/contract_test.go` replays requests
  recorded from the retired Bun backend (`tests/feature/testdata/contract/`).
  They must stay green — a diff there is a break for the Android client.
  Bun is gone, so edit a golden only on purpose, with the Android client.
- Production: `.github/workflows/web-image.yml` tests and publishes
  `ghcr.io/farizink/wangku` (`latest` on every backend push to main, plus
  `<VERSION>` once per version, see "Versioning"); the server runs
  `docker compose -f compose.prod.yaml pull && … up -d` (distroless,
  migrate + seed before serving); see `backend/README.md`.
- TDD is the default: write the failing test first (see the superpowers
  skills), keep the suite green.

## Conventions

- Commits: small, imperative subject ("fix: …", "ui: …", "feat: …"), body
  explains the why when non-obvious.
- The **Galaxy theme**: all colors come from the `--w-*` custom properties in
  `resources/css/tokens.css` (or the fixed `nebula` scale) — no raw palette
  colors (hex/rgb/named) in component CSS for core UI (category hue chips /
  bars are the allowed exception, see `design/02-tokens.md`).
- Both light and dark modes must be checked for any UI change (dev preview:
  toggle via the Theme button in the sidebar / phone band; boot script reads
  `localStorage("w-theme")`).
- Motion uses the single easing curve token (`--w-ease`) — use `var(--w-ease)` and
  copy existing component keyframes, don't invent new easings.
- Anything user-tappable is ≥ 44px (40px only for dense inline-edit inputs).
- Web inputs use the shared pill fields in `resources/css/base.css`
  (`.field` / `.field-input`, `.dense` for 40px): 48px, fully rounded, 1.5px
  border on all four sides, `--w-sheet` fill. Never a sunken fill or a
  bottom-only rule — that look was rejected (see `design/06-web.md`).

## Versioning

One number for the whole repo: the root **`VERSION`** file, `MAJOR.MINOR.PATCH`
(minor and patch below 100). Android's `versionName`/`versionCode` come from
it; the server image is built with it and reports it on `/api/version`. The
web has no version of its own: the server serves it, so it always matches.

Two more numbers say what works with what; raise them only on purpose:

- `backend/version/version.go` `MinAndroid`: the oldest app this server's
  API still works with. Older apps get `426` and a lock screen.
- `android/.../compat/Compat.kt` `MIN_SERVER`: the oldest server this app
  works with. Older servers get the app's "Your server needs an update"
  lock screen.

Decide the bump **in the same change** as the work, from what the change
does to the app and its API:

| The change | `VERSION` | Also |
|---|---|---|
| Web/admin UI, server internals, docs, CI, tests: nothing the app sees | unchanged | — |
| An Android fix or small tweak | patch `1.3.0 → 1.3.1` | — |
| A new Android feature, or the API gains something (backwards compatible) the app now uses | minor `1.3.1 → 1.4.0` | `MIN_SERVER` to the version that added that API, if the app relies on it |
| The API changes so that older apps break (renamed/removed field or route, new required input) | major `1.4.0 → 2.0.0` | `MinAndroid` to the first app that copes (≤ `VERSION`) |

Bumping resets the parts below it. Prefer a backwards-compatible API change
(new optional field, new route) over a major bump: every major one locks
everyone out until they install the new APK. Never change `VERSION` twice
for one unreleased change, and never lower it. The Android release workflow
fails when `android/app` or the Gradle files changed since the last release
without a new `VERSION`.

What a push to `main` publishes:

- `VERSION` changed → the APK release `android-v<VERSION>` and the image tag
  `<VERSION>` (plus `latest`). The image waits for the APK.
- only `backend/` changed → the image `latest` moves; no release, no tag.
- only `android/` docs → nothing.

At the end of a piece of work, tell Fariz (in the reply, not in a file):
`VERSION 1.3.0 → 1.4.0 (why)` or `VERSION unchanged (why)`, any
`MinAndroid`/`MIN_SERVER` change, and what his push will publish.

## Git (agents)

- Work on a branch. Committing is fine; after committing, **stop** and show
  the hash, subject and author, then wait for Fariz's review and his next
  instruction.
- **Never push** (no `git push` of any kind, no tags to a remote) and
  **never merge into `main`** unless Fariz says so for that change. Pushing
  is always his: it publishes releases and images.
- No AI attribution in commits (no `Co-Authored-By`, no "Generated with").

## Pitfalls (learned the hard way)

- Guards are scoped by **route group** (`route.Middleware(…).Group(…)`,
  `route.Prefix("/admin")…`), never global middleware: a global guard once
  ate static file serving in Bun (login page without CSS). Files under
  `backend/public/` are public.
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
- `resources/views/app.html` (the Inertia root) is read from disk in debug
  mode (`APP_DEBUG=true`); the embedded copy is used only with debug off.
- LWW sync compares `updated_at` as **strings**; write tests with explicit
  millisecond offsets to avoid same-tick flakes.
- The Inertia client posts form data as **JSON**. Read web input with
  `r.Bind[T]()` (JSON tags; it also reads urlencoded), never `r.FormValue`.
- Seed categories live in the DB; changing the seeder doesn't migrate
  existing databases.
- `Setting`'s key column is mapped through a field named `ID` (`db:"key"`):
  the ORM needs the key field to be called `ID`.
