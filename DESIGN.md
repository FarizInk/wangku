---
name: Wangku
description: The month's money as a violet banknote you own.
colors:
  cover: "#3a1e86"
  cover-ink: "#e9e2ff"
  cover-soft: "#c4b5f0"
  cover-rule: "#5b42a3"
  on-cover: "#ffffff"
  ground: "#f6f4fb"
  ground-dark: "#110d1d"
  sheet: "#ffffff"
  sheet-dark: "#1a1530"
  ink: "#1d1638"
  ink-dark: "#ede9f7"
  soft: "#5e5578"
  soft-dark: "#a79fc0"
  rule: "#d9d2ec"
  rule-dark: "#342b52"
  bar: "#c9bfe6"
  bar-dark: "#4a3f72"
  field-edge: "#8a82a6"
  field-edge-dark: "#7b719d"
  field-focus: "#6d3fd4"
  field-focus-dark: "#b79cff"
  seg: "#f1eef8"
  seg-dark: "#2a2247"
  button: "#3a1e86"
  button-dark: "#6d3fd4"
  button-hover: "#2d1769"
  button-hover-dark: "#7c4fe0"
  brand: "#6d3fd4"
  link: "#6d3fd4"
  link-dark: "#b79cff"
  out: "#c13a63"
  out-dark: "#f093b1"
  out-fill: "#c13a63"
  in: "#1e7a6c"
  in-dark: "#57c7b4"
  in-fill: "#1e7a6c"
  chip-0: "#059669"
  chip-1: "#0284c7"
  chip-2: "#d97706"
  chip-3: "#e11d48"
  chip-4: "#7c3aed"
  chip-5: "#c026d3"
  chip-6: "#ea580c"
typography:
  display:
    fontFamily: "'Archivo Variable', system-ui, sans-serif"
    fontSize: "clamp(48px, 8.5cqi, 68px)"
    fontWeight: 800
    lineHeight: 1.1
    letterSpacing: "0.02em"
    fontFeature: "'tnum'"
    fontVariation: "'wdth' 78"
  headline:
    fontFamily: "'Archivo Variable', system-ui, sans-serif"
    fontSize: "28px"
    fontWeight: 800
    lineHeight: "32px"
    letterSpacing: "-0.01em"
    fontVariation: "'wdth' 108"
  title:
    fontFamily: "'Archivo Variable', system-ui, sans-serif"
    fontSize: "13px"
    fontWeight: 700
    lineHeight: "16px"
    letterSpacing: "0.12em"
  body:
    fontFamily: "'Archivo Variable', system-ui, sans-serif"
    fontSize: "15px"
    fontWeight: 400
    lineHeight: "20px"
    fontFeature: "'tnum'"
  label:
    fontFamily: "'Archivo Variable', system-ui, sans-serif"
    fontSize: "13px"
    fontWeight: 600
    lineHeight: "16px"
  money:
    fontFamily: "'Archivo Variable', system-ui, sans-serif"
    fontSize: "15px"
    fontWeight: 700
    lineHeight: "20px"
    letterSpacing: "0.01em"
    fontFeature: "'tnum'"
    fontVariation: "'wdth' 90"
  serial:
    fontFamily: "'Archivo Variable', system-ui, sans-serif"
    fontSize: "13px"
    fontWeight: 400
    lineHeight: "16px"
    letterSpacing: "0.3em"
    fontFeature: "'tnum'"
rounded:
  plate: "8px"
  panel: "16px"
  form-sheet: "18px"
  note: "24px"
  pill: "999px"
spacing:
  xs: "4px"
  sm: "8px"
  md: "12px"
  lg: "16px"
  xl: "24px"
  2xl: "32px"
  3xl: "48px"
  tap: "44px"
  rail: "232px"
  band: "56px"
