# 06 — Web mapping

The web app is the Laravel Go backend (`backend/`). Every page is an
**Inertia + Svelte 5** page in the **banknote** look below: a violet cover
and a banknote panel on a pale ground, white sheets, pill controls. The
Galaxy token tables in `02-tokens.md` and the Galaxy component anatomy in
`03-components.md` describe **Android only** (it keeps Galaxy). Where the two
differ, this file and "Web: banknote" in `02-tokens.md` win for the web.

## The banknote system

The cover violet, a rosette and a serial line make the month read like a
banknote; everything around it is quiet white sheets with hairline borders,
no shadows, and pills for anything you tap. Tokens are listed in
`02-tokens.md` ("Web: banknote"); this section says how they are built.

| Piece | Implementation |
|---|---|
| tokens | `--w-*` custom properties in `backend/resources/css/tokens.css` (`:root` + `:root.dark`) — **every colour comes from a token**; category hues are `--w-hue-0…6` |
| base | `backend/resources/css/base.css`: the font face, reset, body type (Archivo 15/20, `tabular-nums`), focus ring, `::selection`, `.sr-only`, reduced motion, and the shared classes `.money`, `.field*` and `.seg*` below |
| font | one self-hosted file, Archivo Variable (Latin, `wdth` + `wght`), through Vite. Never a CDN |
| components | `backend/resources/js/components/` — `Banknote`, `Rosette`, `Chip`, `Statement`, `CategoryList`, `MonthStepper`, `Button`, `Slip`, `ConfirmDialog`, plus the admin pieces (`AdminPage`, `AdminUserRow`, `AdminCategoryRow`) |
| layout | `backend/resources/js/layouts/Shell.svelte`, the default layout for every page whose `auth.user` is set (`app.ts` `layout` callback) |
| styles | component-scoped `<style>` in each `.svelte` file, reading tokens; no utility classes |

Form rules (all pages):

- **Panels.** Content sits on white (`sheet`) panels with a one-pixel `rule`
  border and a 16px radius (statement, category lists, admin ledgers,
  Download, Error). The Slip's form sheet is 18px. The violet banknote and
  the dialog are 24px. No shadows anywhere.
- **Pills.** Buttons, fields, the month stepper, segments and sidebar rows
  are pills (`--w-radius-pill`). Their borders are 1.5px `--w-field-edge`
  (3:1 or better against the sheet and the ground).
- Rules are one device pixel: `--w-hair` is `1px`, `0.5px` at ≥ 2dppx.
- Section headings: 13px / 700, uppercase, +0.12em. No kicker labels above
  headings; the banknote's kicker is part of the panel.
- Type: Archivo only. Body 15, small text 13, page title 28 (24 on phones).
  The banknote amount is the one display figure on a page; other money is
  15px `.money` (Archivo at width 90%, 700, tabular).
- Money labels always come from the server (`rupiah.Format`); the client
  never formats Rupiah. The banknote only moves the label's `Rp` into a small
  unit.
- Statement amounts read "− Rp 25.000" or "+ Rp …", with the direction word
  in a screen-reader-only span.
- Category identity is a **chip** (below), never colour alone.
- Tap targets ≥ 44px (`--w-tap`); 40px only for dense inline inputs and
  segment options.
- Motion: one curve `--w-ease` = `cubic-bezier(0.22, 1, 0.36, 1)` (the
  Galaxy `ease`), ≤ 200ms (`--w-fast` 160, `--w-base` 200): hover fills, the
  category-bar wipe, the toast and dialog rise. Nothing moves under
  `prefers-reduced-motion`.

Theme: the boot script in `resources/views/app.html` reads
`localStorage("w-theme")` before paint, falls back to `prefers-color-scheme`,
and sets `html.dark` + `color-scheme`. The Shell's toggle flips the class and
stores the explicit choice. The cover violet does not change between modes.

### Shared classes (`base.css`)

