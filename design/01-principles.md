# 01 — Principles

Wangku is a personal finance tracker for under 20 people, built by one person,
used daily. The design bet: **speed and calm over cleverness**. Money is
sensitive and boring in the best way; the app should feel like a private
ledger, not a fintech product.

## 1. Number-first, chrome-last

The amount is the protagonist of every screen. Numbers get the largest weight,
tabular figures, and reserved space; labels shrink to captions around them.
Decorations never compete with a balance.

- Hero summary: `text-3xl` bold number, one-word caption in soft ink.
- List rows: amount right-aligned, its column never reflows.
- Android: amounts use `fontFeatureSettings: "tnum"` via the token type style.

## 2. One universe, two skies

One dark space and one light sky, identical in structure. Dark is the native
mood (deep space, brand purple glows like a nebula); light is its daytime
twin (lilac air, crisp surfaces). Structure, spacing, and hierarchy never
change between them — only the atmosphere does.

- Both themes ship on day one for every component; a theming bug is a release
  blocker.
- Dark `brand` is *lighter* than light `brand` (contrast, not variety — see
  tokens).

## 3. Quiet surfaces, loud intent

Everything sits on calm, low-chroma surfaces. Color appears only when it
carries meaning:

- purple = identity / primary action
- red (rose) = money leaving, destructive actions
- teal = money arriving, confirmations
- category hues = only on small chips and bars, never on backgrounds

If a screen needs more than one loud element, it has one too many.

## 4. One motion language

A single easing curve (`cubic-bezier(0.22, 1, 0.36, 1)` — fast start, soft
landing) drives everything. Motion appears where the user's eye needs
guidance:

- page/card entrance: fade + rise (once, not per-section)
- list entrance: same rise, staggered 35 ms, capped at 7 items
- tap feedback: scale to 0.99 (press) — not ripples-everywhere
- status changes: icon pop (spring, 0.4 s)

`prefers-reduced-motion` / Android accessible-motion collapses all of it to
instant. No parallax, no confetti, no bouncy numbers.

## 5. Comfortable density, editorial type

Wangku is used on phones, by humans, sometimes lying down. Touch targets ≥ 44
dp/px, inputs padded generously (see inputs — the compact default was
rejected), text never below 11 px. Plus Jakarta Sans carries the personality:
geometric, slightly rounded, confident without shouting.

## 6. Review before trust

The app never writes money data the user hasn't seen. AI-scan results always
arrive as a pre-filled form on the same confirm-and-save path as manual entry.
Design consequence: scan and manual entry must look like the *same* form —
the AI is a typist, not a wizard.

## 7. Same words everywhere

Buttons say what they do ("Save", "Add user"), the same action keeps the same
name across screens, errors state what happened and how to fix it, and empty
states invite the next step. The vocabulary table lives in `04-patterns.md`.
