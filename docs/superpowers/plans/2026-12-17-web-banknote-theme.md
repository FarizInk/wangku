# Web banknote theme — implementation plan

> **For agentic workers:** REQUIRED SUB-SKILL: superpowers:subagent-driven-development. Steps use checkbox (`- [ ]`) syntax.

**Goal:** Replace the in-app "bank passbook" look of the Inertia + Svelte web app with the "banknote" look Fariz picked, keeping Landing and Login as they are.

**Architecture:** A visual-only change. It touches tokens, base styles, the Shell layout, shared components and page styles in `backend/resources/{css,js}`. Server code, props, routes and the JSON API do not change. Behaviour tests stay green; front-end markup tests change only where an asserted class or element changes on purpose.

**Tech stack:** Svelte 5 runes + TypeScript, Inertia v3, Vite, Archivo Variable (self-hosted). No new dependencies.

**Spec / decision:** Fariz chose the "Banknote only" mix on 2026-12-17. It takes the train-line style (violet sidebar, pill fields, pill toggles, coloured category chips, white side sheet) and the banknote concept (month total in a banknote panel with a guilloche rosette and serial-number numerals).
- The approved sketch, which is the composition reference: `/Users/fariz/projects/fariz/wangku/.impeccable/mocks/decision/r1/fused-note.html` (1440×900, first viewport only).
- The rejected look: inputs as sunken boxes with a bottom rule. That look must not survive anywhere.

## Global constraints

- Landing (`pages/Landing.svelte`) and Login (`pages/Login.svelte`) stay visually as they are. They may only follow token renames.
- Colours come only from `--w-*` custom properties in `resources/css/tokens.css`. The category hues are the one allowed palette exception.
- Violet stays the identity. The cover is `#3A1E86`, the same as Landing.
- Light and dark modes both work. Text contrast is ≥ 4.5:1 and non-text UI contrast is ≥ 3:1, in both modes.
- Targets are ≥ 44px; dense admin inline inputs may be 40px.
- One easing curve (`--w-ease`); no long transitions.
- JS ≤ 70 KB gzip and CSS ≤ 20 KB gzip for the app entry. Use no raster images: the guilloche and rosettes are inline SVG or CSS.
- Typeface: Archivo Variable only. The money figures use Archivo at a narrow width (`font-stretch` ~78%) with tabular numerals and slight tracking. Doto is retired; remove the dependency if nothing else uses it.
- All copy stays English and unchanged. This is not a copy pass.
- Commands run in Docker from `backend/`:
  - `docker compose run --rm app npm run build`
  - `docker compose run --rm app go test -count=1 ./...`
  - `docker compose run --rm app npx svelte-check`
  - `go vet` and `gofmt -l .` must be clean.

## The look (what every task builds toward)

- **Shell:** a left sidebar, 232px, filled with `--w-cover`, carrying the faint guilloche wave lines (the Landing pattern) at about 16% opacity. The wordmark sits top left. Nav items are 44px pills; the active one is a white pill with cover-coloured text. Theme and Log out sit at the bottom. No top navbar. On phones (<900px) the sidebar becomes a top cover band with a menu, or a bottom tab bar if the existing Shell already has one; keep the existing responsive model and restyle it.
- **Page ground:** `#F6F4FB` light; the dark equivalent comes from the current dark tokens. Side sheets and lists sit on white (`--w-sheet`) panels with a 14–18px radius, no shadows, and 1px rules between list rows.
- **Banknote panel (signature, once per page at most):**
  - a cover-coloured panel with a 24px radius and an inner 1px frame inset 10px (rgba white ~28%);
  - a large guilloche rosette (concentric rotated ellipses) bleeding off the top right at about 50% opacity;
  - a kicker in 13px tracked uppercase (`SPENT · DECEMBER 2026`);
  - the amount at about 68px, narrow width, with a small `Rp`;
  - a serial line (`WKU 2026 · 12 · 0017`, 13px, tracked 0.3em; month plus entry count);
  - a right column with Received and Left this month.
  - Home and Recap use it for the month total; no other page needs it.
- **Category chip:** a 44×24 pill in the category hue with a white two-letter code (first two letters, uppercased). It replaces the old dot or swatch in lists.
- **Fields:**
  - every text, select and date input is a pill: 48px tall, fully rounded, 1.5px border in `--w-rule` on all four sides, `--w-sheet` fill, 18px side padding, label above at 13px/600 in `--w-soft` with an 18px left inset;
  - focus is a 2px `--w-brand` border (no glow);
  - error is a 2px `--w-out` border with the message below;
  - the textarea is the same shape with a 24px radius.
  - No sunken fill, no bottom-only rule.
