# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

- **Fariz.** The maintainer, and the user whose habits the product is shaped
  around.
- **Up to ~20 invited acquaintances.** Admin-created accounts; there is no
  public sign-up.

Each person records their own income and expenses in Indonesian Rupiah. Most
of these come from daily small purchases, often with a paper receipt.

The web app serves two roles. It is the fallback for people without the
side-loaded Android APK, and it is the place where people review their money.
It is opened about equally on phone browsers and on laptop or desktop
screens.

## Product Purpose

A private, fast personal-finance tracker:
- record a transaction in seconds;
- photograph a receipt and let AI prefill the form;
- understand where this month's money went.

Success on the web means two things:
- the recap ("Lihat rekap") is the moment people enjoy and come back for;
- entry never feels slower than on the phone app.

## Positioning

It is private and small:
- self-hosted by its maintainer for a known circle;
- no app stores, no ads, no bank linking;
- the AI only ever pre-fills, and the user always reviews before saving.

## Operating Context

Users record a purchase right after paying, often standing, with one hand
and a receipt in the other. They review the month later, at a desk or on a
couch.

Data syncs with the Android app (last-write-wins), so the web and the phone
show the same records.

An admin area covers:
- users (create, reset password, enable/disable);
- global categories;
- AI provider settings (OpenAI-compatible endpoint, e.g. Ollama Cloud);
- the APK download.

## Capabilities and Constraints

**Capabilities:**
- Transactions:
  - direction `in` or `out`, amount, date (`tanggal`);
  - optional title, party (`pihak`), wallet or payment method (`dompet`),
    note (`catatan`), receipt photo;
  - line items (`nama`, `qty`, `unit_price`, `line_total`).
- Categories:
  - admin-curated global ones plus per-user ones;
  - created inline from the form.
- Receipt scan: upload, AI draft, review in the same form.
- Monthly recap: totals, category breakdown, trend.
- APK download page.
- Login and logout. Admin pages.

**Constraints:**
- The backend is Laravel for Go v0.3.0.
- The web frontend is moving from `html/template` + htmx to Inertia +
  Svelte 5.
- The JSON API used by Android must not change, including its Indonesian
  field names.
- The UI copy is English. Data-domain strings stay Indonesian:
  - Rupiah formatting, e.g. `Rp 25.000`;
  - route paths such as `/rekap`, `/baru`, `/unduh`.
- Light and dark mode are both required.
- Tap targets are at least 44 px.
- Assets are self-hosted: no CDN.
- The app must stay lightweight. No heavy effects or long transitions.

## Brand Commitments

- The name is **Wangku**.
- **Violet/purple is the identity colour and must stay.** The current
  "Galaxy" look may otherwise be reworked: shape, typography, layout,
  components.
- Android keeps the current Galaxy design for now. The web leads, and
  `design/` must be updated with the web change.

## Evidence on Hand

- The dev database holds sample transactions across categories.
- There are real Indonesian receipt photos for scan testing (CORD dataset).
- There are no testimonials, metrics or press, and none should be invented.

## Product Principles

1. **Recording is never the bottleneck.** The fastest path is always one
   tap away.
2. **The user stays in control of AI.** Scan results are a draft to review,
   never a silent save.
3. **Review is the reward.** The recap should make a month of numbers
   instantly legible.
4. **Private and small.** Built for a known circle, so it carries no
   growth or engagement machinery.

## Accessibility & Inclusion

- Text and contrast meet WCAG AA in both themes.
- Tap targets are at least 44 px.
- `prefers-reduced-motion` is respected.
- The layout works from 360 px phones up to desktop.
