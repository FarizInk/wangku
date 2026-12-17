# 06 — Web mapping

The web app is the Laravel Go backend (`backend/`). It is moving page by page
from server-rendered `html/template` + htmx + Tailwind (the Galaxy mapping,
now **legacy**) to **Inertia + Svelte 5** in the **passbook** system below.
Migrated pages: Error, Recap, Home, Landing, Record / Edit (the slip). Until the removal step, unmigrated pages keep
`layout.html` + `/app.css` and the legacy sections further down still apply
to them.

## Passbook system (Inertia + Svelte pages)

The month reads like a printed page of a bank passbook. Tokens are listed in
`02-tokens.md` ("Web: passbook"); this section says how they are built.

| Piece | Implementation |
|---|---|
| tokens | `--w-*` custom properties in `backend/resources/css/tokens.css` (`:root` + `:root.dark`) — **every colour comes from a token**; category hues are `--w-hue-0…6` |
| base | `backend/resources/css/base.css`: fonts, reset, body type (Archivo 15/20, `tabular-nums`), focus ring, `::selection`, `.figures`, `.sr-only`, reduced motion |
| fonts | self-hosted through Vite, Latin only, **two files**: Archivo variable (`wdth` + `wght`, text and display) and Doto 800 (dot-matrix figures). Never a CDN |
| components | `backend/resources/js/components/` — `Statement`, `Stamp`, `MonthStepper`, `CategoryList`, `Button` (primary, secondary, danger), `Slip`, `ConfirmDialog` |
| layout | `backend/resources/js/layouts/Shell.svelte`, the default layout for every page whose `auth.user` is set (`app.ts` `layout` callback) |
| styles | component-scoped `<style>` in each `.svelte` file, reading tokens; no utility classes |

Form rules (all pages):

- No card boxes and no shadows on content. The only bordered surface is the
  statement **sheet** (hairline, 4px radius) — it is the page of the
  passbook, not a card.
- Rules are one device pixel: `--w-hair` is `1px`, `0.5px` at ≥ 2dppx. Under
  a section heading the rule is `ink`; between rows it is `rule`.
- 4px baseline: every spacing value is a multiple of 4.
- At most two type sizes per region. As built: the statement sheet is 15
  (titles, every figure and date, closing figures) + 13 (header strip,
  column heads, party · wallet, closing label, note); the month-net block
  is 15 + the display figure; category lists and the trend strip are
  13 + 15 / 13 only; the rail is 22 (wordmark) + 15; the bottom nav 12;
  the stamp 13 + 20; Home's totals block 13 + 15; the Landing cover the
  wordmark (64–160px) + 15.
- Amounts and dates set in `.figures` (Doto 800, tabular, right-aligned in
  columns). Statement cells drop the repeated `Rp` of the server's label
  visually (the sheet header says "amounts in Rp"; screen readers get the
  full label). Display figures (month net, stamp, categories) keep `Rp`.
- Money labels always come from the server (`rupiah.Format`); the client
  never formats Rupiah.
- One rubber stamp per page at most (`Stamp`): rotated −5°, double border in
  `--w-stamp`, full ink with multiply blend in light, 85% opacity in dark
  (its 13px words stay ≥ 4.5:1 in both).
- Section headings: 13px / 700, uppercase, +0.12em, `ink` rule below. No
  kicker or eyebrow labels above headings.
