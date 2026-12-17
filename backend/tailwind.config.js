/** @type {import('tailwindcss').Config} */
export default {
  darkMode: "class",
  // handlers/web/rekap holds the category hue classes (design/02-tokens.md).
  content: ["./resources/views/**/*.html", "./handlers/web/**/*.go"],
  theme: {
    extend: {
      fontFamily: {
        sans: ['"Plus Jakarta Sans"', '"Segoe UI"', "system-ui", "sans-serif"],
      },
      // Galaxy type scale (design/02-tokens.md) — tabular numerals on
      // amount-bearing styles via fontFeatureSettings.
      fontSize: {
        "display-md": ["30px", { lineHeight: "36px", fontWeight: "800", fontFeatureSettings: '"tnum"' }],
        "title-lg": ["20px", { lineHeight: "28px", fontWeight: "700" }],
        "title-sm": ["14px", { lineHeight: "20px", fontWeight: "700" }],
        body: ["14px", { lineHeight: "20px", fontWeight: "500" }],
        "body-strong": ["16px", { lineHeight: "24px", fontWeight: "600", fontFeatureSettings: '"tnum"' }],
        caption: ["12px", { lineHeight: "16px", fontWeight: "500" }],
        overline: ["11px", { lineHeight: "16px", fontWeight: "600", letterSpacing: "0.05em" }],
      },
      colors: {
        // Wangku theme tokens — defined as CSS vars (styles.css) so every
        // w-* class flips between light/dark automatically.
        w: {
          ink: "var(--w-ink)",
          soft: "var(--w-soft)",
          faint: "var(--w-faint)",
          void: "var(--w-void)",
          surface: "var(--w-surface)",
          sunken: "var(--w-sunken)",
          halo: "var(--w-halo)",
          brand: "var(--w-brand)",
          "brand-strong": "var(--w-brand-strong)",
          expense: "var(--w-expense-fg)",
          "expense-bg": "var(--w-expense-bg)",
          income: "var(--w-income-fg)",
          "income-bg": "var(--w-income-bg)",
        },
        nebula: {
          50: "#F3F0FC",
          100: "#E7DFFA",
          200: "#CBBDF4",
          300: "#AC93ED",
          400: "#8B5CF6",
          500: "#7A4DE0",
          600: "#6539C7",
          700: "#5B32B4",
          800: "#4A2595",
          900: "#3B2570",
          950: "#241649",
        },
      },
    },
  },
  safelist: [
    // category chips/bars are built dynamically (rekap.tsx) — safelist every
    // hue + alpha variant the generator can emit (design/02-tokens.md)
    { pattern: /^(bg|text|dark:bg|dark:text)-(emerald|sky|amber|rose|violet|teal|orange)-(\d+)(\/\d+)?$/ },
  ],
  plugins: [],
};
