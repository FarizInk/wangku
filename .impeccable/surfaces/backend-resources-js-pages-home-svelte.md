---
version: 1
slug: "backend-resources-js-pages-home-svelte"
primary_target: "backend/resources/js/pages/Home.svelte"
related_targets: ["backend/resources/js/layouts/Shell.svelte","backend/resources/js/components/Slip.svelte"]
---

# Surface brief: Wangku web app (in-app pages)

Scope: every signed-in web page (Home, Record/Edit, Scan, Recap, Download, Admin, Error). Landing and Login are out of scope and stay as built.
Mode: operate. Audience: Fariz and ~20 invited users, phone and desktop browsers about equally. Job: record fast, review the month.
Constraints: violet identity (#3A1E86 cover as on Landing); no sunken bottom-ruled inputs (owner rejected them); Archivo only; light and dark; 44px targets; JS ≤70KB gzip.
Open decisions: phone navigation model (restyle the existing Shell's model).

## Direction contract

THESIS: The month's money is shown as a violet banknote you own, printed with the same guilloche as the Landing cover; everything else is a calm, pill-shaped working app. It refuses the finance-dashboard card grid and the passbook's ruled ledger.

OWN-WORLD: Deep cover violet sidebar with faint guilloche waves; lilac-white ground; white rounded panels without shadows; category chips as hue pills with two-letter codes; fully rounded pill fields with a 1.5px border all round; money figures in narrow-width Archivo with tabular numerals and serial-style tracking; one rosette per page.

STORY: The visitor sees where the month stands in one glance (Spent on the banknote, Received and Left beside it), scans the latest entries by chip colour, and records a new one from the always-reachable Record action or side form.

FIRST VIEWPORT: 232px violet sidebar left with white active pill; page title "December 2026" with pill month stepper right; banknote panel full width of the main column (216px tall, 24px radius, inner frame, rosette top right, Spent 68px); entry rows below (date, chip, title + category, amount right); on desktop the Record form can sit as a 440px white side sheet.

FORM: Banknote (Rupiah security printing) fused with the train-line app style at Fariz's request; list position 1 (pick) fused with 7 (assigned); seed:ddf786a05651acb3

FINISH: "unreviewed and undocumented is unfinished; this build ends with the finish review, the verdict, DESIGN.md, and every shipping raster carrying its provenance"
