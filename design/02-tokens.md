# 02 — Tokens

The vocabulary. Every implementation maps 1:1 to these tables. When a value
isn't here, it doesn't exist.

Two systems live here: **Galaxy** (Android `WangkuTheme` only) and **Web: banknote** (the
Inertia + Svelte web pages, see the end of this file and `06-web.md`).
Android stays Galaxy.

## Color

### Theme tokens (change between light/dark)

| Token | Light | Dark | Role |
|---|---|---|---|
| `void` | `#F7F5FC` | `#14101F` | App background |
| `surface` | `#FFFFFF` | `#1F1932` | Cards, sheets, inputs |
| `sunken` | `#F1EEFA` | `#171226` | Wells *inside* a card (item rows, tracks, inline edit fields) |
| `ink` | `#241B3C` | `#EDE9F7` | Primary text, dominant numbers |
| `soft` | `#6E6584` | `#A79FC0` | Secondary text, labels above fields |
| `faint` | `#9C94B0` | `#70678C` | Tertiary text, timestamps, helper copy |
| `halo` | `#EDE7F8` | `#2C2446` | Borders, dividers, quiet fills |
| `brand` | `#6D3FD4` | `#8B5CF6` | Primary action, active pill, selection |
| `brand-strong` | `#5B32B4` | `#9D74F8` | Brand hover/pressed |
| `expense` | `#C13A63` | `#F093B1` | Money-out text |
| `expense-bg` | `#FBEBF0` | `#3B1C2B` | Money-out badge background |
| `income` | `#1E7A6C` | `#57C7B4` | Money-in text |
| `income-bg` | `#E3F4F1` | `#14332E` | Money-in badge background |
| `danger` | `#C13A63` | `#F093B1` | Destructive (alias of expense) |

### Fixed nebula scale (does not flip with theme)

Radial-gradient hero and glow shadows only. Light theme may tint very lightly;
dark theme leans on 800–950.

`nebula-50 #F3F0FC` · `100 #E7DFFA` · `200 #CBBDF4` · `300 #AC93ED` ·
`400 #8B5CF6` · `500 #7A4DE0` · `600 #6539C7` · `700 #5B32B4` · `800 #4A2595`
· `950 #241649`

### Category hues (chips/bars only — 7 slots, hash by name)

Chip: `bg: <hue>-50 (dark: <hue>-950/40)`, `text: <hue>-700 (dark: <hue>-300)`.
Bar: `<hue>-600`. Slot order after hash: emerald (reserved for income),
sky, amber, rose, violet, teal, orange.

### Contrast floor

Every text token must clear **4.5:1** against its expected background in *both
themes*; large numbers (≥ 24 px) clear 3:1. `faint` is for helper text only —
never for anything a user must read to act.

## Typography

One family everywhere: **Plus Jakarta Sans** (Fallbacks: Segoe UI / system-ui;
Android ships the TTF / uses Google Fonts).

| Style | Size/weight | Line height | Role |
|---|---|---|---|
| `display-md` | 30px / 800 | 36 | Hero amount only |
| `title-lg` | 20px / 700 | 28 | Page title |
| `title-sm` | 14px / 700 | 20 | Card/section title |
| `body` | 14px / 500 | 20 | List primary text, form values |
| `body-strong` | 16px / 600 | 24 | Row amounts |
| `caption` | 12px / 500 | 16 | Sub text, helper copy |
| `overline` | 11px / 600, +5% tracking, small-caps look | 16 | Day groups, section labels (used sparingly — never above arbitrary content) |

Numbers: always tabular figures in amounts, timestamps, and percentages.
Long-form ≥ 80-character measure is a bug — this app has none.

## Spacing & radius

Base 4. Values: `4 · 8 · 12 · 16 · 20 · 24 · 32 · 48`.

| Token | Value | Use |
|---|---|---|
| `radius-sm` | 8 | Chips, badges, tiny pills |
| `radius-md` | 12 | Menu items, list rows (Android cards), search bar |
| `radius-lg` | 16 | Cards, **all inputs** |
| `radius-xl` | 20–24 | Hero, sheets, modals, FAB |

Touch targets: **44 minimum**, 40 only in dense inline-edit rows (see
03-components). Screen gutter 16 (web max-width 672 content column).

## Elevation

| Level | Treatment | Use |
|---|---|---|
| `flat` | none | Inline rows inside a card |
| `raised` | shadow-sm + `radius-lg` | Cards, inputs, menus, pills |
| `floating` | shadow-lg + ring 1 `halo` | FAB, menus, bottom sheet |

Shadow color darkens in dark theme (see 06-web). Cards in dark get a hairline
`halo` border, light cards may go borderless with shadow only.

## Motion

| Token | Value | Use |
|---|---|---|
| `ease` | `cubic-bezier(0.22, 1, 0.36, 1)` | Everything |
| `speed-fast` | 150–200 ms | Press states, swaps |
| `speed-base` | 250–300 ms | Theme fade, small motions |
| `speed-rise` | 450 ms | Entrance (fade + 10px rise) |
| `stagger` | 35 ms / item, max 7 | List entrance |
| `spring-pop` | 400 ms, overshoot 1.56 | Icon/status pop (Android `spring(damping = 0.6)`) |
| `bar-wipe` | 700 ms ease-out | Summary/budget bars |