- **Amount field:** a pill with a 2px border in the direction colour (`--w-out` for Out, `--w-in` for In), a small rosette watermark clipped inside at its right, and the figure at about 40px in the narrow money face.
- **Out/In toggle:** a segmented pill track (`#F1EEF8`-like token) holding two 40px pills. The selected one is filled with the direction colour and white text. Measure contrast; adjust the token shade if white on `--w-out` or `--w-in` falls below 4.5:1.
- **Buttons:** pills. Primary is filled `--w-cover` with white text, 52px tall in forms and 44px elsewhere. Secondary is a 1.5px outline pill. Danger is an outline pill in `--w-out`.
- **Stamp:** retire the passbook stamp component. Recap's closing moment becomes the banknote panel.

## Tasks

### Task 1: Tokens, base, Shell, Button, fields

**Files:** `resources/css/tokens.css`, `resources/css/base.css`, `resources/js/layouts/Shell.svelte`, `resources/js/components/Button.svelte`, plus a new shared field style. Prefer global classes in `base.css` (`.field`, `.field-input`, `.seg`) over a new component, unless the existing Slip structure makes a component clearly simpler. Also `resources/js/components/MonthStepper.svelte` (pill buttons) and `ConfirmDialog.svelte` (pill buttons, 24px radius sheet).

- [ ] Update tokens:
  - add `--w-ground` `#F6F4FB` light and its dark pair, a pill radius token, a segmented-track token, and field border and focus tokens;
  - drop `--w-sunken`, `--w-figures` and the stamp tokens once nothing uses them.
- [ ] Shell becomes the violet sidebar described above, keeping its routes, `use:inertia` links, logout via `router.post`, theme toggle and toast. The toast becomes a pill.
- [ ] Button and fields follow the look.
- [ ] Run the checks and look at `/` and `/baru` in the browser if possible. Commit `ui(web): banknote theme tokens, sidebar shell, pill fields`.

### Task 2: Home and Recap with the banknote panel

**Files:** `pages/Home.svelte`, `pages/Recap.svelte`, `components/Statement.svelte`, `components/CategoryList.svelte`, `components/Stamp.svelte` (delete), plus a new `components/Banknote.svelte` (rosette SVG plus slots).

- [ ] `Banknote.svelte` props: `kicker: string`, `amount: string` (the server-formatted label, Rp prefix split off for display), `serial: string`, and `side: {label: string, value: string}[]`.
- [ ] Home: the banknote with the month's Spent, Received and Left; the month stepper next to the page title; entries as rows of date, chip, title + category, and right-aligned amount coloured by direction; the Record and Scan actions stay reachable.
- [ ] Recap: the banknote on top; the statement and category list restyled to the same rows and chips.
  - The statement's running balance stays.
  - Recap's two-type-size-per-region rule stays.
- [ ] Update the front-end tests that assert removed markup (the stamp), and keep the behaviour assertions.
- [ ] Commit `ui(web): home and recap on the banknote panel`.

### Task 3: Record/Edit slip and Scan

**Files:** `components/Slip.svelte`, `pages/Trx/Create.svelte`, `pages/Trx/Edit.svelte`, `pages/Scan.svelte`.

- [ ] The slip uses the pill fields, the Out/In segmented pills and the rosette amount field.
  - Items rows use the same pill fields at 40px.
  - Keep every behaviour: auto-sum `manual` flag, `preserveState: 'errors'`, error focus, delete confirm on Edit, and the photo preview on Scan.
- [ ] Scan's upload zone becomes a dashed 1.5px pill-cornered (24px) drop area with a camera icon. Its review state shows the photo with a 24px radius beside the slip.
- [ ] Commit `ui(web): record, edit and scan in the banknote theme`.

### Task 4: Download, Admin, Error

**Files:** `pages/Download.svelte`, `pages/Error.svelte`, `pages/Admin/*.svelte`, `components/AdminPage.svelte`, `components/AdminUserRow.svelte`, `components/AdminCategoryRow.svelte`.

- [ ] Admin tabs become pills in a segmented track.
- [ ] Tables become white panels with rows and chips.
- [ ] Inline inputs become 40px pills.
- [ ] Fix the known gap: the Dashboard may use at most two type sizes per region.
- [ ] Download and Error get the same page grammar.
- [ ] Commit `ui(web): admin, download and error in the banknote theme`.

### Task 5: Design docs

**Files:** `design/06-web.md`, `design/02-tokens.md` (web section), `design/03-components.md` and `design/04-patterns.md` ("Web differs" notes), `design/README.md`.

- [ ] Rewrite the web docs from the shipped code: the banknote theme, tokens matching `tokens.css` (verify with grep), the components, and "Known gaps".
- [ ] Remove the passbook wording.
- [ ] Commit `docs(design): the web banknote theme`.