- **`.field` / `.field-label` / `.field-input` / `.field-error`.** A field is a
  `.field` wrapper holding a 13px `soft` label (indented 18px), the control
  and an optional error line. `.field-input` is a 48px pill with a 1.5px
  `field-edge` border on all sides, 18px side padding, `sheet` fill; `select`
  gets a token-coloured chevron; `textarea` is a 24px-radius box (min 88px).
  `.dense` makes it 40px (inline item rows, admin inline edit). Focus swaps
  the border for a 2px `field-focus` one with no glow; `aria-invalid="true"`
  swaps it for a 2px `out` border (a keyboard-focused invalid field keeps that
  border and adds the ring). The error is 13px `out` under the field, wired
  with `aria-describedby`.
- **`.seg` / `.seg-option`.** A segmented pill: a `seg`-filled track with 4px
  padding and equal columns; options are 40px pills, `soft` text. The
  selected one (`aria-checked="true"`, `.on`, or a checked radio inside the
  label) fills with `--w-button` and white text; `.out` / `.in` options fill
  with `--w-out-fill` / `--w-in-fill` instead. Used by the Slip's Out | In and
  the admin tabs.
- **`.money`.** The money face: Archivo 700 at width 90%, tabular, +0.01em,
  no wrapping.

### Chip (`Chip.svelte`)

A 44×24 pill carrying two letters (12px / 800, +0.04em, white). With a
category it takes its hue slot (`hue` 0–6) mixed with black by
`--w-chip-mix` (80% light, 55% dark) so white text keeps at least 4.5:1. With
no category it shows `OUT` or `IN` on `--w-out-fill` / `--w-in-fill`. Chips
are decorative (`aria-hidden`); the name is always beside them. The two
letters come from the category name (`initials`), the slot from the server's
name hash (`hueOf`, the same slot as the Recap bars).

### Button (`Button.svelte`)

Pills, 44px (`size="lg"` is 52px, used for Save, Cancel and Download).
**Primary** fills with `--w-button` (the cover violet in light, brand violet
in dark) and white text; **secondary** is a 1.5px `field-edge` outline,
hover border `ink`; **danger** is an `out` outline and text with an 8% `out`
tint on hover (white on the dark-mode pink would fail contrast). Disabled is
55% opacity. `href` renders an Inertia link; `plain` renders a plain anchor
for files and non-Inertia URLs (the APK).

### Banknote (`Banknote.svelte`, `Rosette.svelte`)

The violet panel at the top of Home and Recap: 24px radius, `cover` fill, a
`cover-rule` border and an inner `cover-rule` frame inset 10px (16px radius),
min height 216px, a faint rosette (`cover-soft` at 50%, masked out before the
side figures). Two columns: the main block and a right-aligned side column
(200–250px). The main block holds:

