# 03 — Components

> **Web differs.** The Galaxy anatomy below is Android's. The web banknote look
> has no shadows: white hairline panels, pill buttons and fields (48px, 40px
> dense inline, 1.5px `field-edge` border, `sheet` fill), a segmented pill for
> Out | In, and category chips; see `06-web.md` ("Shared classes", "Chip",
> "Button", "Banknote", "Statement", "Slip", "ConfirmDialog").

Anatomy over screenshots: each component lists its parts, states, and size
floor. Inputs are specified most carefully — the compact default is history.

## Input field (the workhorse)

Used by: transaction form, login, admin (users, categories, AI settings).
The client rejected the compact admin-style field; this is the replacement.

### Anatomy

```
Label (caption, soft)          [helper/hint (caption, faint)]
┌──────────────────────────────────────────────┐  ← radius-lg (16)
│  value text (body 14, ink)                   │  ← height 48 standard /
│  hover: border soft                          │     44 dense inline
│  focus: border brand + 2px halo-brand ring   │
└──────────────────────────────────────────────┘
```

- **Height**: 48 (standard). Dense variant 44 — allowed ONLY inside table-like
  inline edit rows (admin category row, user reset-password row). Never under
  40. Vertical padding ≥ 12, horizontal ≥ 14.
- **Surface**: `surface` card → input fill `sunken`; standalone on `void` →
  input fill `surface` + `halo` border. Never pure white/black.
- **Border**: 1px `halo`; hover `soft` (web) / pressed state (Android);
  focus `brand` + 2px ring at 20% brand; error `expense` + 1px.
- **Font**: value `body` 14/500, `ink`. Placeholder `faint` (never a label
  substitute — a visible label always exists).
- **Label** sits **outside**, above, `caption`/`soft`; optional helper text
  below in `faint`. Labels stay visible when filled (no float-in labels).
- **Password/reset fields**: label or purpose must be visible even when the
  field is rendered small (dense row) — the icon button next to it carries a
  tooltip and 44px hit area.
- **File input**: custom pill button (`brand` fill, white text, radius-sm)
  inside a `sunken` drop zone; native chip is unacceptable.
- **Read-only display**: value rendered as body text on `sunken`, no border.

### States

| State | Border | Fill | Extra |
|---|---|---|---|
| rest | `halo` | `sunken`/`surface` | — |
| hover | `soft` | same | desktop only |
| focus | `brand` | fill + ring 20% brand | caret `brand` |
| error | `expense` | same | message below in `expense`, caption |
| disabled | `halo` | `sunken` | text `faint` |

## Select

Same box as input + trailing chevron-down (`faint`, 16px). Native dropdown
menu is acceptable on both platforms; Android uses the Material3 menu restyled
with tokens.

## Button

| Variant | Fill | Text | Use |
|---|---|---|---|
| primary | `brand` → hover `brand-strong` | white | one per view: Save, Add |
| secondary | `halo` | `ink` | Cancel, secondary actions |
| ghost | transparent | `soft` → hover `brand` | toolbar, inline links |
| destructive-ghost | transparent | `expense` (hover bg `expense-bg`) | delete row |
| icon | transparent, 44 hit area, hover `halo` | `soft` → `brand` | row actions |

- Height 44 (full-width in forms, inline in toolbars), radius `lg`, label
  `body` 14/600. Press: scale 0.99 (web) / `scale(.99)` ripple-lite (Android).
- Icon + label: 6px gap, icon 18px. Primary never ships without a label.
- Loading: label → spinner, button stays sized, single spinner per view.

## FAB

56×56, radius-xl (20), `brand` fill, white 24px icon, `floating` elevation +
nebula glow (`nebula-600/30`). Bottom-end, 24 inset. One per screen, always
the screen's primary creation action.

## Card / list container

`surface`, radius-lg, `raised`. Multi-row lists divide with 1px `halo`
(`divide-y`), no inter-card margin when grouped. Group header = `overline`
style in `faint`, sits outside the card. Row padding 12–16 horizontal-safe.

## List row (transaction pattern)

```
[badge in|out]  title (body)          amount (body-strong, tabular)
                sub: pihak/category    [icon action 44]
```

- Left: direction badge (chip: `expense-bg/expense` or `income-bg/income`,
  radius-sm, caption 11/600, lowercase word).
- Middle: title 14/500 ink truncates; sub-line caption `faint`.
- Right: amount right-aligned `body-strong`, money-out = `ink`, money-in =
  `income`. Delete = destructive-ghost 44 icon.
- Tap target: whole row opens edit (≥ 44 high; comfortable 56–64).

## Chip / badge

Height 24, radius-sm, padding 2×8. Variants: direction (semantic colors),
category hue, `admin`/`saved` status (`brand` 10% bg + brand text), inactive
(`expense-bg` + expense text). Max one status chip per row.

## Pill nav (section switcher)

Surface container radius-lg padding 6; pill radius-md height 40; active =
`brand` fill + white text + icon; idle = soft text + icon, hover `halo`.
Scrolls horizontally on narrow phones; no borders between items.

## Metric strip

One card, three stats left-aligned, divided by 1px `halo`. Number =
`display-md`/28 800 tabular; label caption `faint` lowercase. Never center
numbers in independent boxes.

## Banner (success/error inline)

radius-lg, padding 12×16, icon 18 + text `body`. Success: `income` on
`income-bg`; error: `expense` on `expense-bg`. One per view, sits directly
under the page title, no auto-dismiss (dismissible by action, not timeout).

## Hero (home summary)

`nebula-950` fill + radial nebula-800→950 gradient, radius-xl, white text,
`display-md` number, caption nebula-200. The only place nebula fills a
surface. Works unchanged in both themes (it is always "night sky").

## Bottom sheet / dialog (Android) & confirm

Dim scrim (black 40%), sheet radius-xl top corners, title `title-sm`, body
`body` soft, actions = text buttons 44. Confirm destructive shows the record
name and states the verb ("Delete this transaction?").

## Avatar (admin/user rows)

32–36 circle, `halo` fill, initial `body` 600 `ink`. No photos for users in
v1.
