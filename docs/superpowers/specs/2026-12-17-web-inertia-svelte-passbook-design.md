# Web frontend: Inertia + Svelte 5, "Bank passbook" redesign

Date: 2026-12-17 · Status: draft for approval · Scope: web only (`backend/`)

## Intent

The web app (`backend/resources/views`, `html/template` + htmx + Tailwind v3)
works, but Fariz finds its look "too basic": stock Tailwind components and an
ordinary layout he could have built seven years ago. He wants a web app that
is surprising for a personal-finance tool. The surprise should come from
precision (spacing, proportion, type, alignment), not from heavy effects or
long transitions. He also wants the frontend on Inertia + Svelte 5 on Laravel
Go, so the move and the redesign happen together. One stack, one new look.

The look was picked through Impeccable's direction round: **Bank passbook**.
The month reads like a printed page of a bank passbook: dated rows, Out/In
columns, a running balance, a closing line, and a rubber stamp for what the
month kept. The Recap is the surface the product is judged by ("Lihat rekap"
is the task that has to be a pleasure). Its full direction contract lives in
`.impeccable/surfaces/backend-resources-js-pages-recap-svelte.md`. The chosen
sketch is `.impeccable/mocks/decision/assigned.html`.

## Goals

- Every web page (11 user routes + 7 admin pages) is rendered by Inertia with
  Svelte 5 page components, in the passbook design system.
- The Recap matches the direction contract and sketch at desktop, and has a
  real phone layout (the web is used about equally on both).
- Light and dark modes; both checked.
- Same URLs, methods, auth guards, CSRF, validation behaviour, and flash
  messages as today. Users keep their bookmarks and habits.
- `design/` describes the new web system (the source of truth rule in
  CLAUDE.md), and Impeccable's finish review + documenter produce
  `DESIGN.md` / `.impeccable/design.json`.

## Non-goals

- Android client: untouched (it keeps the Galaxy look; `design/05-android.md`
  stays valid).
- JSON API under `/api`, `/photo/{id}`, `/unduh/apk`: untouched. Contract
  goldens (`tests/feature/contract_test.go`) must stay green without edits.
- No new product features beyond what the passbook form needs to show
  existing data (see "Recap data" below).
- No server-side rendering.

## Anti-goals (failure even if it "works")

- A dashboard of cards, gradients, donuts and shadows with a violet paint job,
  the category default the contract refuses.
- Heavy pages: big JS bundles, web fonts from a CDN, long or decorative
  animations, layout shift on load.
- Two visual systems living side by side (admin in the old look).
- Breaking the Android client or the API contract.

## Constraints

- Laravel Go v0.3.0. Read its pinned docs in the container
  (`/gocache/mod/go.laravel.com@v0.3.0/docs/inertia.md`, `vite.md`), not
  Laravel PHP docs.
- Nothing runs on the host. Node/Vite/Go all run in the dev container.
  Production is the distroless image from `docker/Dockerfile`.
- English UI; Indonesian only for data-domain strings (Rupiah format, route
  paths, field names). Vocabulary from `design/04-patterns.md`.
- Violet stays, as a brand commitment (PRODUCT.md). Tap targets ≥ 44px.
  Contrast ≥ 4.5:1 for text.
- One easing curve; motion ≤ 200ms, none on page load beyond a fade, all
  of it off under `prefers-reduced-motion`.
- TDD; `go vet`, `gofmt -l`, and the full suite are clean before every commit.

## Approaches

| | Approach | Trade-off |
|---|---|---|
| **A (chosen)** | Move every page to Inertia + Svelte on one branch, page by page, in the passbook design; delete `html/template` views and htmx at the end | Biggest piece of work before merge; in exchange there's one stack and one look, with no period of two systems |
| B | User pages first, admin stays `html/template` for a while | Faster first merge, but two rendering stacks and two looks coexist |
| C | Passbook design on the existing `html/template` + htmx | Lightest, but doesn't give Fariz the Svelte stack he asked for |

