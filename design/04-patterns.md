# 04 — Patterns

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

Web: persistent header (logo left; Home, Recap, Scan right; theme + logout).
Android: bottom navigation, 3 destinations (Home, Recap, Scan); theme +
settings under the profile/menu entry. Same words and icons in both: `home`,
`chart-pie`, `scan-line`.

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

Errors never apologize; empty states never scold.