Reduced motion: every animated value above renders in its end state instantly.

## Web: banknote

The Inertia + Svelte web pages. CSS custom properties in
`backend/resources/css/tokens.css`; colours come only from these (category
hues are the allowed exception and live there too). Some token names predate
the banknote look and are kept (`--w-cover`, `--w-tab`).

### Colour

| Token | Light | Dark | Role |
|---|---|---|---|
| `--w-cover` | `#3A1E86` | `#3A1E86` | The violet: sidebar, phone band and tab bar, banknote panel, toast, selected segment |
| `--w-cover-ink` | `#E9E2FF` | `#E9E2FF` | Text and guilloche on the cover |
| `--w-cover-soft` | `#C4B5F0` | `#C4B5F0` | Secondary text and the rosette on the cover (6.6:1) |
| `--w-cover-rule` | `#5B42A3` | `#5B42A3` | Hairlines, panel border, hover fill on the cover |
| `--w-on-cover` | `#FFFFFF` | `#FFFFFF` | Text on the cover and on filled pills |
| `--w-ground` | `#F6F4FB` | `#110D1D` | Page ground |
| `--w-sheet` | `#FBFAFE` | `#1A1530` | White panels, statement, fields, dialog |
| `--w-tab` / `--w-tab-ink` | `#FBFAFE` / `#3A1E86` | `#1A1530` / `#E9E2FF` | Legacy pair, defined but no longer read by any page |
| `--w-ink` | `#1D1638` | `#EDE9F7` | Text, headings, hover border |
| `--w-soft` | `#5E5578` | `#A79FC0` | Secondary text, labels |
| `--w-rule` | `#D9D2EC` | `#342B52` | Row hairlines, panel borders, bar tracks |
| `--w-bar` | `#C9BFE6` | `#4A3F72` | Trend bars (unselected) |
| `--w-field-edge` | `#8A82A6` | `#7B719D` | Field, button and stepper borders (3.5:1 on the sheet, 3.3:1 on the ground) |
| `--w-field-focus` | `#6D3FD4` | `#B79CFF` | Focus border and ring on fields |
| `--w-seg` | `#F1EEF8` | `#0F0B1C` | Segmented track, hover fill of icon buttons |
| `--w-button` / `--w-button-hover` | `#3A1E86` / `#2D1769` | `#6D3FD4` / `#7C4FE0` | Primary pill (the cover violet would vanish on the dark ground) |
| `--w-out` / `--w-in` | `#C13A63` / `#1E7A6C` | `#F093B1` / `#57C7B4` | Money out / in as text, borders, bars |
| `--w-out-fill` / `--w-in-fill` | `#C13A63` / `#1E7A6C` | `#C13A63` / `#1E7A6C` | Direction fills that carry white text (5.2:1 in both modes) |
| `--w-brand` / `--w-brand-strong` | `#6D3FD4` / `#5B32B4` | `#6D3FD4` / `#7C4FE0` | Selected trend bar, upload progress, Login's button (hover `brand-strong`) |
| `--w-on-brand` | `#FFFFFF` | `#FFFFFF` | Text on brand (Login) |
| `--w-link` | `#6D3FD4` | `#B79CFF` | Links, global focus ring |
| `--w-selection` | `#DDD2F8` | `#4A3A85` | Text selection |
| `--w-sunken` | `#ECE7F7` | `#120E22` | Legacy: only Login still fills its inputs with it |
| `--w-chip-mix` | `80%` | `55%` | Share of the hue kept when a chip mixes it with black, so white text is at least 4.5:1 |
| `--w-hue-0…6` | emerald, sky, amber, rose, violet, teal, orange 600 | the same hues at 400 | Category hues (chips, bars), slot by name hash |

The cover is the same violet in both modes, so everything on it (sidebar,
banknote, toast, selected segment) is also the same in both modes.

### Type

Archivo Variable only (self-hosted, Latin, `wdth` + `wght` axes). Body 15/20,
small 13/16. Section heading 13/16 700, caps, +0.12em. Page and month title
28/32 700 at width 90% (24/28 on phones). Wordmark 24/28 800 at width 112%
(20 on phones). Dialog title 22/28 800 at width 108%. Tabular numerals
everywhere.

Money (`.money`): 700, width 90%, tabular, +0.01em. The banknote amount is the
one display figure: `clamp(48px, 8.5cqi, 68px)` 800 at width 78%, with a
26px `Rp` unit; its side figures are 22/28 700 at width 90%.

### Form

`--w-hair` 1px (0.5px at ≥ 2dppx) · `--w-radius` 8 · `--w-radius-sheet` 4 ·
`--w-radius-pill` 999 · `--w-radius-panel` 24 · `--w-tap` 44 · `--w-rail`
232 · `--w-band` 56 · 4px baseline · no shadows. White panels (statement,
category lists, admin ledgers, Download, Error) are 16px; the Slip sheet is 18.

### Motion

`--w-ease` `cubic-bezier(0.22, 1, 0.36, 1)` (the Galaxy `ease`) · `--w-fast`
160ms · `--w-base` 200ms. Reduced motion: nothing animates.