Fariz picked **A**.

## Decisions

Marked *(Fariz)* when he decided it, *(call)* when it's my call. He can
overrule any *(call)*.

### Stack and wiring

- The pinned v0.3.0 docs (`inertia.md`) confirm what this relies on:
  `inertia.Flash`, `ErrorPage` + fallback route, the `errors` prop via
  `web.Fail`/`web.Invalid`, 302→303 conversion, and the test assertions
  `AssertInertia`/`AssertProp`/`AssertFlash`/`AssertInertiaMatches`. File
  uploads are ordinary multipart posts handled by the existing handler. The
  progress bar comes from the Svelte client's form helper.
- Inertia server side via `inertia.Middleware` appended to the `web` group
  after `auth.Session` *(Fariz: Inertia + Svelte 5)*. `Share` provides
  `auth.user` (id, username, display name, is admin) and the app name.
  `ErrorPage: "Error"`, plus a fallback route so 404s render the Svelte
  Error page.
- Client: `@inertiajs/svelte` (Inertia v3 client) + Svelte 5 (runes) +
  Vite with `@sveltejs/vite-plugin-svelte`. Pages in
  **`backend/resources/js/pages/`** (lowercase; `AssertInertia` checks that
  the page file exists there). Shared parts in `resources/js/components/`
  and `resources/js/layouts/`. *(call)*
- TypeScript in Svelte files (`lang="ts"`), mainly to type page props.
  `svelte-check` runs in the dev container as part of the pre-commit checks.
  *(call)*
- Client-side rendering only. The production image doesn't run Node.
  *(Fariz agreed in the approaches message)*
- Root view `resources/views/app.html` (Laravel Go's `{{vite}}`, `{{.Head}}`,
  `{{.Body}}`). It keeps the theme boot script that runs before paint and
  reads `localStorage("w-theme")`, falling back to `prefers-color-scheme`.
- **Styling: plain CSS with custom-property tokens + Svelte component-scoped
  styles; Tailwind is removed.** The passbook system is a small number of
  precise rules (hairlines, a 4px baseline, two type sizes per region) that
  read better as named tokens and component CSS than as utility strings, and
  it drops the safelist/content-scan problem. The CLAUDE.md rule "colors come
  from tokens" carries over as "colors come from `--w-*` custom properties".
  Category hues stay the allowed exception. *(call)*
- Icons: `@lucide/svelte`, importing only the icons used (tree-shaken);
  `public/lucide.min.js` is deleted. *(call)*
- Fonts self-hosted through Vite as woff2, Latin subset: **Archivo**
  (variable wdth/wght, text + display) and **Doto** (dot-matrix numerals, for
  amounts and dates only), both OFL. If Doto fails legibility at row size
  (16–17px) during the finish review, amounts fall back to Archivo with
  `tabular-nums`; the dot-matrix face stays only on the stamp and the
  month-net display. *(call)*
- Build: `npm run build` (Vite) writes `public/build/` + manifest and
  replaces `npm run css`. The Dockerfile build stage runs it; `public/build`
  is gitignored. In dev, a `vite` service in `compose.yaml` runs `npm run dev`
  on port 5173 next to `app` (air), so edits hot-reload. *(call)*
- Budget: initial JS ≤ 70 KB gzip, CSS ≤ 20 KB gzip, fonts ≤ 2 files ≈ 60 KB
  total. *(call)*

### Server side

- Same routes, methods, names, guards, and route groups as `routes/web.go`
  today. `/healthz`, `/unduh/apk`, `/photo/{id}` and `/api/*` don't get the
  Inertia middleware's effects. Keep the "guards scoped by route group"
  pitfall in mind.
- GET handlers return `inertia.Render("<Page>", props)`. Props are typed
  structs with explicit JSON tags.
