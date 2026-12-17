# Web frontend: Inertia + Svelte 5 "passbook" Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Every web page of `backend/` (user + admin) is rendered by Inertia with Svelte 5 pages in the Bank passbook design. html/template views, htmx and Tailwind are removed. URLs, guards and behaviour stay as they are, and the JSON API is untouched.

**Architecture:** `inertia.Middleware` joins the `web` group after `auth.Session`. Each GET handler returns `inertia.Render("<Page>", props)` with typed prop structs. POST handlers keep their logic and redirect. Svelte 5 pages live in `backend/resources/js/pages/` and are bundled by Vite into `public/build/`, rendered client-side only. Pages move one at a time, so until the removal task, unmigrated pages keep the old `layout.html` + `/app.css`.

**Tech Stack:** Laravel Go v0.3.0 (`go.laravel.com/inertia`, `vite`, `webtest`), Svelte 5 (runes, `lang="ts"`), `@inertiajs/svelte` (Inertia v3 client), Vite + `@sveltejs/vite-plugin-svelte` + `laravel-vite-plugin`, `svelte-check`, `@lucide/svelte`, `@fontsource-variable/archivo`, `@fontsource/doto`.

**Spec:** `docs/superpowers/specs/2026-12-17-web-inertia-svelte-passbook-design.md`. The visual contract is `.impeccable/surfaces/backend-resources-js-pages-recap-svelte.md` and the chosen sketch is `.impeccable/mocks/decision/assigned.html`; read both before any UI task.

## Global Constraints

- All commands run in the dev container from `backend/`: `docker compose run --rm app <cmd>` (HOST_UID/GID are in `backend/.env`). Nothing runs on the host.
- Read the framework docs only from `/gocache/mod/go.laravel.com@v0.3.0/docs/` (`inertia.md`, `vite.md`, `testing.md`) inside the container.
- Before every commit, all of these are clean or green:
  - `go vet ./...`
  - `gofmt -l .` (no output)
  - `go test -count=1 ./...`
  - `npx svelte-check` (0 errors)
  - `npm run build`
- Until Task 9, `npm run css` must also run before `go test`.
- Contract goldens (`tests/feature/contract_test.go`, `testdata/contract/`) and every `/api/*` test stay green with **no edits**. Android is not touched.
- Page files: `backend/resources/js/pages/<Name>.svelte`. `AssertInertia` checks that the file exists.
- English UI copy, using the vocabulary in `design/04-patterns.md`. Indonesian only in data-domain strings: route paths, field names, and Rupiah output from `backend/rupiah`.
- Money display strings come from the server (`rupiah.Format`). The client never formats Rupiah.
- Palette, light mode:

  | Token | Value |
  |---|---|
  | cover | `#3A1E86` |
  | ground | `#F4F1FB` |
  | sheet | `#FBFAFE` |
  | ink | `#1D1638` |
  | soft | `#5E5578` |
  | rule | `#D9D2EC` |
  | out | `#C13A63` |
  | in | `#1E7A6C` |
  | brand (buttons/focus) | `#6D3FD4` |

  Dark mode: ground and sheet go deep violet-black, the rail stays cover violet, out/in use `#F093B1` / `#57C7B4`. Text contrast is ≥ 4.5:1 in both modes.
- Colors come only from `--w-*` custom properties defined in `resources/css/tokens.css`. Category hues are the one allowed exception.
- Form rules:
  - no card boxes and no box-shadows on content;
  - rules are 1 device pixel (`border-width: 1px` with `@media (min-resolution: 2dppx)` → `0.5px`);
  - 4px baseline (every spacing value is a multiple of 4);
  - at most two type sizes per region;
  - amounts right-aligned with `font-variant-numeric: tabular-nums`;
  - at most one rubber stamp per page.