components:
  button-primary:
    backgroundColor: "{colors.button}"
    textColor: "{colors.on-cover}"
    rounded: "{rounded.pill}"
    padding: "0 22px"
    height: "{spacing.tap}"
  button-primary-hover:
    backgroundColor: "{colors.button-hover}"
  button-primary-lg:
    height: "52px"
  button-secondary:
    textColor: "{colors.ink}"
    rounded: "{rounded.pill}"
    padding: "0 22px"
    height: "{spacing.tap}"
  button-danger:
    textColor: "{colors.out}"
    rounded: "{rounded.pill}"
    padding: "0 22px"
    height: "{spacing.tap}"
  field-input:
    backgroundColor: "{colors.sheet}"
    textColor: "{colors.ink}"
    typography: "{typography.body}"
    rounded: "{rounded.pill}"
    padding: "0 18px"
    height: "48px"
  field-input-dense:
    height: "40px"
  segment-track:
    backgroundColor: "{colors.seg}"
    rounded: "{rounded.pill}"
    padding: "{spacing.xs}"
  segment-option-selected:
    backgroundColor: "{colors.button}"
    textColor: "{colors.on-cover}"
    rounded: "{rounded.pill}"
    padding: "0 16px"
    height: "40px"
  category-chip:
    textColor: "{colors.on-cover}"
    rounded: "12px"
    width: "44px"
    height: "24px"
  banknote:
    backgroundColor: "{colors.cover}"
    textColor: "{colors.on-cover}"
    rounded: "{rounded.note}"
    padding: "26px 32px"
  statement:
    backgroundColor: "{colors.sheet}"
    textColor: "{colors.ink}"
    rounded: "{rounded.panel}"
  nav-item:
    textColor: "{colors.cover-ink}"
    rounded: "{rounded.pill}"
    padding: "0 12px"
    height: "{spacing.tap}"
  nav-item-active:
    backgroundColor: "{colors.on-cover}"
    textColor: "{colors.cover}"
---

# Design System: Wangku

> **Scope.** This file summarizes the Wangku **web app** for design tooling. The maintained spec is `design/` (start at `design/README.md`; for the web, `design/06-web.md` and "Web: banknote" in `design/02-tokens.md`). Where they differ, `design/` wins. Android keeps the separate Galaxy look, which this file does not describe.

## Overview

**Creative North Star: "The Banknote"**

The month's money is a violet banknote you own. One deep violet panel carries the month's spending, with a guilloche rosette, an inner frame and a serial line, the way security printing dresses a note. Everything around it is a calm working app: a lilac-white ground, white sheets, and pills for anything you tap.

The wow comes from precision in spacing, proportion and type, not from heavy effects. Archivo's width axis does much of the work: money is set narrow, page titles slightly wide. Motion is short and rare; there are no long transitions.

Confirmed rejections: sunken inputs with a bottom-only rule, the ruled passbook ledger, the finance-dashboard card grid, and a top navbar on desktop.

**Key Characteristics:**
- One violet banknote opens Home and Recap; the rest of the page stays quiet.
- The cover violet is identical in light and dark.
- White panels with hairline borders and no shadows.
- Pills for buttons, fields, segments, steppers and navigation.
- One typeface, Archivo, with narrow tabular money figures.

## Colors

One deep violet identity on a lilac-tinted neutral field, with rose and teal reserved for money direction. Source tokens are the `--w-*` properties in `backend/resources/css/tokens.css`; a `-dark` key above is the same token's value under `:root.dark`, and a key without one keeps its value in both modes.