- POST handlers keep their current logic and return redirects. Validation
  goes through `r.Validate` / `web.Fail` / `web.Invalid`, so errors arrive
  in the `errors` prop. Success messages use `inertia.Flash(r, "toast", …)`.
  Existing trimming behaviour stays as it is (see the TrimStrings pitfall).
- **Money formatting stays on the server.** Props carry both the raw integer
  (for bar widths and signs) and the display string from `backend/rupiah`,
  so one formatter remains the source of truth. Dates are sent as display
  labels plus ISO dates. *(call)*
- htmx goes away:
  - The scan upload becomes an Inertia form with a file field and progress.
    The receipt result prefills the shared transaction form, with the same
    prefill fields as today.
  - The scan result travels by flash, not by a page rendered from the POST:
    `POST /scan-upload` reads the receipt, stores the photo as today, then
    `inertia.Flash(r, "draft", …)` and redirects to `/scan`, which shows the
    prefilled slip when a draft is present. A refresh after that drops the
    draft and returns to the upload state. That beats re-POSTing or
    landing on a GET to a POST-only URL. Errors (timeouts, unreadable
    receipts) come back as `errors` on `/scan`. *(call)*
  - Delete confirmation becomes an in-page confirm dialog.
  - Other `hx-*` uses become Inertia links, visits, or forms.
  - `/scan-upload` keeps its upload limit and route timeout.

### Recap data

The passbook needs the month's entries in date order with a running
balance, and the month's closing figures. Today `/rekap` sends per-category
totals and a six-month trend only. The handler adds:

