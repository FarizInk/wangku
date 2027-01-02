# 05 — Android mapping (Jetpack Compose)

How the Galaxy tokens land in `WangkuTheme` (Plan 2). This is a recipe sheet,
not a copy-paste library — real code appears in the Android repo and follows
these names.

## Theme skeleton

```kotlin
// design token: single source in 02-tokens.md
data class GalaxyColors(
  val void: Color, val surface: Color, val sunken: Color,
  val ink: Color, val soft: Color, val faint: Color, val halo: Color,
  val brand: Color, val brandStrong: Color,
  val expense: Color, val expenseBg: Color,
  val income: Color, val incomeBg: Color,
  val nebula: List<Color>, // fixed scale, both themes
)
val LocalGalaxy = staticCompositionLocalOf<GalaxyColors> { error("GalaxyColors not provided") }
```

- Two `GalaxyColors` constants: `GalaxyLight`, `GalaxyDark` (hex values copied
  verbatim from 02-tokens.md — no "close enough" substitutions).
- Switch via `AppCompatDelegate.setDefaultNightMode()` + user pref in
  DataStore ("system" default — mirrors web localStorage fallback logic;
  anti-flash = `android:windowBackground` set to `void` in the theme XML so
  cold start never flashes).
- `MaterialTheme(colors = ..., typography = GalaxyTypography)` — every
  Composable reads `LocalGalaxy.current`; **no raw `Color(0x…)` literals
  outside the theme file**.

## Typography

Ship Plus Jakarta Sans as resource fonts (Regular 400 → ExtraBold 800). Map:

| Token style | Compose `TextStyle` |
|---|---|
| display-md | 30sp / ExtraBold / `platformStyle` tabular numerals |
| title-lg | 20sp / Bold |
| title-sm | 14sp / Bold |
| body | 14sp / Medium |
| body-strong | 16sp / SemiBold + tabular |
| caption | 12sp / Medium |
| overline | 11sp / SemiBold / letterSpacing 0.05em |

Tabular figures for amounts: `fontFeatureSettings = "tnum"` in
`body-strong`/`display-md`.

## Component recipes

- **Input field** → custom `GalaxyTextField` on `OutlinedTextField` defaults:
  height 48dp via `Modifier.height`, shape `RoundedCornerShape(16.dp)`,
  container `sunken`, border `halo` 1dp → focused `brand` 2dp, label pinned
  outside (not floating) via plain `Text` above.
- **Buttons** → `GalaxyButton(primary/secondary/ghost)` height 44dp,
  `RoundedCornerShape(16.dp)`; press feedback: `scale(.99f)` animated with
  Galaxy ease. No default Material ripples on pill/ghost.
- **Top bar** (brand, Settings): the app draws edge to edge, so the bar adds
  `statusBarsPadding()` and starts below the status bar.
- **Input hint:** the hint is the placeholder only; the line under a field is
  for its error.
- **Server** (sign-in and Settings): the address without `https://`, then a
  status line: an 8dp dot and the words, 44dp tall, tap to check again.
  "Online" (`income`), "Can't reach the server" (`expense`), "Checking…" and
  "You're offline" (`faint`). Settings adds "Default server" / "Custom server".
- **Change server:** on sign-in it opens a dialog (address, Save, Use default,
  Cancel). In Settings it asks first, signs out, and that dialog waits on the
  sign-in screen.
- **Confirm** (`GalaxyConfirm`): `surface`, 20dp radius, the question, then
  Cancel (secondary) above the destructive action.
- **Unsent entries:** signing out, or signing in as someone else, never drops
  them unasked: "3 entries not sent yet".
- **Receipt photo** (editor): "Attach photo" opens the system photo picker;
  with a photo the label reads "Receipt photo attached" and the button
  "Replace photo".
- **Recap** (the month summary, same figures as web `/rekap`): the Home
  month stepper on top (chevrons in 44dp `IconButton`s, "Previous month" /
  "Next month"), then the totals: "Spent" in `headlineMedium`, and below it
  "Received" and "Kept" (the net, `+` when the month kept money) in
  `bodyLarge`, each label in `soft`. Then "Expenses by category" and
  "Income by category" as cards of bar rows (hue chip, amount, percent, 6dp
  `sunken` track with the hue bar and the bar-wipe); empty copy "No
  expenses yet." / "No income yet.". Last, "Six months of spending": six
  columns, each ≥ 44dp wide and tappable to open that month, bar in `halo`,
  the selected month's bar and label in `brand`, amount above in
  `labelSmall`, 3-letter month below.