- the **kicker**: 13px / 700 caps, +0.14em, `cover-soft` ("Spent · December
  2026");
- the **amount**: the server's label, `clamp(48px, 8.5cqi, 68px)` / 800 at
  width 78%, with `Rp` split into a 26px unit;
- the **serial**: `WKU yyyy · mm · nnnn` (year, month, the month's entry
  count padded to four digits), 13px, +0.3em, `cover-soft`.

The side column lists label / value pairs (13px caps label, 22px / 700 value,
`.money` width) aligned to the bottom. On phones it stacks under the amount,
left-aligned, and the rosette moves to the corner with no mask.

`Rosette.svelte` is the same figure on its own: twelve and six concentric
rotated ellipses plus two circles in `currentColor`, sized and tinted by its
wrapper (the Slip's amount pill uses it at 12% opacity). The banknote draws
its own copy inline.

## Shell (sidebar and phone chrome)

`Shell.svelte` frames every signed-in page; guests (landing, login, a guest's
error page) get the bare page.

- **Desktop (≥ 900px):** a 232px sidebar, sticky full height, `cover` violet
  with a faint guilloche (two repeating radial gradients in `cover-ink` at
  16% opacity, masked to fade out by 70% of the height — CSS only, no
  request). Wordmark "Wangku" (24px / 800, width 112%). Nav rows are 44px
  pills, 15px / 600, 18px Lucide icons: Home `/`, Record `/baru`, Scan
  receipt `/scan`, Recap `/rekap`, Get the app `/unduh`; admins also get
  Admin `/admin` below a hairline. The active row (path prefix; `/` only
  exact) is a **white pill with cover-coloured text** (12.3:1), the same in
  both themes; hover fills `cover-rule`. Focus rings on the cover (sidebar, band, tab bar, toast) use `cover-ink` (9.8:1 on the violet) instead of the link violet (1.9:1). Bottom cluster above a `cover-rule`
  hairline: theme toggle, Log out (an Inertia `POST /logout`, which carries
  the current XSRF token), "Signed in as …". Main column padding 32 / 48.
- **Phone (< 900px):** the sidebar becomes a 56px violet band on top
  (wordmark; Admin for admins, theme, log out as 44px icon buttons) and a
  violet bottom tab bar of the five rows (icon + short label 12px, 48px tall
  pills, safe-area padded), the active tab again a white pill. Main padding
  20 / 16, with room for the bar.
- Links in the shell, and in pages, are Inertia visits (`use:inertia` /
  `Link`), so the shell stays mounted. Only the APK is a plain anchor.
- Flash: the toast reads `page.flash.toast` (Inertia flash, not a prop),
  `role="status"`, a `cover` pill with white text and a 44px dismiss button,
  gone after 5s. It sits bottom right (above the tab bar on phones).

## Recap (`/rekap`, `Recap.svelte`)

Props (`handlers/web/rekap`): `month`, `monthLabel` ("December 2026"),
`prev`/`next`, `entries[]`, `closing`, `categoriesOut[]` / `categoriesIn[]`
(`share` 0–1 of the largest, 0 when all are 0; `hue` 0–6), `trend[]`.

- **Top row (44px):** `MonthStepper` left, Record (primary `Button`) right.
  On phones Record lives in the tab bar only.
- **Banknote:** kicker "Spent · December 2026", the month's spending as the
  amount, the serial, and the side figures Received and Net (its caption is
  "Kept this month" / "Overspent this month" / "Net this month"). A one-line
  `soft` summary follows ("Spent … of … earned.", "Spent …, no income yet.",
  "No entries this month yet.").
- **Grid:** `1fr 360px`, gap 48 (300px / 32 between 900 and 1200px), max
  width 1312px. Main column: the statement and the trend strip, 40px apart.
  Margin column: the two `CategoryList` panels. Phone: one column with the
  margin column first.
- **Statement** (`Statement`): see below, with the Balance column, the
  closing line and the note "The balance runs from Rp 0 on the first of the
  month.".
- **Trend strip:** "Six months of spending": six equal cells split by
  hairlines, each a link to that month's recap — the "48k" figure (`.money`,
  13px), a 24px bar (16px on phones; `bar`, the selected month `brand`), the
  month label (13px, +0.08em; the selected one 800).
- **Empty month:** "No entries this month yet." in the sheet, zero
  banknote, "No expenses yet." / "No income yet.", flat trend.

### CategoryList

A white panel per direction ("Where it went", "Where it came from"). Each row:
a `Chip`, the name (600), the total (`.money`) and a 4px bar in the category
hue on a `rule` track, as a share of the largest category (wipes in once,
`--w-base`).

### MonthStepper

Two 44px round buttons (prev, next; 1.5px `field-edge` border on `sheet`,
hover border `ink`, disabled at half opacity with `aria-disabled`) and the
month title (28px / 700, width 90%; 24px on phones). Links keep the scroll.

## Statement

`Statement` is the white panel behind every list of entries; generic over its
entry type (`T extends StatementEntry`).

- **Header:** the heading (13px caps) left and a `soft` meta line right
  ("N entries · amounts in Rp", Home adds "newest first").
- **Rows:** 56px minimum, 24px side padding, hairline between rows, a
  hover fill of `ground`. Columns on desktop: Date (72px, `soft`, `.money`),
  `Chip` (44px), Entry (title 600 over party · wallet in 13px `soft`),
  amount (`out` / `in`, signed "−" / "+", right-aligned), running balance
  (right-aligned; `out` when negative). Each row opens `/trx/{id}/edit`; the
  whole row is the link target.
- **Closing** (Recap only): one row under the list holding "Closing balance"
  (800, caps), Out, In and the net balance (800; `out` when negative). Then
  the footer note.
- **Phone:** each row folds into two lines — chip, title and amount; date and
  balance beneath. Padding 16.
- **Empty:** the `empty` sentence in `soft` under the header.
- **Variants:**
  - `balance={false}` drops the Balance column.
  - `byDay` drops the Date column and heads each day's rows with an `<h3>`
    day row carrying the entry's `dayLabel` ("Today", "Yesterday", "Thu, 5
    Nov 2026"), 13px / 600 caps `soft`.
  - `detail(entry)` is the 13px `soft` text after the title (default party ·
    wallet).
  - `chip(entry)` gives the row's chip; the default is the OUT/IN direction
    chip.
  - `onremove(entry)` adds a trailing 44px delete button (Lucide `trash-2`
    16px, `soft`; `out` on a `seg` fill on hover) above the row link.
  - `closing` renders only with the Date and Balance columns on and no
    delete column.

## Home (`/` signed in, `Home.svelte`)

Props (`handlers/web/home`): `month`, `monthLabel` ("November 2026"),
`prev`/`next`, `summary` `{out, in, net, outLabel, inLabel, netLabel}`
(`netLabel` signed "+" when kept), `entries[]` newest first: the Recap entry
without `balance`, plus `dayLabel` and `category`. The title falls back
title → party → category → "Untitled".

One column, max width 1312px, 24px apart (20 on phones):

1. `MonthStepper` (links `/?month=…`).
2. **Banknote:** kicker "Spent · November 2026", the month's spending, the
   serial, and the side figures Received and Left (the signed net).
3. **Actions:** Record (primary, `/baru`) and Scan receipt (secondary,
   `/scan`) side by side; on phones they share the width equally.
4. **Entries** (`Statement` with `balance={false} byDay onremove`): header
   "Entries" + "N entries · newest first · amounts in Rp"; columns Entry · Out
   / In; each row's chip is its category's (an entry with no category falls
   back to OUT / IN); detail is the party unless it already titles the row,
   else the category. Delete asks "Delete “…”? This can't be undone." in a
   `ConfirmDialog`, then posts `/trx/{id}/delete` by Inertia visit; the server
   redirects back to the same month with the toast "Entry deleted.". There is
   no closing line.
- **Empty month:** "No entries this month yet." in the sheet; the banknote
  shows `Rp 0`.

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

Page title 28px / 700 (24px on phones) over a 32px gap; then a two-column
grid: the white form sheet (18px radius, 28px padding, fields 24px apart) and
a margin column (360px; 300px between 900 and 1200px).

- **Form sheet:**
  1. **Direction:** the `.seg` Out | In control, two 40px options each with an
     arrow icon (`arrow-up-right` / `arrow-down-left`). The chosen side fills
     with its direction fill (`out-fill` / `in-fill`) and white text; the
     label and arrow keep colour from being the only cue.
  2. **Amount:** a 72px pill with a 2px border in the direction colour
     (`out` / `in`; `out` when invalid), a faint `Rosette` (12%) clipped at
     its right, `Rp` on the left and the figure right-aligned in `.money` 40px,
     coloured by the direction. The field is a text input with
     `inputmode="numeric"` that keeps digits only.
  3. Pairs of fields, 24px apart: Date | Wallet (datalist of the user's
     wallets), Category | New category, Store (From whom when In) | Title;
     then Note (2 rows). Changing direction swaps the category list and
     keeps the pick when it still exists.
  4. **Items:** "Items" in the section heading style with "Add item" at the
     right of a hairline. Rows are 40px `.field-input.dense` inputs: name,
     Qty, Price, Subtotal (right-aligned) and a 44px remove button; column
     heads in 13px `soft`. Until the amount is typed by hand (or arrives
     filled) the rows sum into it (subtotal, else qty × price).
- **Margin column:** an alert line when a save came back with errors (icon +
  "Not saved." + the form-level messages, `out`), then Save (primary, 52px),
  Cancel (secondary, 52px, back to Home), Delete on Edit (danger, opens
  `ConfirmDialog`), and "Receipt attached · view photo" when a photo is
  stored. Phone: the margin follows the sheet.
- **Phone (< 600px):** pairs become one column; an item row folds into the
  name (with its remove button) over Qty, Price and Subtotal.
- **Errors:** `.field-error` under the field; the border turns `out`,
  `aria-invalid` and `aria-describedby` point at the message; after a rejected
  save focus goes to the first invalid field and the draft is kept.
  The Slip's amount pill, whose border already carries the direction, adds a
  10% `out` tint fill, ink figures and a 2px `out` outer ring, so a rejected
  amount reads the same in Out and In.

## Scan (`/scan`, `/scan-upload`, `Scan.svelte`)

Props (`handlers/web/scan`): `categories[]` and `wallets[]`, the lists the
slip offers. The draft is not a prop: `POST /scan-upload` flashes it as
`draft` (the slip's `values`, plus `photoId`, which is also in `photo`, and
`warnings[]`) and redirects to `/scan`. A receipt the AI can't read still
gives a draft (amount 0, today) with its warning. An upload problem (no
photo, over 10MB) goes back with `errors.photo`.

- **Upload state:** the page title, then one **dashed drop zone**: 24px
  radius, a 1.5px dashed `field-edge` border on `sheet`, min height 120px, a
  28px camera icon and the label (the file input's target, `accept="image/*"`,
  `capture="environment"`; the input stays in the page, visually hidden, for
  keyboards), the chosen file's name in `ink`. Hover turns the border
  `field-focus`; `errors.photo` makes it a 2px dashed `out` border with the
  13px message under it. "Read receipt" (primary) stays disabled until a
  photo is chosen; a 4px `brand` bar over a `rule` track shows the upload's
  progress. Help line in 13px `soft`. Max width 520px.
- **Review state:** the draft is copied into page `$state`, so a save that
  comes back with errors keeps every field, item and the photo; a full
  refresh returns to the upload state. The AI's warnings sit above the slip
  on a `sheet` panel (`out` alert icon, `ink` text). The slip is the Slip
  component, titled "Scan receipt", posting `/trx` with `photo` and
  `source=scan`. In its margin column, under Save and Cancel: "Scan another"
  (secondary; drops the draft) and the receipt photo (`/photo/{id}`), clipped
  to 360px high with a 24px radius and linking to the full image. The photo
  stays stored (temporary) until a save links it.

## ConfirmDialog

A native `<dialog>` opened with `showModal()`: focus is trapped, the page is
inert, Esc closes, a click on the backdrop closes. Width 420px (full width
minus 32px on phones), `sheet` fill, 24px radius, no border and no shadow;
the backdrop is `ink` at 45%. The title is 22px / 800 (width 108%), the
question in `soft`, then Cancel (takes the initial focus, so Enter never
deletes) and the danger action side by side as equal pills. Rises 8px in once
(`--w-base`, `--w-ease`). Used by Home, the edit slip and admin deactivation.

## Landing (`/` guest, `Landing.svelte`)

Props: `apkAvailable` (an APK is uploaded) besides the shared ones; no Shell.

- Full-bleed `cover` violet (100dvh) with the sidebar's guilloche, masked to
  sit at the edges (radial mask, clear centre), and a `cover-rule` hairline
  frame inset 24px (12px on phones), 8px radius.
- Centred plate: the wordmark "Wangku" (h1, `clamp(64px, 12vw, 160px)`, 800,
  width 112%, `cover-ink`), one line "Type less. Snap receipts. Know your
  money." (15px `cover-soft`, 6.6:1 on cover), then the two ways in, 44px,
  wrapping and centred:
  - Sign in (`Button` to `/login`, with a chevron) as a `cover-ink` plate
    with `cover` text (9.8:1). Hover fills it `cover-soft`.
  - Download for Android: a plain `<a href="/unduh/apk">` (a file, not an
    Inertia page), outlined in `cover-soft` with `cover-ink` text. With no
    APK uploaded it becomes a disabled span, "Download for Android · coming
    soon" in `cover-soft`, with a `cover-rule` outline and the title "The APK
    is not uploaded yet".
- The plate rises 8px in once (`--w-base`, `--w-ease`).
- **Web differs from the rest of the web:** the two buttons here keep the
  earlier 8px-radius cover treatment, not the pill. See "Known gaps".

## Login (`/login`, `Login.svelte`)

Props: `username` (the old input after a rejection) besides the shared ones;
no Shell.

- The same `cover` violet, guilloche and inset hairline frame as Landing. A
  40px "Wangku" mark (links home) sits above one sheet block, 380px max.
- The block is a `sheet` panel on a `rule` hairline with a 4px radius, an
  "ACCOUNT HOLDER" caption (13px, `soft`, caps), then two ruled fields
  (Username, Password) on `--w-sunken` and a full-width primary Sign in
  button (44px, `brand`, 8px radius). It has not moved to the pill field
  recipe: Login is the one page that still reads `--w-sunken`.
- A rejection (wrong password, inactive user, throttle) goes back through
  `web.Invalid` and shows its message under the fields in `out`, on
  `errors.username`; the username stays, the password is cleared.

## Download (`/unduh`, `Download.svelte`)

Props: `apkAvailable`, `sizeLabel` ("5.5 MB"), `url` (`/unduh/apk`). Inside
the Shell: the h1 "Get the app" (28px), then one white panel (16px radius,
max width 640px) with one line of instructions and a primary 52px `Button`
(`plain`, so it is an `<a href>`; the APK is a file). Without an upload the
panel says the app is not uploaded yet and shows no button.

## Error (`Error.svelte`)

A centred white panel (420px max, 16px radius) with the HTTP status at 96px in
`.money` coloured `link`, the message in `soft`, and a primary "Back to
Wangku" `Button`. Full screen for guests; inside the Shell it sits in the page
frame (60dvh).

## Admin (`/admin/*`, `pages/Admin/*.svelte`)

The same banknote system at a denser setting, inside the same Shell (the
sidebar's Admin row stays active on every admin page). `AdminPage.svelte`
frames each page: title (28px), a description line, a `.seg` tab strip
(Overview, Users, Categories, Settings, APK; scrolls sideways on a phone) and
the shared panel styles.

- **Panels:** `.ledger` is a white 16px panel with a 13px-caps heading band,
  then hairline rows; `.card` is the same panel around a form; max content
  width 880px.
- **Ledgers** are hairline tables (`table.rows`), 13px `soft` column heads,
  15px body. Wide ledgers scroll sideways inside their own `.scroll` box at
  390px, never the page. Category rows carry a `Chip`.
- **Inline edit** (reset password, rename) uses 40px `.field-input.dense`
  pills — the one place below the 44px floor; their icon buttons are 44px
  round (`seg` fill on hover). Each row owns its own form, so a rejection
  reads under that row (`errors.password`, `errors.nama`).
- Rejections come back as field errors (`username`, `password`, `nama`);
  successes as the Shell's toast, with the same copy as before.
- Deactivating a user asks through `ConfirmDialog`; activating does not.
- Settings never receives the saved Ollama/AI key: `hasKey` drives the
  "saved" mark and the "leave blank to keep" hint.
- APK upload is an Inertia form with a progress bar; its route keeps the
  128 MB upload limit.
- Colours only from tokens: `--w-link` marks admins, `--w-out` inactive
  accounts and errors, `--w-in` a saved key or an installed APK. Badges are
  1.5px outlined pills in `currentColor`.

## Build mechanics

- **Entry:** `resources/js/app.ts` imports `css/tokens.css` and `css/base.css`,
  resolves `pages/**/*.svelte` with `import.meta.glob`, and mounts with
  `createInertiaApp`. `Shell` is the layout for every page whose `auth.user`
  is set.
- **Vite:** `vite.config.ts` = `laravel-vite-plugin` (input `app.ts`) +
  `@sveltejs/vite-plugin-svelte`. Output goes to `public/build/`
  (gitignored, with `manifest.json`); the Go side reads the manifest, so
  **build before `go test`**.
- **Commands (all in the container, from `backend/`):**
  `docker compose run --rm app npm run build` (production bundle),
  `… npm run check` (`svelte-check`), `docker compose up` for the dev
  server with Vite HMR on 5173. The production image runs `npm run build`
  in its build stage (`docker/Dockerfile`).
- **HTML shell:** `resources/views/app.html` is the only template: CSRF
  `<meta>`, the theme boot script, `{{vite …}}` for `app.ts` plus the page
  component's chunk, then Inertia's `{{.Head}}` / `{{.Body}}`. Embedded in the
  binary; read from disk in debug.
- **Font:** `@fontsource-variable/archivo` (Latin, `wdth` axis), imported by
  URL in `base.css` so Vite hashes and emits it. No CDN, no other font files.
- **Icons:** `@lucide/svelte` named imports (tree-shaken); no icon sprite or
  script tag.
- **Budget:** initial JS ≤ 70 KB gzip, CSS ≤ 20 KB gzip, one font file. Pages
  split by route, so a visit loads `app.ts` plus its own chunk.
- A view or style change follows this folder first.

## Known gaps

What ships differs from the rules above in these places. The code is the
record; these are candidates for a later pass, not licences.

- **Recap's statement rows use OUT / IN chips.** Recap entries carry no
  category prop, so unlike Home they cannot show the category chip. Fixing it
  needs the server to send the category with each Recap entry.
- **Category hue slots collide.** The slot is a server hash of the name, so
  Food, Shopping and Transport all land on slot 4 (violet). Chips and bars
  for them look alike; a stable per-category slot (stored, or assigned in
  order) would fix it.
- **Rosette geometry is duplicated.** `Banknote.svelte` draws its own
  rosette inline (stroke 0.5) next to `Rosette.svelte` (stroke 0.8); a change
  to the figure must be made in both.
- **Two money widths.** `.money` uses width 90%, the banknote amount 78%.
  Both are intentional (narrow display figure, readable body figure) but they
  are separate constants.
- **Wide screens (≥ 1280px).** The banknote stretches to the 1312px content
  width, leaving a large empty middle between the amount and the side
  figures.
- **Login and Landing are not re-themed.** Login still fills its inputs with
  `--w-sunken`, uses the square ruled-field recipe and an 8px-radius button;
  Landing's two buttons are 8px-radius too. Both keep the cover violet,
  guilloche and frame.
- **Admin Dashboard** uses three type sizes in one region: the 32px activity
  count, the 15px section title and the 13px descriptions and count labels.
- **Contrast** (≥ 4.5:1 text, ≥ 3:1 non-text) is documented for the cover
  text, the direction fills, the chips and the field edge; the other states
  (disabled buttons, hover fills) have no recorded measurement.
- **Bundle budget** has no automated gate; it is read from the
  `npm run build` report.
