# 02 — Tokens

The vocabulary. Every implementation (web `w-*`, Android `WangkuTheme`) maps
1:1 to this table. When a value isn't here, it doesn't exist.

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