- **Monthly summary reminder** (Settings, "Reminders"): a 44dp row with
  the switch "Monthly summary reminder" (track `brand` when on), a `soft`
  line "On the 1st, a note that last month's summary is ready.", and, when
  Android has notifications off, "Notifications are off for Wangku" in
  `expense` with a secondary "Open settings" button. The reminder itself:
  channel "Monthly summary", title "Your November summary is ready", body
  "Tap to see what went out and what came in." — never amounts, since the
  phone may not have the web's latest entries until it syncs. Android 13+
  asks for the permission once, after the first sign-in.
- **Update banner** (Home, above the month stepper, only when the server
  was released with a newer app): a card (`surface`, 16dp radius, 1dp
  `halo` border, 16dp padding) with "Wangku 1.4.0 is available" in
  `bodyLarge` `ink`, "You have 1.3.0." in `bodySmall` `soft`, a primary
  "Download" button (opens the server's APK link in the browser) and a 44dp
  close `IconButton` ("Not now"), which hides it until a newer version.
- **Lock screen** (replaces everything, signed in or out, when the app and
  its server don't work together): centred column, 24dp padding, a 48dp
  `brand` icon, the title in `headlineSmall` `ink`, the reason in
  `bodyMedium` `soft`:
  - app too old: "Update Wangku to keep going" / "wangku.example.com
    needs Wangku 2.0.0 or newer. You have 1.4.0.", primary "Download the
    update", and under it "Updating keeps everything on this phone." in
    `bodySmall` `faint`;
  - server too old: "Your server needs an update" / "This app needs a
    server on Wangku 1.1.0 or newer, and wangku.example.com runs 1.0.5
    (or: an older version). Ask whoever runs it to update it." No download.
  Signed in, below: a card "3 entries not sent yet" (tap to expand: each
  entry's title, date and amount, deleted ones marked "Deleted"), and the
  line "They stay on this phone until they can be sent.", then "Change
  server" and "Log out" (secondary), through the sign-out confirmations.
  Signed out: only "Change server", which opens the server dialog. Offline
  never locks: the app goes by the last answer it got.
- **Losing unsent entries** (the sign-out confirmation): lists the entries
  (title, date, amount) under the message, at most 5 and "and 3 more".
- **FAB** → `FloatingActionButton(shape = RoundedCornerShape(20.dp))`,
  containerColor brand, glow via `shadow(elevation, shape, ambientColor =
  nebula600, spotColor = nebula600)`.
- **Cards/rows** → `surface` + `RoundedCornerShape(16.dp)` +
  `border(1.dp, halo)`; rows separated by `HorizontalDivider(halo)`.
- **Pill nav** → HorizontalRow in a `surface` container; active pill =
  `brand` + `RoundedCornerShape(12.dp)`.
- **Bottom sheet** → ModalBottomSheet with `RoundedCornerShape(topStart =
  topEnd = 20.dp)`.

## Motion recipes

| Token | Android recipe |
|---|---|
| ease / speed-rise | `tween(450, easing = CubicBezierEasing(0.22f, 1f, 0.36f, 1f))` |
| stagger | `AnimatedVisibility` in `LazyColumn` with `remember(index) { delay = index * 35 }`, cap 7 |
| spring-pop | `spring(dampingRatio = 0.6f, stiffness = MediumLow)` on icon scale |
| bar-wipe | `animateFloatAsState(700ms, galaxyEase)` on bar width fraction |
| reduced motion | `LocalAccessibilityManager`/`Settings.Global.ANIMATOR_DURATION_SCALE == 0` → skip animations |

## What Android gets that web doesn't pretend to

- Biometric unlock gate (design: keep the ledger behind one tap — same
  `void` background, centered wallet icon `w-icon-pop`).
- Offline-first sync affordances: small caption under the month header:
  "Syncing…", "Sync failed, will retry", "3 entries waiting to be sent"; conflict resolution stays LWW silently (no UI for it in v1).
- Bottom nav + hardware back — no header duplication.