### Primary
- **Cover Violet** (`cover`, #3a1e86): sidebar, phone band and tab bar, banknote, toast, Landing and Login ground. On it, text is `on-cover` or Pale Lilac (`cover-ink`, #e9e2ff), secondary text and the rosette are Soft Lilac (`cover-soft`, #c4b5f0), and hairlines, frames and hover fills are `cover-rule` (#5b42a3).
- **Button Violet** (`button`): the cover violet in light. In dark it becomes the brighter #6d3fd4, because the cover would vanish on the ground. Also the selected segment.
- **Bright Violet** (`brand`, `link`, `field-focus`, #6d3fd4): links, focus, the selected trend bar and upload progress. Links and focus lighten to #b79cff in dark.

### Secondary
- **Spent Rose** (`out`) and **Received Teal** (`in`): money direction as text, borders and bars. `out` is also the error and danger colour. `out-fill` and `in-fill` are the versions that carry white text; they do not lighten in dark.

### Tertiary
- **Category hues** (`chip-0` to `chip-6`: emerald, sky, amber, rose, violet, fuchsia, orange): chips and category bars only. A chip mixes its hue with 20% black so white letters stay readable, in both modes. Bars use the raw hue (`--w-hue-N`), which goes one step lighter in dark.

### Neutral
- **Lilac Ground** (`ground`): the page, and row hover inside a sheet.
- **Sheet** (`sheet`): panels, fields, the dialog.
- **Ink** (`ink`) and **Soft Ink** (`soft`): text, and secondary text or labels.
- **Rule** (`rule`): hairlines, panel borders, bar tracks. **Field Edge** (`field-edge`) is the stronger border for controls.
- **Segment Lilac** (`seg`): segment tracks and icon-button hover. **Trend Lilac** (`bar`): unselected trend bars.

### Named Rules
**The Same Note Rule.** The cover violet and everything printed on it look the same in light and dark. Only the ground, sheets and controls around it change.

**The Second Cue Rule.** Colour never carries meaning alone. Amounts carry a sign, direction buttons carry an arrow and a word, chips carry two letters beside the full name.

## Typography

**Display, Body and Label Font:** Archivo Variable (with system-ui, sans-serif), self-hosted in one Latin file with weight and width axes. The CSS sets width with `font-stretch`; the frontmatter records it as `wdth`. Numerals are tabular everywhere.

### Hierarchy
- **Display** (800, 48 to 68px by container, width 78%): the banknote amount only, with `Rp` split into a 26px unit.
- **Headline** (800, 28/32, width 108%): the page or month title; 24/28 below 900px. The dialog title uses the same voice at 22/28.
- **Title** (700, 13/16, uppercase): the heading of a panel, inside its top edge. Day headings within a list are the quieter form: 600, `soft`, 0.06em.
- **Body** (400, 15/20): text and form values. Row titles and navigation use 600, buttons 700.
- **Label** (600, 13/16): field labels in `soft`. Secondary row text, hints and errors are 13/16 at 400.
- **Money** (700, 15/20, width 90%): every other Rupiah figure. It steps to 22px beside the banknote amount and 40px in the entry form's amount pill.
- **Serial** (400, 13/16, 0.3em): the `WKU 2026 · 12 · 0008` line on the banknote.
- **Wordmark** (800, 24/28, width 112%): "Wangku" in the sidebar; 20px in the phone band, larger on Login and Landing.

### Named Rules
**The Narrow Money Rule.** Money is the only thing set narrow. Titles go slightly wide; body stays at normal width.

## Layout

- **Desktop (900px and up):** a sticky 232px violet sidebar and one main column with 32px top and 48px side padding, 1312px content maximum (880px in Admin).
- **Phone (below 900px):** a 56px violet band on top, a violet five-item tab bar at the bottom, 20px top and 16px side padding. Columns stack.
- **Recap:** `1fr 360px` with a 48px gap; one column below 1200px, with the two category lists side by side above the statement until 900px.
- **Entry form:** the form sheet plus a 360px action column (300px between 900 and 1200px). Field pairs become one column below 600px.
- **Rhythm:** spacing sits mostly on multiples of 4. 24px separates blocks and pads panels (16px on phones), 12px sits between the parts of a row, 8px between sibling buttons.
- **Targets:** 44px minimum (`tap`); 40px only for dense inline inputs and segment options. Statement rows are at least 56px.

## Elevation & Depth

There are no shadows. Depth is tonal: white sheets on the lilac ground, separated by a hairline border (`--w-hair`: 1px, 0.5px on high-density screens). The violet cover is the only strong layer. A dialog separates itself with a backdrop of `ink` at 45%.

**The Flat Paper Rule.** A surface is separated by tone and a hairline, never by a shadow, glow or blur.

## Shapes

- **Pill** (999px): buttons, single-line fields, segments, stepper buttons, navigation rows, toast, badges.
- **Panel** (16px): statement, category lists, Admin, Download and Error panels. The entry form's sheet is 18px.
- **Note** (24px): banknote, dialog, Login sheet, textarea, scan drop zone and receipt photo. The banknote's inner frame is inset 10px with a 16px radius.
- **Plate** (8px): Landing's two buttons, and the inset frame on Landing and Login. Landing keeps its plates on purpose.
- **Control borders** are 1.5px `field-edge` on all four sides; focused and invalid fields go to 2px.
- **Guilloche:** fine line work from security printing. The rosette is concentric rotated ellipses; the cover's waves are repeating radial line patterns in `cover-ink` at 16% opacity, masked so they fade away from content.

**The Pill Rule.** A control is a pill; a surface that holds content is a rounded panel. Do not swap the two. Landing's plates are the one exception.

## Components

Motion is one curve, `cubic-bezier(0.22, 1, 0.36, 1)`, at 160ms for state changes and 200ms for single entrances; `prefers-reduced-motion` removes all of it. The focus ring is 2px `link`, offset 2px, and `cover-ink` on the cover.

### Buttons
Plain and confident. Pills, 44px high; 52px for a form's main actions.
- **Primary:** `button` fill, white text; hover `button-hover`.
- **Secondary:** transparent with a `field-edge` border; hover border `ink`.
- **Danger:** `out` border and text; hover adds an 8% `out` tint. Never filled.
- Pressing moves a button down 1px. Disabled is 55% opacity.

### Chips
Two capital letters (12px, 800) on a 44 by 24px pill in the category's darkened hue. Without a category the chip reads OUT or IN on the direction fill. It is decorative: the name always sits beside it.

### Panels and Statement
White sheet, hairline border, 16px radius, a Title heading, then rows split by hairlines. The Statement is the main one: chip, title over a 13px `soft` detail line, signed amount at the right. The whole row is the link and hovers to `ground`. On phones titles may take two lines.

### Inputs
Pills with a visible edge all round: 48px, `sheet` fill, label above, indented 18px to line up with the text. Focus is a 2px `field-focus` border with no glow. Errors are a 2px `out` border plus a 13px message under the field.
- **Amount pill:** 72px high, 2px border and 40px figure in the direction colour, a faint rosette clipped at the right.
- **Segmented control:** a `seg` track with 40px options; the selected one fills with `button`, or with the direction fill for Out and In.

### Navigation
On the cover. Sidebar rows are 44px pills with an 18px line icon; hover fills `cover-rule`, and the active row is a white pill with violet text. The phone tab bar uses the same white pill, 48px high, icon over a 12px label.

### Month stepper
The month name as the page title at the left, two 44px round outlined buttons at the right.

### Banknote (signature)
A violet panel at least 216px high: `cover` fill, `cover-rule` border and inner frame. Left: a caption naming the figure, the display amount and the serial. Right: two supporting figures, bottom aligned. The rosette sits whole between them as a medallion when the panel is wide, bleeds off the top right corner when it is narrower, and fades to 25% behind the stacked text on phones.

**The One Note Rule.** At most one banknote per page, and it carries the month. It is not a card style for other content.

## Do's and Don'ts

### Do:
- **Do** take every colour from a `--w-*` token and check both light and dark.
- **Do** keep the cover violet at #3a1e86 in both modes.
- **Do** give every field a 1.5px border on all four sides, a pill radius and a `sheet` fill.
- **Do** set money in Archivo at width 90% with tabular numerals, and show a sign on every entry amount.
- **Do** keep tap targets at 44px or more; 40px is only for dense inline inputs and segment options.
- **Do** keep transitions at 160 to 200ms on the one easing curve.

### Don't:
- **Don't** use sunken inputs or a bottom-only rule.
- **Don't** return to the ruled passbook ledger. Hairlines between rows inside a rounded panel are fine; ruled ledger columns are not.
- **Don't** lay the page out as a finance-dashboard grid of metric cards.
- **Don't** put a top navbar on desktop. The violet band is for phones only.
- **Don't** add shadows, glows, blur or long transitions.
- **Don't** put a small label above a page title or panel heading. The banknote's caption names its figure and stays there.
- **Don't** restyle Landing's 8px plates as pills, or carry them into the signed-in app.