- Tap targets ≥ 44px (`--w-tap`).
- Motion: one curve `--w-ease` = `cubic-bezier(0.22, 1, 0.36, 1)` (the
  keyframes' curve in `styles.css`), ≤ 200ms
  (`--w-fast` 160, `--w-base` 200): hover fills, the category-bar wipe, the
  toast rise. Nothing moves under `prefers-reduced-motion`.

Theme: the boot script in `resources/views/app.html` reads
`localStorage("w-theme")` before paint, falls back to
`prefers-color-scheme`, and sets `html.dark` + `color-scheme`. The Shell's
toggle flips the class and stores the explicit choice.

## Shell (passbook cover)

`Shell.svelte` frames every signed-in page; guests (landing, login, a
guest's error page) get the bare page.

- **Desktop (≥ 900px):** a 232px cover rail, sticky full height, `cover`
  violet with a faint guilloche (two repeating radial gradients in
  `cover-ink` at 16% opacity, masked to fade out by 70% of the height — CSS
  only, no request). Wordmark "Wangku" (22px / 800, width 112%). Nav rows
  44px, 15px / 600, 18px Lucide icons: Home `/`, Record `/baru`, Scan
  receipt `/scan`, Recap `/rekap`, Get the app `/unduh`; admins also get
  Admin `/admin` below a hairline. The active row (path prefix; `/` only
  exact) is a **sheet-coloured tab** (`--w-tab` / `--w-tab-ink`). Bottom
  cluster above a `cover-rule` hairline: theme toggle, Log out (a plain
  form posting `/logout` with the token from `<meta name="csrf-token">`),
  "Signed in as …". Main column padding 32 / 48.
- **Phone (< 900px):** the cover folds into a 56px band on top (wordmark;
  Admin for admins, theme, log out as 44px icon buttons) and a bottom nav
  of the five rows (icon + short label 12px, 48px tall, safe-area padded),
  active row again a sheet tab. Main padding 20 / 16, with room for the nav.
- Rail links are plain anchors while pages are still html/template (an
  Inertia visit can't land on them); Inertia `Link`s are used between
  migrated pages (month stepper, trend strip).
- Flash: the toast reads `page.flash.toast` (Inertia flash, not a prop),
  `role="status"`, ink hairline on `sheet`, dismiss button, gone after 5s.

## Recap (`/rekap`, `Recap.svelte`)

Props (`handlers/web/rekap`): `month`, `monthLabel` ("December 2026"),
`prev`/`next`, `entries[]`, `closing`, `categoriesOut[]` / `categoriesIn[]`
(`share` 0–1 of the largest, 0 when all are 0; `hue` 0–6), `trend[]`.

- **Top row (44px):** `MonthStepper` (two 44px hairline buttons + the month
  title 28px / 700, width 90%) left; Record (primary `Button`) right. On
  phones Record lives in the bottom nav only.
- **Grid:** `1fr 360px`, gap 48 (300px / 32 between 900 and 1200px). Phone:
  one column, the margin column first.
- **Statement sheet** (`Statement`): header "Statement" + "N entries ·
  amounts in Rp" over an `ink` rule; column heads Date · Entry · Out · In ·
  Balance (13px caps, `soft`); rows 40px with date (`soft` figures), title
  and figures at 15px, party · wallet 13px `soft`, Out in `out`, In in
  `in`, running balance (`out` when negative). Figure and date columns
  shrink to their content (`width: 1%`); Entry takes the rest. Each row opens `/trx/{id}/edit`. Short
  months are padded with blank ruled lines to four. The last row's rule is
  `ink`; the closing row (64px) holds "Closing balance", total out, total
  in, and the net, all at 15px; the net is ruled off with a double rule (a
  ledger total), not a larger size. One band under it carries the note "The
  balance runs from Rp 0 on the first of the month." left and the
  **stamp** right ("Kept" or "Overspent", the signed net, "Dec 2026"), its
  top edge tucked 4px into the closing line's margin; no stamp for an
  empty month.
  Phone: each row folds into two lines (title · party / date + amount,
  balance right).
- **Margin column:** the month net at display size (Doto, 28–44px by
  container width; `in` when kept, `out` when overspent, `ink` at zero)
  under "Kept this month" / "Overspent this month" / "Net this month" (15px
  `soft`), one 15px summary sentence, then `CategoryList` "Where it went" and "Where it came
  from": name + total, a 4px bar in the category hue on a `rule` track.
- **Trend strip:** below the statement, "Six months of spending": six
  equal cells split by hairlines, each a link to that month's recap — the
  "48k" figure, a 24px bar (`bar`, the selected month `brand`), the month
  label.
- **Empty month:** "No entries this month yet." in the sheet plus blank
  lines, zero closing, net "Rp 0", "No expenses yet." / "No income yet.",
  flat trend.

## Statement variants

`Statement` is generic over its entry type (`T extends StatementEntry`);
Recap uses the defaults. Props that change it:

- `balance={false}` drops the Balance column (the sheet gets `.compact`).
- `byDay` drops the Date column and heads each day's rows with a day row
  (`<tbody>` per day, `<th scope="rowgroup">` carrying the entry's
  `dayLabel`: "Today", "Yesterday", "Thu, 5 Nov 2026"), 36px, 13px / 600
  caps `soft`, in the column heads' voice.
- `detail(entry)` is the 13px `soft` text after the title (default party ·
  wallet).
- `onremove(entry)` adds a trailing 44px delete button (Lucide `trash-2`
  16px, `soft`, `out` on hover) and lifts rows to 44px. The button sits
  above the row-wide edit link.
- `closing` assumes the full Recap columns: it renders only with the Date
  and Balance columns on and no delete column.
- Phone, compact: one line per entry (title · detail, amount right,
  delete, all centred on one line), at least 48px tall; day rows become
  13px caps bands.

## Home (`/` signed in, `Home.svelte`)

Props (`handlers/web/home`): `month`, `monthLabel` ("November 2026"),
`prev`/`next`, `summary` `{out, in, net, outLabel, inLabel, netLabel}`
(`netLabel` signed "+" when kept), `entries[]` newest first: the Recap
entry without `balance`, plus `dayLabel` and `category`. The title falls
back title → party → category → "Untitled".

- **Top row (44px):** `MonthStepper` (links `/?month=…`).
- **Grid:** as the Recap, `1fr 360px`, gap 48 (300 / 32 between 900 and
  1200px). Phone: one column with the margin column first, so the order is
  totals → actions → entries.
- **Margin column:** "Month totals" (13px caps heading over an `ink`
  rule), then three 44px ruled lines: Expenses (`out` figure), Income
  (`in`), Net (label `ink` 700; figure `in` / `out` / `ink`, ruled off with
  a double rule like the statement's closing). Labels and Doto figures
  are all 15px: there's no hero number. Under it the two actions, side by
  side and equal width: Record (primary, `/baru`) and Scan receipt
  (secondary, `/scan`).
- **Entries sheet:** `Statement` with `balance={false} byDay onremove`:
  header "Entries" + "N entries · newest first · amounts in Rp"; columns
  Entry · Out · In; detail is the party (unless it already titles the row),
  else the category. Each row opens `/trx/{id}/edit`. Delete asks "Delete
  "…"?" in a `ConfirmDialog`, then posts
  `/trx/{id}/delete` by Inertia visit; the server redirects back to the
  same month with the toast "Entry deleted.". There's no closing line and no
  stamp.
- **Empty month:** "No entries this month yet." plus blank ruled lines,
  totals at "Rp 0".

## Slip (`/baru`, `/trx/{id}/edit`, `Slip.svelte`)

Props (`handlers/web/trx`): `action`, `values` (the posted field names, all
text: `arah`, `tanggal`, `amount`, `kategori`, `kategori_baru`, `title`,
`pihak`, `dompet`, `catatan`, `photo`, `source`, `items[]` of `nama`, `qty`,
`unit_price`, `line_total`), `categories[]` (`id`, `name`, `arah`, both
directions), `wallets[]`, `photoId` (the stored receipt), `submitLabel`;
Edit adds `id`. Validation errors arrive in `errors.<field>` (`tanggal`,
`amount`, `kategori`, `kategori_baru`, `photo`, `items`, `form`); a good
save redirects Home with the toast "Entry saved.". The scan page reuses
`Slip` with its own `heading`.

The slip is one ruled form, no card and no shadow. Page title 28px / 700
(24px on phones) over a 32px gap; then a two-column grid like Home's.

- **Main column:**
  1. **Direction**: an Out | In segmented control, two 44px segments, each
     with an arrow icon (`arrow-up-right` / `arrow-down-left`). The chosen
     one takes its colour (`out` / `in`) as a 2px border, the arrow and a 10%
     tint over `sunken`; its label stays `ink` (12:1 on the tint) and colour
     is never the only cue.
  2. **Amount**: the one display figure of the page. A `sunken` band with
     `Rp` on the left and the figure right-aligned in Doto 800, 48px / 56px
     (40 / 48 on phones), coloured by the direction. The field is a text
     input with `inputmode="numeric"` that keeps digits only.
  3. Pairs of fields, 24px apart: Date | Wallet (datalist of the user's
     wallets), Category | New category, Store (From whom when In) | Title;
     then Note (2 rows). Changing direction swaps the category list and
     keeps the pick when it still exists.
  4. **Items**: "Items" in the section heading style with "Add item" at the
     right of its ink rule. Rows: name, Qty, Price, Subtotal (right-aligned
     figures) and a 44px remove button; column heads in 13px `soft`. Until
     the amount is typed by hand (or arrives filled) the rows sum into it
     (subtotal, else qty × price).
- **Margin column (360px; 300px between 900 and 1200px):** an alert line
  when a save came back with errors (icon + "Not saved." + the form-level
  messages, `out`), then Save (primary), Cancel (secondary, back to Home),
  Delete on Edit (danger, opens `ConfirmDialog`), and "Receipt attached ·
  view photo" when a photo is stored. Phone: the margin follows the fields.
- **Phone (< 600px):** pairs become one column; an item row folds into the
  name (with its remove button) over Qty, Price and Subtotal.
- **Errors:** under the field, 13px `out`; the field's rule turns `out`,
  `aria-invalid` and `aria-describedby` point at the message; after a
  rejected save focus goes to the first invalid field and the draft is kept.
- **Type:** 28 title, 13 labels and errors, 15 fields, the 48 amount.

## Scan (`/scan`, `/scan-upload`, `Scan.svelte`)

Props (`handlers/web/scan`): `categories[]` and `wallets[]`, the lists the
slip offers. The draft is not a prop: `POST /scan-upload` flashes it as
`draft` (the slip's `values`, plus `photoId`, which is also in `photo`, and
`warnings[]`) and redirects to `/scan`. A receipt the AI can't read still
gives a draft (amount 0, today) with its warning. An upload problem (no
photo, over 10MB) goes back with `errors.photo`.

- **Upload state:** the page title (28px / 700; 24px on phones), then one
  `sunken` ruled zone, a 88px label with a camera icon that is the file
  input's target (`accept="image/*"`, `capture="environment"`; the input
  stays in the page, visually hidden, for keyboards), the chosen file's
  name in `ink`. "Read receipt" (primary, 44px) stays disabled until a
  photo is chosen; a 4px `brand` bar over a `rule` track shows the upload's
  progress. Help line in 13px `soft`; `errors.photo` under the zone in 13px
  `out`, the zone's rule turning `out`.
- **Review state:** the draft is copied into page `$state`, so a save that
  comes back with errors keeps every field, item and the photo; a full
  refresh returns to the upload state. The AI's warnings sit above the
  slip (`out` alert icon, `ink` text, a `rule` underneath). The slip is the
  Slip component, titled "Scan receipt", posting `/trx` with `photo` and
  `source=scan`. In its margin column, under Save and Cancel: "Scan
  another" (secondary; drops the draft) and the receipt photo (`/photo/{id}`),
  clipped to 360px high behind a `rule` hairline and linking to the full
  image. The photo stays stored (temporary) until a save links it.

### Input recipe

Fields are a `sunken` fill (`--w-sunken`) written on a ruled line: no box
border, a one-pixel `soft` rule under the field (3:1 against the ground, so
the edge is findable), square corners. Min height 44px (`--w-tap`), padding
10 / 12, placeholder in `soft`. Label above, 13px `soft`, 4px gap. Focus turns
the rule `brand` and shows the global focus ring; invalid turns it `out`.
Select: the same field with `appearance: none` and a Lucide chevron, 40px
padding right. The segmented control and the amount band use the same
fill. Inline admin inputs keep their own 40px floor.

### ConfirmDialog

A native `<dialog>` opened with `showModal()`: focus is trapped, the page is
inert, Esc closes, a click on the backdrop closes. Width 420px (full width
minus 32px on phones), `sheet` fill, `ink` hairline, 4px radius, no shadow;
the backdrop is `ink` at 45%. Title in the section heading style over an
`ink` rule, the question in `soft`, then Cancel (takes the initial focus, so
Enter never deletes) and the danger action side by side. Rises 8px in once
(`--w-base`, `--w-ease`). Used by Home and the edit slip.

## Landing (`/` guest, `Landing.svelte`)

Props: `apkAvailable` (an APK is uploaded) besides the shared ones; no
Shell.

- Full-bleed `cover` violet (100dvh) with the rail's guilloche, masked to
  sit at the edges (radial mask, clear centre), and a `cover-rule`
  hairline frame inset 24px (12px on phones), like the embossed border of
  a passbook cover.
- Centred plate: the wordmark "Wangku" (h1, `clamp(64px, 12vw, 160px)`,
  800, width 112%, `cover-ink`), one line "Type less. Snap receipts. Know
  your money." (15px `cover-soft`, 6.6:1 on cover), then the two ways in,
  44px, wrapping and centred:
  - Sign in (`Button` to `/login`, with a chevron) as a `cover-ink` plate
    with `cover` text (9.8:1). The cover doesn't change with the theme, so
    neither does the button. Hover fills it `cover-soft`.
  - Download for Android: a plain `<a href="/unduh/apk">` (a file, not an
    Inertia page), outlined in `cover-soft` with `cover-ink` text. With no
    APK uploaded it becomes a disabled span, "Download for Android ·
    coming soon" in `cover-soft`, with a `cover-rule` outline and the title
    "The APK is not uploaded yet".
- The plate rises 8px in once (`--w-base`, `--w-ease`).

## Login (`/login`, `Login.svelte`)

Props: `username` (the old input after a rejection) besides the shared
ones; no Shell.

- The same `cover` violet, guilloche and inset hairline frame as Landing.
  A 40px "Wangku" mark (links home) sits above one sheet block, 380px max.
- The block is the account-holder block: a `sheet` panel on a `rule`
  hairline with a 4px radius, an "ACCOUNT HOLDER" caption (13px, `soft`,
  caps), then ruled fields (Username, Password) like the slip's, and a
  full-width primary Sign in button (44px). The page uses two sizes.
- A rejection (wrong password, inactive user, throttle) goes back through
  `web.Invalid` and shows its message under the fields in `out`, on
  `errors.username`; the username stays, the password is cleared.

## Download (`/unduh`, `Download.svelte`)

Props: `apkAvailable`, `sizeLabel` ("5.5 MB"), `url` (`/unduh/apk`). Inside
the Shell: the h1 "Get the app", one line of instructions and a primary
`Button` as a plain `<a href>` (the APK is a file). Without an upload it
says the app is not uploaded yet and shows no button.

## Admin (`/admin/*`, `pages/Admin/*.svelte`)

The teller's ledger: the same passbook system at a denser setting, inside
the same Shell (the rail's Admin row stays active on every admin page).
`AdminPage.svelte` frames each page: title, a hairline tab strip (Overview,
Users, Categories, Settings, APK; scrolls sideways on a phone) and the shared
ledger styles.

- Ledgers are hairline tables (`table.rows`), 13px column heads, 15px body,
  tabular figures for counts. They scroll sideways inside their own `.scroll`
  box at 390px, never the page.
- Inline-edit inputs (reset password, rename) are 40px on `sunken` fill with
  a ruled bottom edge, the one place below the 44px floor; their icon
  buttons are 44px. Each row owns its own form, so a rejection reads under
  that row (`errors.password`, `errors.nama`).
- Rejections come back as field errors (`username`, `password`, `nama`);
  successes as the Shell's toast, with the same copy as before.
- Deactivating a user asks through `ConfirmDialog`; activating does not.
- Settings never receives the saved Ollama/AI key: `hasKey` drives the
  "saved" mark and the "leave blank to keep" hint.
- APK upload is an Inertia form with a progress bar; its route keeps the
  128 MB upload limit.
- Colours only from tokens: `--w-link` marks admins, `--w-out` inactive
  accounts and errors, `--w-in` a saved key or an installed APK.

## Legacy: Galaxy mapping (html/template pages until removal)

### Where things live

| Token group | Implementation |
|---|---|
| theme colors | CSS vars `--w-*` on `:root` and `:root.dark` in `backend/resources/css/styles.css` |
| nebula | Tailwind `colors.nebula` in `backend/tailwind.config.js` (fixed scale) |
| `w-*` classes | Tailwind `colors.w` mapped to the vars — **classes never hardcode hex** |
| type scale | same Tailwind config `fontSize` + `fontFamily` (Plus Jakarta Sans via Google Fonts) |
| motion | keyframes + `.w-fade/.w-stagger/.w-icon-pop/.w-motion-sm` in `styles.css` |
| radius | `rounded-lg (12) / rounded-xl (16) / rounded-2xl (20+)` — used **only** with the token meanings |

### Token table (current values, kept in sync with 02-tokens.md)

```css
:root { color-scheme: light;
  --w-ink:#241B3C; --w-soft:#6E6584; --w-faint:#9C94B0;
  --w-void:#F7F5FC; --w-surface:#FFFFFF; --w-sunken:#F1EEFA; --w-halo:#EDE7F8;
  --w-brand:#6D3FD4; --w-brand-strong:#5B32B4;
  --w-expense-fg:#C13A63; --w-expense-bg:#FBEBF0;
  --w-income-fg:#1E7A6C;  --w-income-bg:#E3F4F1;
}
:root.dark { color-scheme: dark;
  --w-ink:#EDE9F7; --w-soft:#A79FC0; --w-faint:#70678C;
  --w-void:#14101F; --w-surface:#1F1932; --w-sunken:#171226; --w-halo:#2C2446;
  --w-brand:#8B5CF6; --w-brand-strong:#9D74F8;
  --w-expense-fg:#F093B1; --w-expense-bg:#3B1C2B;
  --w-income-fg:#57C7B4;  --w-income-bg:#14332E;
}
```

(`--w-sunken` and `--w-danger` are being adopted; see "Drift" below.)

### Theming mechanics

- Boot script in `layout.html` runs **before paint**: reads
  `localStorage("w-theme")`, falls back to `prefers-color-scheme`, sets
  `html.dark` + `color-scheme`. Toggle persists the explicit choice.
- `darkMode: "class"` in Tailwind. Any `dark:` variant is allowed only when a
  token cannot express the difference (e.g. category hues) — prefer token
  flips.
- Theme transition: 0.3s on background/color/border for body+header only,
  killed under `prefers-reduced-motion`.

### Shell (ledger rail)

Implemented in `layout.html` per `design/04-patterns.md` "Navigation":

- Desktop: `<aside class="w-rail">` fixed left 232px (Tailwind `w-58`); body
  content gets `md:pl-58` + `max-w` container left-aligned next to the rail.
  Rail visible when `user` is present; landing/login keep full-width pages.
- Rail items: `flex items-center gap-3 px-4 py-2.5 rounded-xl` — active
  `bg-w-halo text-w-brand font-semibold`, idle `text-w-soft hover:bg-w-halo`.
  Active detection by pathname prefix.
- Mobile (< lg): rail hidden (`hidden lg:flex`), slim top bar + bottom nav
  (`lg:hidden`). Bottom nav is safe-area padded (`pb-[env(safe-area-inset-bottom)]`).
- Rail bottom cluster: Admin (admin only), divider, theme toggle + Log out.

### Input field (web recipe — replaces the compact style)

```html
<label class="block">
  <span class="text-xs font-medium text-w-soft">Label</span>
  <input class="mt-1 w-full bg-w-sunken ... px-4 py-3 rounded-xl
                border border-w-halo text-[14px] text-w-ink
                focus:border-w-brand focus:ring-2 focus:ring-w-brand/20
                outline-none placeholder:text-w-faint" />
  <span class="mt-1 block text-xs text-w-faint">Helper text</span>
</label>
```

- Standard height: `py-3` (48px with body text). Dense inline rows
  (admin edit) floor at `py-2` + `text-sm` (44px) and must keep the row's
  avatar/label context.
- When migrating existing compact inputs: `px-2.5/py-1.5 text-xs` classes are
  the anti-pattern this section retires.
- Select: same box + `appearance-none` + chevron icon absolute right.
- File input: `file:` pill classes (see scan page) on a `bg-w-sunken` zone.

### Classes already in place (reference)

- Buttons: `bg-w-brand text-white rounded-xl py-2.5 font-semibold
  hover:bg-w-brand-strong active:scale-[.99] transition`
- Card: `bg-w-surface rounded-2xl border border-w-halo shadow-sm`
- List divide: `divide-y divide-w-halo`, row hover `hover:bg-w-halo/60`
- Direction badge: `bg-w-expense-bg text-w-expense` /
  `bg-w-income-bg text-w-income` at `text-[11px] font-semibold px-2 py-1`
- Hero: `bg-nebula-950 bg-[radial-gradient(120%_140%_at_20%_0%,#4A2595_0%,#241649_60%)]`
- Banner/icon buttons follow 03-components (`.w-motion-sm` transitions).

### Known drift (to reconcile)

| Drift | Spec | Web today | Action |
|---|---|---|---|
| Input density | 48 standard / 44 dense | some 36 (`py-1.5`) | adopt sunken+py-3 recipe (client-requested) |
| `sunken` fill | exists in spec | not yet in CSS vars | add `--w-sunken` + `bg-w-sunken` token |
| `danger` | alias of expense | not named | keep using `w-expense` classes |
| Shadows in dark | darker shadow color | single value | acceptable; revisit only with evidence |
| Shell layout | ledger rail desktop / bottom nav mobile | slim top bar only | landed 2026-11-10 |

### Implementation mapping (JSX → `html/template`)

Views live in `backend/resources/views/` and are embedded in the binary
(`resources/resources.go`); handlers render them with `web.View(name, data)`.

| Bun (retired, `src/…`) | Laravel Go (`backend/…`) |
|---|---|
| `views/layout.tsx` (shell, boot script, rail, bottom nav) | `resources/views/layout.html`; pages fill `{{define "content"}}`, title via `{{define "head"}}{{head "…"}}{{end}}` (`"%s · Wangku"`) |
| `views/landing.tsx`, login page in `routes/web.tsx` | migrated: `Landing.svelte`, `Login.svelte` (`handlers/web/login`); `Download.svelte` (`handlers/web/unduh`) |
| `views/home.tsx` | migrated: `resources/js/pages/Home.svelte` (`handlers/web/home`) |
| `views/form.tsx` | migrated: `Trx/Create.svelte`, `Trx/Edit.svelte`, `Slip.svelte` (`handlers/web/trx`) |
| `views/scan.tsx` | migrated: `Scan.svelte` (`handlers/web/scan`) |
| `views/rekap.tsx` (+ `KAT_COLORS`) | migrated: `resources/js/pages/Recap.svelte` (hue index from `handlers/web/rekap`, colours `--w-hue-N`) |
| admin pages in `routes/admin.tsx` | migrated: `resources/js/pages/Admin/*.svelte` (`handlers/admin/*`) |
| JSX components / props | `{{template "name" (dict …)}}` partials, typed `Page` structs per handler |
| `rupiah()` / date label helpers | view funcs `rupiah`, `tanggalLabel` (`bootstrap.Options().ViewFuncs`) |
| `class={cond ? "a" : "b"}` | `{{if …}}a{{else}}b{{end}}` inside `class="…"` — keep the class strings literal so Tailwind's content scan sees them |

Rules: copy class strings, never rebuild them from fragments (Tailwind only
ships classes it finds literally in `resources/views/**/*.html` and
`handlers/web/**/*.go`); a view change follows this folder first.

### Build mechanics

`public/app.css` is gitignored → the dev container builds it with
`docker compose run --rm app npm run css`; the production image runs
`npm run css` in its build stage. The hue safelist in `tailwind.config.js`
is no longer fed by any page (the Recap moved to `--w-hue-N`). Svelte pages
build with `npm run build` (Vite → `public/build/`).
