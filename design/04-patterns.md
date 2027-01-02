# 04 — Patterns

> **Web differs.** Month totals are the violet banknote panel, lists are the
> statement (a white panel of ruled rows with category chips), forms are the
> slip (pill fields, a segmented Out | In, one amount pill), feedback is a
> toast, and the shell is a violet sidebar with a top band and bottom tab bar
> on phones; see `06-web.md`. The Galaxy patterns below stay the Android spec.

Cross-platform flows. Each pattern names the layout rules that both web and
Android must follow.

## Transaction entry (the core flow)

```
┌──────────────────────────────────────┐
│ Add transaction                       │
│ ┌─────────────┐ ┌─────────────┐      │
│ │ Expense ●   │ │  Income     │  ← pill toggle, active = brand
│ └─────────────┘ └─────────────┘      │
│ Date                Amount (Rp)      │
│ [ 12 Nov 2026 ]     [ 0          ]   │  ← amount = biggest input,
│                                       │    body-strong 18 tabular
│ Category           Store / From      │
│ [ Makan ▾ ]        [ optional    ]   │
│ + new category (optional)             │
│ Wallet / method     Title             │
│ [ Cash, GoPay… ]    [ optional    ]   │
│ Note                                  │
│ [                                 ]   │
│ ▸ Details (optional)                  │  ← collapsed by default;
│   4-col item rows, qty × price        │    opens pre-filled from scan
│ ┌──────────────────────────────────┐  │
│ │             ✓ Save               │  │  ← primary, full width
│ └──────────────────────────────────┘  │
└──────────────────────────────────────┘
```

Rules:

- Direction toggle **resets nothing the user typed**; it swaps the category
  list, flips the "Store/From whom" label, and re-greys the amount.
- Auto-sum: amount follows item lines until the user edits it manually; the
  manual flag is sticky for the session (web: `data-manual`).
- All inputs 48 high, 16 radius, `sunken` fill inside the form sheet.
- Scan arrives here, pre-filled, flagged with a yellow→income-bg info banner
  (warnings list) — identical form, never a separate "AI result" screen.
- Save always lands back on Home with the new row visible (fresh entrance
  animation for that row only).

## List + inline edit (admin users / categories)

Table-like rows live INSIDE a card, one row = one record:

```
┌──────────────────────────────────────────────┐
│ Ⓐ admin          [••••••••] [key icon] [off] │
│   full access                                 │
│ Ⓑ budi           [••••••••] [key icon] [off] │
│   member                                      │
└──────────────────────────────────────────────┘
```

- Dense fields (44, radius-md) allowed here — but the row keeps its avatar +
  labels so context survives; password field carries a visible purpose.
- Inline edit commits on explicit tap (key/pen icon); never on blur.
- Destructive icon triggers a confirm; success returns as banner + the row
  updates in place.

## Feedback

- **Success**: redirect back + banner (map of fixed messages, no user input
  echoed). Copy is one sentence, states the result ("Password reset.").
- **Destructive**: confirm first (dialog), then banner on return.
- **Failure**: full error view for form POSTs ("Failed to save" + reason +
  back link); inline banner for partials. Error text names the fix
  ("Photo must be at most 10MB.").
- Android: same vocabulary in snackbars; destructive = dialog instead of
  confirm().

## Empty states

One line + the action that fills it. "No transactions this month yet." +
FAB remains the affordance (no illustrations, no cards). Admin lists show a
hint sentence under the card instead of inside it ("Deactivated users can't
log in; their data stays safe on the server.").

## Data display (summary/recap)

- Category bars: 6px track (`sunken`), fill = category hue `600`, animated
  wipe 700ms once on entrance; right-aligned tabular amounts, percent in
  caption.
- Trend (6 months): 5 bars, active month `brand`, others `nebula-300/40`
  (dark: `nebula-800`), month letters under each bar, values in caption
  ("29k").
- Numbers never truncate mid-format; long amounts shrink to `display-sm`
  before ellipses.

## Navigation (top level)

**"Ledger rail"** — the shell adapts by viewport, same items and words:

- **Desktop (≥ lg, 1024px+):** a fixed left rail, 232px, `surface` fill and
  `halo` right edge. Top: brand (wallet glyph + wordmark, brand color).
  Middle: Home, Recap, Scan receipt — active item = `halo` pill with `brand`
  text (quiet authority, not a loud pill). Bottom: Admin panel (admin
  only), theme toggle, Log out. The rail is the character of the web shell —
  a ledger's spine, not a generic sidebar; on dark theme it reads as the
  night edge of the page. Content column next to it is left-aligned with a
  generous max width, never centered under the rail.
- **Mobile (< lg):** the rail folds into a bottom navigation bar — 3
  destinations (Home, Recap, Scan) + FAB center. Theme and Log out live in a
  slim top bar with the brand. Same icons and words as the rail.
- Android matches the mobile branch: bottom navigation, 3 destinations;
  theme + settings under a menu entry (this is where the shell platforms
  genuinely differ — phone chrome vs window chrome).

Both: tappable items ≥ 44; active state always paired with the icon.

## Desktop content density (responsive targets)

The app is desktop-oriented but every page stays one column on phones.
Breakpoint plan (Galaxy: 1024px as the main switch, tablets get half-steps; the web
banknote look switches at 900px, see `06-web.md`):

- **Home:** hero summary spans full width; below it, tx list takes ~7/12 and
  a sticky "this month at a glance" column (Recap-lite: totals, top 3
  categories) takes ~5/12 on desktop. Mobile: stacked, glance column hidden.
- **Transaction form:** 2-col grid on desktop (direction toggle + amount
  row; category/store row; wallet/title row; note full; details full). The
  Save button anchors right on desktop, full-width on mobile.
- **Recap:** two-column dashboard — expenses-by-category left (dominant),
  income + trend right rail on desktop; mobile stacked.
- **Scan:** two-pane — upload pane left, result form right once a draft
  exists (the web draft, as flash data, fills the slip in place).
- **Admin:** shell unchanged (pill sub-nav), but grids get desktop columns:
  overview quick-links 2×2, metrics stay one strip; forms max-w stays quiet.
- **Landing:** already desktop-first (hero 2-col); unchanged.

Rule: a desktop layout may only re-*arrange* the mobile layout — never
re-structure it into different components. The list row, inputs, buttons
stay identical tokens.

## Vocabulary table (the same words everywhere)

| Concept | UI word | Notes |
|---|---|---|
| money out | Expense / expense | badge lowercase |
| money in | Income / income | badge lowercase |
| create transaction | Add transaction | FAB aria-label, page title |
| submit record | Save | never "Submit" |
| create entity | Add / Add user / Add category | button |
| reset password | Reset password | field: "new password" |
| deactivate/activate | Deactivate / Activate | user rows |
| rename | Rename | categories |
| month nav | Previous/Next month | aria |
| sign in | Sign in | button + title |
| log out | Log out | menu |
| scan | Scan receipt | page + button "Read receipt" |
| empty list | "No … yet." | pattern |
| changes the server lacks | "N entries not sent yet" | Android: sync caption, sign-out, lock screen |
| newer app released | "Wangku 1.4.0 is available" / Download | Android Home banner; the forced case is "Download the update" |
| app or server too old | "Update Wangku to keep going" / "Your server needs an update" | Android lock screen |

Errors never apologize; empty states never scold.