- `entries`: date, title, party, wallet, direction, amount, running balance.
  The balance starts at 0 at the start of the month, so it equals the month's
  net, with no carried-over balance. That matches what the product knows
  today (there's no opening balance), and the stamp/closing line show the
  month's "kept".
- `closing`: total out, total in, net.

Entries come from the existing month query in `transactions/service.go`
(`inMonth`, the same `YYYY-MM` month the Recap uses today via `calendar`),
reversed to oldest first: `tanggal` ascending, then `created_at` ascending,
not paginated (a month is a few dozen rows). Tombstoned rows are excluded, as
today. The sketch already shows the balance starting from 0 (the first row's
balance equals its amount), so sketch and data agree.

The sketch's "Export CSV" button is **dropped**: there is no export route
today, and this work adds no features. The header keeps the month stepper
and Record. *(call: no new features; export can be its own request later)*

Category totals and the six-month trend stay. The trend sits below the
statement as a strip of earlier months, each linking to its recap.
*(call: running balance = cumulative month net, because the data has no
account opening balance)*

### The passbook design system (all pages)

The tokens and rules come from the Recap direction contract: cover violet
`#3A1E86` rail with a faint guilloche, lavender ground `#F4F1FB`, near-white
sheet, ink `#1D1638`, out `#C13A63`, in `#1E7A6C`; hairlines (1 device
pixel), no card boxes or shadows, 4px baseline, two type sizes per region,
right-aligned tabular figures, one rubber stamp per page at most. Dark mode:
the ground and sheet become deep violet-black, the rail stays cover violet,
and out/in get the lighter dark-mode values (contrast-checked).

Each page has one idea in the passbook world *(call; each gets its own
Impeccable surface brief as it's built)*:

| Page | Route | In the passbook world |
|---|---|---|
| Landing | `/` (guest) | The passbook cover: wordmark, one line, sign-in |
| Login | `/login` | Cover with the sign-in form set like the account-holder block |
| Home | `/` (signed in) | This month's open page: the last entries as statement rows, the month so far, Record and Scan as the two primary actions |
| Record / Edit | `/baru`, `/trx/{id}/edit` | A deposit/withdrawal slip: one ruled form, direction as Out/In, amount set in the numeral face |
| Scan | `/scan` | A slip with the receipt photo clipped beside it; after reading, it becomes the prefilled slip |
| Recap | `/rekap` | The printed statement (the contract) |
| Download | `/unduh` | A plain notice page: APK version, size, one download action |
| Error | any | A torn-out page with status and a way home |
| Admin | `/admin/*` | The teller's ledger, the same system denser (40px rows allowed only for inline-edit inputs, per CLAUDE.md), under an Admin section of the same rail |

Rail rows (all pages): Home, Record, Scan, Recap, Get the app (`/unduh`);
admins also get an Admin group; the bottom cluster keeps the theme toggle and
Log out, as today. *(call, matching the sketch's five rows)*

Phone: the rail becomes a cover band on top and a bottom nav (safe-area
padded). The Recap's margin column (net + categories) moves above the
statement, and statement rows collapse to two lines (title/party over
date + amount, balance right).

### Tests

- The 67 web/admin feature tests move from HTML assertions to
  `AssertInertia(component)` / `AssertProp` / `AssertInertiaMatches` /
  `AssertFlash`, plus the same status, redirect, guard, CSRF, and database
  assertions they make today. Behaviour coverage must not shrink: each old
  test maps to a new one or is replaced by an equivalent prop assertion.
- Mapping is per test, not a mechanical rewrite. HTML-only checks become
  their behavioural equivalent: "the form has a CSRF field" becomes "a POST
  without the token is refused, and with it succeeds" (Inertia sends the
  token from the `XSRF-TOKEN` cookie); "the delete confirm is in the markup"
  becomes a prop/route assertion plus a manual check in the preview.
- `statics_test.go` asserts the Vite build (manifest present, built CSS/JS
  served, fonts served) instead of `/app.css`. Like today with CSS, the
  build runs before `go test`.
- Contract goldens and API tests: untouched, green.
- New tests for the Recap `entries`/`closing` props (ordering, running
  balance, month boundaries via `client.Travel`).

### Docs

- `design/06-web.md` is rewritten for the new web system: tokens as custom
  properties, the shell, page anatomy, the build. `design/02-tokens.md` gains
  the web passbook palette next to Galaxy, and says Android stays Galaxy.
  `design/03-components.md` / `04-patterns.md` get web entries where the web
  now differs.
- `CLAUDE.md` and `backend/README.md` change in the same commit as the
  behaviour they describe: `npm run css` → `npm run build` / the `vite` dev
  service, Tailwind conventions → token conventions.
- Impeccable closes the build: finish review against the contract and the
  sketch, then the documenter writes `DESIGN.md` + `.impeccable/design.json`.

### Delivery

- During the branch, unmigrated pages keep the old `layout.html` +
  `/app.css` (Tailwind) and migrated pages use the new shell. Both pipelines
  run side by side until step 10 removes the old one. The Inertia middleware
  passes non-Inertia responses through unchanged. *(call)*
- Visual checks: I check every migrated page in the T3 preview browser
  against the dev server (`:3000`), in light and dark mode, at 1440 and 390
  wide, and Impeccable's finish reviewer gets the captures. Fariz reviews the
  result before merge. *(call)*
- Branch `feat/web-inertia-svelte` in a worktree. Commits stay small and
  page by page, in this order:
  1. wiring
  2. shell
  3. Recap
  4. Home
  5. Record/Edit
  6. Scan
  7. Download
  8. Landing/Login/Error
  9. Admin
  10. removal of `html/template` views, htmx, Tailwind
  11. docs
- Each step leaves the suite green. Until a page is migrated, its old
  template keeps serving it. *(call)*
- Merge to `main` only with Fariz's approval; no push without his
  per-push approval.

## Left to the builder

- Exact component breakdown, prop struct names, and file names within the
  folders above.
- The guilloche drawing (CSS or a tiny inline SVG), as long as it stays
  faint and costs no request.
- Dark-mode values for the new tokens, within the contrast rule.
- How the stamp scales on phone (it may move into the closing row).