- Fonts: Archivo (variable) for text and display. Doto for amounts and dates in statement rows, the stamp, and the month-net display. Self-hosted via fontsource imports, Latin subset only, never a CDN.
- Tap targets ≥ 44px. 40px is allowed only for dense inline-edit inputs in admin.
- Motion: one easing curve `cubic-bezier(.2,.7,.2,1)` (copy it from `resources/css/styles.css`'s keyframes), ≤ 200ms, and nothing at all under `prefers-reduced-motion`.
- Budget, measured on `npm run build` output:
  - initial JS ≤ 70 KB gzip
  - CSS ≤ 20 KB gzip
  - ≤ 2 font files
- Theme: before first paint, the boot script in `app.html` reads `localStorage("w-theme")`, falls back to `prefers-color-scheme`, and sets `html.dark` + `color-scheme`.
- Every migrated page is checked by the controller in the T3 preview at 1440×900 and 390×844, light and dark. The implementer reports that the page builds and that its tests pass.
- Guards stay scoped by route group, never global. `/healthz`, `/up`, `/unduh/apk`, `/photo/{id}`, `/api/*` keep their exact current responses.
- Commits: small, imperative (`feat(web): …`, `ui: …`, `test: …`), no AI attribution, never push.

## Review Focus

1. **Unmatched `/api/...` URLs and API errors.** They must still answer exactly as today (`{"error":…}` JSON). The new Inertia fallback route must never render the `Error` page for them. Owned by Task 1.
2. **A signed-out user mid-session.** An Inertia visit (`X-Inertia: true`) to a guarded page lands on `/login` as the `Login` page (or the old login HTML before Task 7), never as a broken JSON response. Owned by Task 1 and re-asserted in Task 7.
3. **An empty month** (new user or future month). The Recap renders with zero entries and a zero closing, with no division by zero in category bars, and Home's month-so-far shows zeros. Owned by Tasks 2/3/4.
4. **A regular user opening `/admin/*` by Inertia visit.** They get the same status as today, rendered through the Inertia `Error` page and not raw HTML. Owned by Task 8.
5. **A failed save of a scanned slip.** When the prefilled slip fails validation on `POST /trx`, the user returns to `/scan` with errors, the draft is kept in the page's local state, and the photo link is kept. Owned by Task 6 (server test + preview check).

---

### Task 1: Inertia + Vite wiring, Error page, fallback

**Files:**
- Create:
  - `backend/package.json` (rewrite scripts and devDeps)
  - `backend/vite.config.ts`
  - `backend/tsconfig.json`
  - `backend/svelte.config.js`
  - `backend/resources/js/app.ts`
  - `backend/resources/js/pages/Error.svelte`
  - `backend/resources/views/app.html`
  - `backend/bootstrap/share.go`
- Modify:
  - `backend/bootstrap/app.go` (append middleware)
  - `backend/routes/web.go` (fallback route)
  - `backend/compose.yaml` (`vite` service)
  - `backend/docker/Dockerfile` (build stage runs `npm run build` after `npm run css`)
  - `backend/.gitignore` (`/public/build`, `/public/hot`)
- Test: `backend/tests/feature/inertia_test.go`

**Interfaces:**
- Produces:
  - `bootstrap.share(r *web.Request) (inertia.Props, error)`, which returns `"auth.user"`: `null` for guests, or `{id, username, name, is_admin}`, and `"appName": "Wangku"`.
  - Every page receives `auth.user` and `flash.toast` (string, optional).
  - The `Error` page props are `error.status` and `error.message`.
  - `resources/js/app.ts` resolves `./pages/**/*.svelte` with `import.meta.glob` (eager: false).

- [ ] **Step 1: Write the failing tests** in `tests/feature/inertia_test.go`:
  - `TestUnknownWebURLRendersTheErrorPage`: `tests.New(t).Get("/nope").AssertStatus(404).AssertInertia("Error").AssertProp("error.status", 404)`.
  - `TestUnknownAPIURLStaysJSON`: record the current status and body of `GET /api/nope` (and the same request with `Accept: application/json`) by running it on `main` first. Hard-code exactly what it returns today and assert it unchanged.
  - `TestHealthzAndUpUnchanged`: `/healthz` returns `{"ok":true}` with no Set-Cookie; `/up` returns 200.
  - `TestInertiaVisitAsGuestGoesToLogin`: `client.WithHeader("X-Inertia","true").Get("/rekap")` returns a redirect (302/303) whose Location is `/login`.
  - `TestSharedAuthUserForSignedInPages`: placeholder that Task 3 fills. Here only assert that `Error` for a signed-in user carries `auth.user.username` == `"budi"` (use `webUser(t, "budi")` then `Get("/nope")`).
- [ ] **Step 2: Run them.** `docker compose run --rm app go test -count=1 ./tests/feature -run 'Unknown|Healthz|InertiaVisit|SharedAuth'`. Expected: the Error/shared tests FAIL (no Inertia), and the API/healthz tests PASS (baseline).
- [ ] **Step 3: npm.**
  - Remove nothing yet; keep `tailwindcss` and the `css` script.
  - Add devDeps: `svelte@5`, `@inertiajs/svelte` (v3), `vite`, `@sveltejs/vite-plugin-svelte`, `laravel-vite-plugin`, `typescript`, `svelte-check`, `@tsconfig/svelte`, `@lucide/svelte`, `@fontsource-variable/archivo`, `@fontsource/doto`.
  - Scripts: `"dev": "vite"`, `"build": "vite build"`, `"check": "svelte-check --tsconfig ./tsconfig.json"`.
  - Run `docker compose run --rm app npm install <deps> -D` so `package-lock.json` updates in the container.
- [ ] **Step 4: Vite and root view.**
  - `vite.config.ts`:
    - `laravel({ input: ['resources/js/app.ts'], refresh: false })` + `svelte()`;
    - `server.host: '0.0.0.0'`, `server.port: 5173`, `server.hmr.host: 'localhost'`.
  - `app.html`:
    - `<html lang="en">`, the theme boot script (copy the logic from `layout.html`'s current boot script), `{{vite "resources/js/app.ts" (print "resources/js/pages/" .Component ".svelte")}}`, `{{.Head}}`;
    - body `{{.Body}}`.
  - `app.ts`: `createInertiaApp` with `resolve` via glob and `setup` mounting with Svelte 5 `mount`, and a progress bar color of `#6D3FD4`.
- [ ] **Step 5: Middleware.**
  - In `bootstrap/app.go`, after the `auth.Session` append, add `m.Web.Append(inertia.Middleware{Share: share, ErrorPage: "Error"})`.
  - In `routes/web.go`, add a fallback route as `inertia.md` "Error pages" shows. It must not answer `/api/*`; if the framework's fallback is global, the handler returns the API's current not-found response for paths under `/api/`.
- [ ] **Step 6: `Error.svelte`.**
  - A minimal page: status in Doto, the message, and a link to `/`.
  - Tokens are not ready yet, so inline the two colors via CSS variables with fallback values (Task 3 replaces this).
- [ ] **Step 7: Compose and Docker.**
  - Add a `vite` service to `compose.yaml`: same image, user and volumes as `app`, command `["npm","run","dev"]`, port `5173:5173`.
  - In the Dockerfile build stage, run `npm run css && npm run build && go build …`; `public/build` is copied with `public/`.
- [ ] **Step 8: Run everything.** `docker compose run --rm app sh -c 'npm run css && npm run build && npx svelte-check && go vet ./... && test -z "$(gofmt -l .)" && go test -count=1 ./...'`. Expected: all green, the new tests PASS, and the goldens are untouched.
- [ ] **Step 9: Commit.** `feat(web): wire Inertia + Svelte 5 + Vite with an Error page`

### Task 2: Month statement data (running balance)

**Files:**
- Modify: `backend/transactions/service.go`
- Test: `backend/transactions/service_test.go`

**Interfaces:**
- Produces:
  - `transactions.Statement(ctx context.Context, userID, month string) (StatementPage, error)`
  - `type StatementEntry struct { ID, Tanggal, Title, Pihak, Dompet, Arah string; Amount, Balance int64 }`. Nil `*string` becomes `""`. Title falls back to the category name, then to `"Untitled"`.
  - `type StatementPage struct { Entries []StatementEntry; Out, In, Net int64 }`

- [ ] **Step 1: Failing tests:**
  - `TestStatementOrdersOldestFirstWithRunningBalance`:
    - create, in `2026-12`: in 750000 on `2026-12-03`, out 210000 on `2026-12-05`, out 450000 on `2026-12-14`, in 8500000 on `2026-12-15`.
    - Assert `Balance` sequence `750000, 540000, 90000, 8590000`; `Out == 660000`, `In == 9250000`, `Net == 8590000`.
  - `TestStatementTiesOnTheSameDayFollowCreatedAt`: two rows on the same `tanggal` with `created_at` `…:00.100Z` and `…:00.200Z`. The earlier one comes first, whatever the insert order.
  - `TestStatementSkipsDeletedAndOtherMonthsAndUsers`: a deleted row, a `2026-11-30` row and another user's row are all excluded.
  - `TestStatementOfAnEmptyMonth`: `Entries` is an empty non-nil slice, and all totals are 0.
- [ ] **Step 2: Run.** `go test -count=1 ./transactions -run Statement`. Expected: FAIL (undefined).
- [ ] **Step 3: Implement `Statement`.** Use `inMonth(userID, month).OrderBy("tanggal").OrderBy("created_at")`; load the category names for the title fallback in one query; accumulate the balance as signed amounts (in +, out −).
- [ ] **Step 4: Run.** Expected: PASS. Then run the full suite.
- [ ] **Step 5: Commit.** `feat: month statement with running balance for the recap`

### Task 3: Passbook tokens, shell, and the Recap page

**Files:**
- Create:
  - `backend/resources/css/tokens.css` (all `--w-*` properties, light + `:root.dark`)
  - `backend/resources/css/base.css` (reset, font faces via fontsource imports, body type, focus ring, reduced-motion)
  - `backend/resources/js/layouts/Shell.svelte` (cover rail with guilloche; phone cover band + bottom nav; theme toggle; logout form; flash toast)
  - `backend/resources/js/components/Statement.svelte`
  - `backend/resources/js/components/Stamp.svelte`
  - `backend/resources/js/components/MonthStepper.svelte`
  - `backend/resources/js/components/CategoryList.svelte`
  - `backend/resources/js/components/Button.svelte` (primary/secondary, ≥44px)
  - `backend/resources/js/lib/types.ts` (shared prop types)
  - `backend/resources/js/pages/Recap.svelte`
- Modify:
  - `backend/handlers/web/rekap/rekap.go` (render Inertia, add the statement)
  - `backend/resources/js/app.ts` (import the CSS, default layout = Shell for signed-in pages)
  - `backend/resources/js/pages/Error.svelte` (move to tokens)
  - `design/06-web.md` (new "Passbook system" + "Shell" + "Recap" sections; mark the html/template mapping as legacy)
  - `design/02-tokens.md` (web passbook palette beside Galaxy; Android stays Galaxy)
- Delete: `backend/resources/views/rekap.html`
- Test: `backend/tests/feature/web_scanrekap_test.go` (port the recap tests)

**Interfaces:**
- Consumes: `transactions.Statement` (Task 2), and `share` (Task 1).
- Produces:
  - **Recap props:**
    - `month` (`YYYY-MM`), `monthLabel`, `prev`, `next` (`YYYY-MM` or `""`);
    - `entries[]` `{id, date, dateLabel, title, party, wallet, direction, amount, amountLabel, balance, balanceLabel}`;
    - `closing` `{out, in, net, outLabel, inLabel, netLabel}`;
    - `categoriesOut[]` / `categoriesIn[]` `{name, total, totalLabel, share}`, where `share` is 0–1 of the largest and 0 when all are 0;
    - `trend[]` (as today, plus `month` and `label` for linking).
  - **Rail items** (in `Shell.svelte`, active by path prefix):
    - Home `/`
    - Record `/baru`
    - Scan `/scan`
    - Recap `/rekap`
    - Get the app `/unduh`
    - Admin `/admin`, admins only
  - **Shell components** reused by Tasks 4–8: `Statement`, `Stamp`, `Button`, `MonthStepper`.

- [ ] **Step 1: Port the recap tests to Inertia.**
  - Replace every HTML assertion in the recap tests of `web_scanrekap_test.go` with `AssertInertia("Recap")` + `AssertProp` on the equivalent prop: month label, prev/next, category totals and labels, trend.
  - Add `TestRecapStatementProps`: seed the four rows from Task 2's first test and assert
    - `entries.0.balanceLabel` == `rupiah.Format(750000)`;
    - `closing.net` == 8590000;
    - `entries` has length 4.
  - Add `TestRecapOfAnEmptyMonth`: `/rekap?bulan=2030-01` (use the query param name the handler reads today) gives `entries` length 0, `closing.net` 0, and every `share` 0.
  - Fill in `TestSharedAuthUserForSignedInPages` from Task 1: `/rekap` gives `auth.user.username` == `"budi"`.
- [ ] **Step 2: Run.** Expected: FAIL (still HTML).
- [ ] **Step 3: Handler.** Keep the existing month parsing, totals and trend code. Build the typed `Props` struct with JSON tags matching the names above, and `return inertia.Render("Recap", props)`. The hue classes for Tailwind go away; send a hue index `0–6` per category instead, and map it in CSS to the seven existing hues.
- [ ] **Step 4: UI.** Build tokens, base, Shell and Recap to the direction contract and the sketch. Desktop composition:
  - rail 232px;
  - main padding 32/48;
  - 2-column grid `1fr 360px`, gap 48;
  - statement rows 40px;
  - closing row 64px;
  - stamp lower-right of the sheet.

  Phone (< 900px):
  - the rail becomes a 56px cover band on top plus a bottom nav (safe-area padded);
  - the margin column moves above the statement;
  - each row becomes two lines (title · party over dateLabel + amount; balance right).

  The trend strip sits below the statement and links each month. Run `npm run build` and check the gzip sizes against the budget.
- [ ] **Step 5: Run.** The full check command from Task 1 Step 8. Expected: green.
- [ ] **Step 6: Commit.** `feat(web): recap as a passbook statement in Svelte`

### Task 4: Home and Landing (`/`)

**Files:**
- Modify: `backend/handlers/web/home/home.go`
- Create:
  - `backend/resources/js/pages/Home.svelte`
  - `backend/resources/js/pages/Landing.svelte`
- Delete:
  - `backend/resources/views/home.html`
  - `backend/resources/views/landing.html`
- Test: `backend/tests/feature/web_home_test.go`
- Docs: `design/06-web.md` (Home + Landing anatomy)

**Interfaces:**
- Consumes: Shell, `Statement`, `Button` (Task 3).
- Produces:
  - `Landing` props: none beyond shared.
  - `Home` props:
    - `monthLabel`, and `summary` `{out, in, net, outLabel, inLabel, netLabel}`;
    - `entries[]`, the same shape as Recap entries but newest first, without balance; keep today's list length;
    - any other values the current home view shows (keep each one).

- [ ] **Step 1: Port** each test in `web_home_test.go`. The guest `/` asserts `AssertInertia("Landing")`; signed in asserts `AssertInertia("Home")` + props for every value the old test checked in HTML. Add `TestHomeOfAnEmptyMonth` (zeros, empty entries).
- [ ] **Step 2: Run.** Expected: FAIL.
- [ ] **Step 3: Handler** renders `Landing` for guests and `Home` with the props above.
- [ ] **Step 4: UI.**
  - Landing: the passbook cover full-bleed, with the wordmark, one line of copy (reuse the current landing copy) and a Sign in button. No shell.
  - Home: this month's open page. Month-so-far figures at top, then two primary actions (Record, Scan receipt), then the latest entries as statement rows. Entries link to `/trx/{id}/edit`.
  - Any htmx behaviour in `home.html` becomes an Inertia link or form with the same effect.
- [ ] **Step 5: Run** the full check. **Step 6: Commit** `feat(web): home and landing in Svelte`

### Task 5: Record / Edit / Delete slip (`/baru`, `/trx/*`)

**Files:**
- Modify: `backend/handlers/web/trx/{trx.go,form.go,input.go}`
- Create:
  - `backend/resources/js/components/Slip.svelte` (shared transaction form)
  - `backend/resources/js/components/ConfirmDialog.svelte`
  - `backend/resources/js/pages/Trx/Create.svelte`
  - `backend/resources/js/pages/Trx/Edit.svelte`
- Delete:
  - `backend/resources/views/form.html`
  - `backend/resources/views/components/tx_form.html`
- Test: `backend/tests/feature/web_form_test.go`
- Docs: `design/06-web.md` (Slip anatomy, input recipe)

**Interfaces:**
- Produces:
  - `Slip` props: `{ action: string, values: TxValues, categories: {id,name,arah}[], wallets: string[], photoId?: string, submitLabel: string }`.
  - `TxValues` uses the exact form field names the handlers read today (`arah`, `tanggal`, `amount`, `title`, `pihak`, `dompet`, `catatan`, `kategori_id`, `photo`, …); copy them from `input.go`.
  - Scan (Task 6) reuses `Slip`.
  - Validation errors arrive in `errors.<field>`.
  - Success redirects as today with `inertia.Flash(r, "toast", "<current success copy>")`.

- [ ] **Step 1: Port tests.**
  - GETs: `AssertInertia("Trx/Create")` / `("Trx/Edit")` plus value props.
  - POST success: same redirect + DB assertions + `AssertFlash("toast", …)` on the next page.
  - POST invalid: redirect back + session errors. Use the framework's assertion for validation errors from `testing.md`.
  - Edit of another user's transaction: same status as today.
  - Delete: same redirect and tombstone as today.
  - Keep a test that a POST without a CSRF token is refused (419 or the current status).
- [ ] **Step 2: Run.** Expected: FAIL.
- [ ] **Step 3: Handlers.** GETs render Inertia. POST handlers swap any re-render-on-error for `web.Fail(err)` / `web.Invalid(...)` and keep trimming exactly where it is today.
- [ ] **Step 4: UI.**
  - The slip is one ruled form, with no card. Direction is an Out/In segmented control. The amount is set in Doto at display size.
  - Inputs are ≥ 44px on the sunken fill (`--w-sunken`) with hairline rules and errors under each field.
  - Delete opens `ConfirmDialog` (native `<dialog>`, focus trapped, Esc closes).
- [ ] **Step 5: Run** the full check. **Step 6: Commit** `feat(web): record and edit as a passbook slip`

### Task 6: Scan (`/scan`, `/scan-upload`)

**Files:**
- Modify: `backend/handlers/web/scan/scan.go`
- Create: `backend/resources/js/pages/Scan.svelte`
- Delete: `backend/resources/views/scan.html` (including the `scan.result` / `scan.problem` fragments)
- Test: `backend/tests/feature/web_scanrekap_test.go` (scan tests)
- Docs: `design/06-web.md` (Scan anatomy)

**Interfaces:**
- Consumes: `Slip` (Task 5).
- Produces:
  - `POST /scan-upload` keeps its upload limit and route timeout. It reads the receipt and stores the photo as today, then calls `inertia.Flash(r, "draft", draft)`, where `draft` has the same field names as `TxValues` plus `photoId`, `items[]` and `warnings[]` as today's prefill shows. It then redirects to `/scan`.
  - On failure (AI not configured, timeout, unreadable receipt), it returns `web.Invalid("photo", "<current problem copy>")`, so the error lands in `errors.photo` on `/scan`.
  - `Scan` page props are `categories` and `wallets` (for the slip); the draft arrives in `flash.draft`.

- [ ] **Step 1: Port tests.**
  - Rewrite `TestScanUploadPrefillsTheForm` and its siblings: `webScan(...)` redirects to `/scan` with `AssertFlash("draft.pihak", "INDOMARET")`, `draft.amount` 29395, the first item's name `"AQUA 600ML"`, `draft.dompet` `"QRIS"`, `draft.tanggal` `"2026-11-05"`, and `draft.photoId` equal to the stored photo's id.
  - Problem cases assert the session error on `photo` with today's copy.
  - Add `TestScannedSlipValidationFailureKeepsThePhoto` (Review Focus 5): post `/trx` with the draft's `photo` id and a missing amount, with Referer `/scan`. Assert a redirect back to `/scan` with an error on the amount field, and the photo row still present and unlinked.
- [ ] **Step 2: Run.** Expected: FAIL.
- [ ] **Step 3: Handler** as specified in Interfaces.
- [ ] **Step 4: UI.**
  - Upload state: a slip with the camera/file input (≥ 44px) and upload progress from the Inertia form helper.
  - Review state: the receipt photo (`/photo/{id}`) clipped beside the prefilled `Slip`, and a "Scan another" link.
  - On receiving `flash.draft`, the page copies it into local `$state` and keeps it until a save succeeds or the user picks "Scan another", so the slip survives a validation-error round trip (preserved state). A full refresh returns to the upload state.
- [ ] **Step 5: Run** the full check. **Step 6: Commit** `feat(web): scan a receipt into a prefilled slip`

### Task 7: Login, logout, Download

**Files:**
- Modify:
  - `backend/handlers/web/login/login.go`
  - `backend/handlers/web/unduh/unduh.go`
- Create:
  - `backend/resources/js/pages/Login.svelte`
  - `backend/resources/js/pages/Download.svelte`
- Delete:
  - `backend/resources/views/login.html`
  - `backend/resources/views/unduh.html`
- Test: `backend/tests/feature/web_auth_test.go` (+ the unduh tests wherever they live)
- Docs: `design/06-web.md`

**Interfaces:**
- Produces:
  - `Login` props: `{ username?: string }` (old input).
  - `Download` props: what `unduh.html` shows today (version, size label, download URL `/unduh/apk`, and the "not uploaded yet" state).
  - `/unduh/apk` stays a plain file download. The link uses a normal `<a href>`, not an Inertia link.

- [ ] **Step 1: Port tests.**
  - Login success and failure keep today's statuses, throttling (`loginthrottle`), redirect targets and messages. The failure message goes to `errors.username`, or wherever today's copy shows.
  - Logout still requires POST + CSRF.
  - Inactive users are refused as today.
  - Re-assert Review Focus 2 against the new `Login` component: an Inertia visit to `/rekap` as a guest ends on `Login`.
- [ ] **Step 2: Run.** Expected: FAIL. **Step 3:** handlers.
- [ ] **Step 4: UI.**
  - Login: the passbook cover with the sign-in form set as the account-holder block. No shell.
  - Download: a plain notice page inside the shell.
- [ ] **Step 5: Run** the full check. **Step 6: Commit** `feat(web): login and download in Svelte`

### Task 8: Admin (dashboard, users, categories, settings, APK)

**Files:**
- Modify: `backend/handlers/admin/{dashboard,users,passwords,activation,kategori,settings,apk}/*.go`
- Create:
  - `backend/resources/js/pages/Admin/Dashboard.svelte`
  - `backend/resources/js/pages/Admin/Users.svelte`
  - `backend/resources/js/pages/Admin/Categories.svelte`
  - `backend/resources/js/pages/Admin/Settings.svelte`
  - `backend/resources/js/pages/Admin/Apk.svelte`
- Delete: `backend/resources/views/admin/*.html`
- Test: `backend/tests/feature/admin_test.go`, `gate_test.go`
- Docs: `design/06-web.md` (Admin: teller's ledger)

**Interfaces:**
- Produces: one page per GET with the data each view shows today. POSTs keep their redirects and gain `inertia.Flash(r, "toast", …)` with today's success copy.
- Settings never sends the stored Ollama API key back as a prop. Send `hasKey: bool` and keep the existing "leave blank to keep" behaviour, with a test.

- [ ] **Step 1: Port tests**, all 20 admin tests plus the gate tests.
  - Add `TestAdminAsRegularUserByInertiaVisit` (Review Focus 4): `X-Inertia: true` GET `/admin` as a regular user gets today's status and renders through `AssertInertia("Error")` when that status is an error, or the same redirect as today.
  - Add `TestSettingsNeverSendsTheAPIKey`: `AssertPropMissing("settings.apiKey")` (use the prop path the page uses) and `AssertProp("settings.hasKey", true)`.
- [ ] **Step 2: Run.** Expected: FAIL. **Step 3:** handlers.
- [ ] **Step 4: UI.**
  - The same shell, with an Admin group in the rail, in the same passbook system at a denser setting.
  - Users and categories are ledger tables with inline edit rows (40px dense inputs allowed).
  - APK upload uses the Inertia form with progress and keeps its 128 MB limit.
- [ ] **Step 5: Run** the full check. **Step 6: Commit** `feat(web): admin as the teller's ledger in Svelte`

### Task 9: Remove html/template, htmx and Tailwind

**Files:**
- Delete:
  - `backend/resources/views/layout.html` and every remaining `.html` view except `app.html`
  - `backend/resources/views/failed.html`, if nothing renders it any more; check first (`grep -rn "failed" handlers routes bootstrap`)
  - `backend/public/htmx.min.js`, `backend/public/lucide.min.js`
  - `backend/tailwind.config.js`, `backend/resources/css/styles.css`
  - the `tailwindcss` devDep and the `css`/`css:watch` scripts
- Modify:
  - `backend/bootstrap/app.go`: drop `ViewFuncs` if unused, and `Head` if unused by `app.html`
  - `backend/.gitignore`: drop `/public/app.css`
  - `backend/docker/Dockerfile`: the build stage runs only `npm run build`
  - `backend/tests/feature/statics_test.go`
  - `CLAUDE.md`, `backend/CLAUDE.md`/`backend/AGENTS.md` (whichever mention `npm run css`/Tailwind), `backend/README.md`
- Test: `backend/tests/feature/statics_test.go`

- [ ] **Step 1: Rewrite the statics tests.**
  - `TestStaticAssetsArePublic` builds first (the test runs after `npm run build`). It reads `public/build/manifest.json`, then requests the `file` of the `resources/js/app.ts` entry and its first `css` entry, expecting 200 and `javascript` / `text/css`, both as a guest and as a signed-in regular user.
  - Assert that `/app.css`, `/htmx.min.js`, `/lucide.min.js` are now 404.
- [ ] **Step 2: Run.** Expected: FAIL (old files still exist).
- [ ] **Step 3: Delete and modify** as listed. Update `CLAUDE.md`:
  - "`public/app.css` … `npm run css`" becomes "`public/build` is gitignored; `docker compose run --rm app npm run build` before `go test`; `docker compose up` also starts the `vite` dev server";
  - "Galaxy theme: … `w-*` tokens … Tailwind" becomes "colors come from `--w-*` custom properties in `resources/css/tokens.css`".
- [ ] **Step 4: Run** the full check, and also `docker compose -f compose.prod.yaml build` to prove the production image builds. Expected: green, with the image built.
- [ ] **Step 5: Commit.** `chore(web): drop html/template views, htmx and Tailwind`

### Task 10: Design docs final pass

The controller runs the Impeccable finish review and documenter separately; this task covers only the repo docs.

**Files:**
- Modify:
  - `design/06-web.md` (full rewrite: tokens, shell, every page's anatomy, build mechanics; remove the drift table rows that no longer apply)
  - `design/03-components.md` and `design/04-patterns.md` (web entries where the web now differs from Galaxy: no cards, hairlines, slip inputs, stamp)
  - `design/README.md` (one line: the web uses the passbook system, Android Galaxy)

- [ ] **Step 1:** Write the docs from the shipped code. Every token value in `06-web.md` must match `tokens.css`; check with `grep`.
- [ ] **Step 2:** Run the full check, which must stay green.
- [ ] **Step 3: Commit.** `docs(design): the web passbook system`
