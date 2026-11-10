# CLAUDE.md

Guidance for Claude Code working in this repository.

## What this is

**Wangku** — a private, personal finance tracker. One maintainer (Fariz), up
to ~20 invited users, **no app stores**: Android ships as a side-loaded APK,
the web app is a fallback, and this backend hosts both.

## Language policy (important)

The entire codebase is **English**: code identifiers, comments, commit
messages, docs, user-facing UI strings, API error messages — everything.
Indonesian is used only:

- in **conversation** between Fariz (the maintainer, Indonesian-speaking) and
  Claude — Claude replies in Indonesian;
- in **data-domain strings** that belong to the domain itself: the Rupiah
  formatter (`Rp 25.000`, Indonesian digit grouping, `lib/rupiah.ts`), the
  AI receipt-parser prompt (it parses Indonesian receipts), and the
  Indonesian schema/API field names that are already contractual (`nama`,
  `arah`, `tanggal`, `pihak`, `dompet`… — see README "API surface"; changing
  them breaks the Android client).

Do not translate database records, route paths (`/rekap`, `/unduh`), cookie
names, or existing API field names. User-visible strings live in
`backend/src/views/*` and `routes/*`; keep them consistent with the
vocabulary table in `design/04-patterns.md`.

## Repository layout

```
backend/   Bun + Hono (JSX) + SQLite — web app, admin, REST API for Android
design/    Galaxy design language — the source of truth for look & feel
docs/      superpowers specs + plans (design doc, backend plan)
scripts/   ops helpers (backup, restore)
```

## Design language

`design/README.md` is the **north star**: tokens, component anatomy,
patterns. When any UI work touches layout, color, type, motion, or copy:
read the relevant `design/*.md` file first, and change the spec file
*before* (or together with) the implementation. Never patch one platform's
style without updating the spec — implementations may not drift from
`design/`.

## Backend working rules

- **Run tests from inside `backend/`** (`cd backend && bun test` — from the
  root, tsconfig resolution fails on JSX).
- `public/app.css` is gitignored — build CSS with `bun run css` after any
  styling change (Tailwind v3, config in `tailwind.config.js`).
- Tests are Bun's own (`bun:test`) + a handful of real-Bun-runtime helpers;
  `mkApp({ clock, ai })` injects dependencies instead of mocking globals.
- Dev server: `PORT=<port> bun run src/index.tsx` (defaults to 3000); data
  lives under `DATA_DIR` (default `./data/`), SQLite WAL.
- TDD is the default: write the failing test first (see the superpowers
  skills), keep the suite green, `bun test` before every commit.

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

- Hono sub-apps mounted at root (`app.route("/", …)`): an `app.use("*")`
  guard inside them becomes **global middleware** — it ate the static file
  serving once (login page without CSS). Scope guards by path
  (`app.use("/admin", …)`), and keep `serveStatic` registered where it can
  actually match.
- LWW sync uses `updated_at >=` string compare; write tests with explicit
  millisecond offsets (`Date.now() + 2`) to avoid same-tick flakes.
- Seed categories live in the DB; changing `seed.ts` doesn't migrate
  existing databases.
- `serveStatic` files under `backend/public/` are public — guards must not
  apply to them.
