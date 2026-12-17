# Galaxy — the Wangku design language

Galaxy is the source of truth for how Wangku looks, moves, and speaks on
**Android** (Jetpack Compose). The **web** uses the **passbook** system (Inertia +
Svelte, `--w-*` CSS tokens), specified in `02-tokens.md` "Web: passbook" and
`06-web.md`; Android keeps Galaxy.
This folder is the *north star*, not a code library: it holds principles,
tokens, component anatomy, and patterns. Implementation lives in each app;
when an implementation contradicts this folder, this folder wins.

## Why a folder, not a package

Wangku runs on two platforms built at different speeds. A shared code library
would force one platform's shape onto the other. A design language travels
better as **spec**: both platforms consume the same tokens and anatomy, each in
its native idiom.

## Contents

| File | What it answers |
|---|---|
| [01-principles.md](01-principles.md) | Why Galaxy looks the way it looks. Read first. |
| [02-tokens.md](02-tokens.md) | Color, type, spacing, radius, elevation, motion — the vocabulary. |
| [03-components.md](03-components.md) | Anatomy of every component. Inputs get the most detail. |
| [04-patterns.md](04-patterns.md) | Forms, lists + inline edit, feedback, empty states, data display. |
| [05-android.md](05-android.md) | Mapping to Jetpack Compose (theme, recipes, motion). |
| [06-web.md](06-web.md) | Mapping to the passbook system: CSS vars + Svelte (what the backend ships). |

## Golden rules

1. **Change the spec first.** A new token or component variant starts here in a
   PR, then lands in both platforms. Never patch one platform quietly.
2. **No orphan styles.** Any color, radius, duration, or size used in an
   implementation must map to a token in `02-tokens.md`.
3. **Light and dark are first-class twins.** Every spec shows both; a
   component that works in only one theme is a bug.
4. **Anything tappable is ≥ 44px tall.** Dense variants floor at 40px (see
   inputs). This rule has no exceptions in either platform.

## Language policy

The app is **fully English**: code, comments, API fields, routes, and every
string a user reads. Indonesian appears only where the *data* demands it —
Rupiah formatting (`Rp 25.000`, Indonesian digit grouping) and the scan parser
prompt, which describes Indonesian receipts. Conversation between Fariz and
Claude stays Indonesian; everything shipped stays English.
