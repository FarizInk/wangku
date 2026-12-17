---
version: 1
slug: "backend-resources-js-pages-recap-svelte"
primary_target: "backend/resources/js/pages/Recap.svelte"
related_targets: ["backend/resources/views/rekap.html"]
---

# Surface: Recap (web)

- **Scope:** the monthly Recap page (`/rekap`) of the Wangku web app, rebuilt in Inertia + Svelte 5. It sets the shell (left rail, page ground, type, rules) that the other web pages (home, record, edit, scan, download, login, admin) inherit.
- **Mode:** Operate.
- **Audience:** Fariz and ~20 invited users reviewing their month, about equally on desktop and phone.
- **Job:** understand where the month's money went and how much was kept, then drill into or correct an entry.
- **Proof:** the month's net and per-category totals are readable in one glance, and every row reconciles to the running balance.
- **Constraints:** violet stays (brand commitment); light and dark; ≥44px targets; no CDN at runtime (self-host fonts); light page weight, short motion only; English UI; JSON API and Android untouched; `design/` updated with the web change.

## Direction contract

- **THESIS:** The recap is a printed bank passbook page, not a dashboard. It refuses the category default of gradient balance card + donut + card grid; one ruled statement with a running balance carries the month.
- **OWN-WORLD:** Deep passbook-cover violet `#3A1E86` rail with a faint guilloche, lavender page ground `#F4F1FB`, near-white sheet, ink `#1D1638`, out `#C13A63`, in `#1E7A6C`. Hairline rules only (no card boxes, no shadows), 4px baseline grid, two type sizes per region, tabular figures right-aligned in a dot-matrix numeral face; one rotated rubber stamp per page.
- **STORY:** The visitor sees what the month kept, scans each dated entry against the running balance, checks which category took most, then steps to another month, exports CSV, or records an entry.
- **FIRST VIEWPORT:** 232px violet cover rail (wordmark, five nav rows at 44px, active row is a sheet-colored tab). Main: month stepper + title top-left, Export / Record top-right. Below, a 2-column grid: the statement sheet (Date · Entry · Out · In · Balance, 40px rows, closing-balance row) with the "Kept" stamp lower-right; a 360px margin column with the month net at display size and "Where it went" category subtotals with thin bars.
- **FORM:** Bank passbook, position 3 in the ordered grounded list, seed:ddf786a05651acb3. Raises kept from declined challengers: timetable rack's two-size discipline; zoo-map's one dominant region; metro tiles' no-box rule; reference-setting's 1-device-pixel hairlines; Crouwel grid's 4px baseline; datamatics' right-aligned tabular figures.
- **FINISH:** "unreviewed and undocumented is unfinished; this build ends with the finish review, the verdict, DESIGN.md, and every shipping raster carrying its provenance"

## Open decisions

- Phone layout: cover rail collapses to a top cover band + bottom nav; the margin column moves above the statement.
- Dark mode: the sheet becomes deep violet-black, the rail stays cover violet; stamp keeps the expense red at reduced opacity.
