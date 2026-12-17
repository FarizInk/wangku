# 06 — Web mapping (CSS vars + Tailwind `w-*`)

What the backend ships today, as the reference implementation of the tokens.
The web app is the Laravel Go backend (`backend-go/`): server-rendered
`html/template` views + htmx. Markup and classes were copied verbatim from
the Bun JSX views (`backend/src/views/*.tsx`), which stay the reference until
`backend/` is deleted — see "Implementation mapping" below.

## Where things live

| Token group | Implementation |
|---|---|
| theme colors | CSS vars `--w-*` on `:root` and `:root.dark` in `backend-go/resources/css/styles.css` |
| nebula | Tailwind `colors.nebula` in `backend-go/tailwind.config.js` (fixed scale) |
| `w-*` classes | Tailwind `colors.w` mapped to the vars — **classes never hardcode hex** |
| type scale | same Tailwind config `fontSize` + `fontFamily` (Plus Jakarta Sans via Google Fonts) |
| motion | keyframes + `.w-fade/.w-stagger/.w-icon-pop/.w-motion-sm` in `styles.css` |
| radius | `rounded-lg (12) / rounded-xl (16) / rounded-2xl (20+)` — used **only** with the token meanings |

## Token table (current values, kept in sync with 02-tokens.md)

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

## Theming mechanics

- Boot script in `layout.html` runs **before paint**: reads
  `localStorage("w-theme")`, falls back to `prefers-color-scheme`, sets
  `html.dark` + `color-scheme`. Toggle persists the explicit choice.
- `darkMode: "class"` in Tailwind. Any `dark:` variant is allowed only when a
  token cannot express the difference (e.g. category hues) — prefer token
  flips.
- Theme transition: 0.3s on background/color/border for body+header only,
  killed under `prefers-reduced-motion`.

## Shell (ledger rail)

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

## Input field (web recipe — replaces the compact style)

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

## Classes already in place (reference)

- Buttons: `bg-w-brand text-white rounded-xl py-2.5 font-semibold
  hover:bg-w-brand-strong active:scale-[.99] transition`
- Card: `bg-w-surface rounded-2xl border border-w-halo shadow-sm`
- List divide: `divide-y divide-w-halo`, row hover `hover:bg-w-halo/60`
- Direction badge: `bg-w-expense-bg text-w-expense` /
  `bg-w-income-bg text-w-income` at `text-[11px] font-semibold px-2 py-1`
- Hero: `bg-nebula-950 bg-[radial-gradient(120%_140%_at_20%_0%,#4A2595_0%,#241649_60%)]`
- Banner/icon buttons follow 03-components (`.w-motion-sm` transitions).

## Known drift (to reconcile)

| Drift | Spec | Web today | Action |
|---|---|---|---|
| Input density | 48 standard / 44 dense | some 36 (`py-1.5`) | adopt sunken+py-3 recipe (client-requested) |
| `sunken` fill | exists in spec | not yet in CSS vars | add `--w-sunken` + `bg-w-sunken` token |
| `danger` | alias of expense | not named | keep using `w-expense` classes |
| Shadows in dark | darker shadow color | single value | acceptable; revisit only with evidence |
| Shell layout | ledger rail desktop / bottom nav mobile | slim top bar only | landed 2026-11-10 |

## Implementation mapping (JSX → `html/template`)

Views live in `backend-go/resources/views/` and are embedded in the binary
(`resources/resources.go`); handlers render them with `web.View(name, data)`.

| Bun (`backend/src/…`) | Laravel Go (`backend-go/…`) |
|---|---|
| `views/layout.tsx` (shell, boot script, rail, bottom nav) | `resources/views/layout.html`; pages fill `{{define "content"}}`, title via `{{define "head"}}{{head "…"}}{{end}}` (`"%s · Wangku"`) |
| `views/landing.tsx`, login page in `routes/web.tsx` | `landing.html`, `login.html` |
| `views/home.tsx` | `home.html` (`handlers/web/home`) |
| `views/form.tsx` | `form.html` + `components/tx_form.html` (shared with the scan prefill) |
| `views/scan.tsx` | `scan.html`; htmx swaps render fragments `scan.result` / `scan.problem` |
| `views/rekap.tsx` (+ `KAT_COLORS`) | `rekap.html`; hue classes in `handlers/web/rekap/rekap.go` |
| admin pages in `routes/admin.tsx` | `resources/views/admin/*.html` (`admin/shell.html` = `AdminShell` head) |
| JSX components / props | `{{template "name" (dict …)}}` partials, typed `Page` structs per handler |
| `rupiah()` / date label helpers | view funcs `rupiah`, `tanggalLabel` (`bootstrap.Options().ViewFuncs`) |
| `class={cond ? "a" : "b"}` | `{{if …}}a{{else}}b{{end}}` inside `class="…"` — keep the class strings literal so Tailwind's content scan sees them |

Rules: copy class strings, never rebuild them from fragments (Tailwind only
ships classes it finds literally in `resources/views/**/*.html` and
`handlers/web/**/*.go`); a view change follows this folder first.

## Build mechanics

`public/app.css` is gitignored → the dev container builds it with
`docker compose run --rm app npm run css`; the production image runs
`npm run css` in its build stage. Safelist exists for dynamic category-hue
classes (`handlers/web/rekap`, formerly KAT_COLORS).
