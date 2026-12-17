// Package rekap serves GET /rekap: a month's spending and income per
// category and the six-month spending trend (backend/src/views/rekap.tsx).
package rekap

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf16"

	"go.laravel.com/date"
	"go.laravel.com/web"

	"app/calendar"
	"app/models"
	"app/transactions"
)

// hues are the category colours (design/02-tokens.md): a chip and a bar
// fill per slot, picked by a hash of the name. tailwind.config.js scans
// this file for the classes.
var hues = []hue{
	{"bg-emerald-50 dark:bg-emerald-950/40 text-w-income", "bg-emerald-600"},
	{"bg-sky-50 dark:bg-sky-950/40 text-sky-700 dark:text-sky-300", "bg-sky-600"},
	{"bg-amber-50 dark:bg-amber-950/40 text-amber-700 dark:text-amber-300", "bg-amber-600"},
	{"bg-rose-50 dark:bg-rose-950/40 text-rose-700 dark:text-rose-300", "bg-rose-600"},
	{"bg-violet-50 dark:bg-violet-950/40 text-violet-700 dark:text-violet-300", "bg-violet-600"},
	{"bg-teal-50 dark:bg-teal-950/40 text-teal-700 dark:text-teal-300", "bg-teal-600"},
	{"bg-orange-50 dark:bg-orange-950/40 text-orange-700 dark:text-orange-300", "bg-orange-600"},
}

type hue struct{ chip, bar string }

// Page is the data of the recap view.
type Page struct {
	MonthLabel string
	Prev, Next string
	Out, In    []Category
	TotalOut   int64
	Trend      []Bar
}

// Category is one category's line. Percent and Width are of the month's
// spending; only expenses show them.
type Category struct {
	Nama          string
	Jumlah        int64
	Chip, BarFill string
	Percent       int64
	Width         string
}

// Bar is one month of the trend.
type Bar struct {
	Label    string
	Keluar   string
	Height   string
	Selected bool
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	month := r.URL.Query().Get("month")
	if !calendar.IsMonth(month) {
		month = date.Now(r).UTC().Format("2006-01")
	}

	out, err := transactions.TotalsByCategory(r, user.ID, month, "out")
	if err != nil {
		return web.Fail(err)
	}
	in, err := transactions.TotalsByCategory(r, user.ID, month, "in")
	if err != nil {
		return web.Fail(err)
	}
	var spent [6]int64
	for i := range spent {
		sum, err := transactions.MonthSummary(r, user.ID, calendar.ShiftMonth(month, i-5))
		if err != nil {
			return web.Fail(err)
		}
		spent[i] = sum.Keluar
	}

	page := Page{
		MonthLabel: calendar.MonthLabel(month),
		Prev:       calendar.ShiftMonth(month, -1),
		Next:       calendar.ShiftMonth(month, 1),
		Out:        categories(out),
		In:         categories(in),
	}
	for _, c := range page.Out {
		page.TotalOut += c.Jumlah
	}
	for i := range page.Out {
		c := &page.Out[i]
		if page.TotalOut > 0 {
			share := float64(c.Jumlah) / float64(page.TotalOut) * 100
			c.Percent, c.Width = jsRound(share), jsNumber(max(share, 2))
		} else {
			c.Width = "0"
		}
	}
	page.Trend = trend(month, spent)

	return web.View("rekap", page)
}

func categories(totals []transactions.CategoryTotal) []Category {
	list := make([]Category, len(totals))
	for i, t := range totals {
		// Bun's bar reused the chip's dark fill (no fill in light mode);
		// the design's bar is the hue's 600.
		h := hueOf(t.Nama)
		list[i] = Category{Nama: t.Nama, Jumlah: t.Jumlah, Chip: h.chip, BarFill: h.bar}
	}

	return list
}

// trend is the six months up to month; the tallest bar is full height and
// none is below 2%.
func trend(month string, spent [6]int64) []Bar {
	tallest := int64(1)
	for _, s := range spent {
		tallest = max(tallest, s)
	}
	bars := make([]Bar, len(spent))
	for i, s := range spent {
		m := calendar.ShiftMonth(month, i-5)
		label, _, _ := strings.Cut(calendar.MonthLabel(m), " ")
		bars[i] = Bar{
			Label:    label[:3],
			Height:   jsNumber(max(float64(s)/float64(tallest)*100, 2)),
			Selected: m == month,
		}
		if s > 0 {
			bars[i].Keluar = strconv.FormatInt(jsRound(float64(s)/1000), 10) + "k"
		}
	}

	return bars
}

// hueOf hashes the name as rekap.tsx did: h = h*31 + UTF-16 code unit of
// each character's first unit, in 32 bits.
func hueOf(nama string) hue {
	var h uint32
	for _, r := range nama {
		if r > 0xFFFF {
			r, _ = utf16.EncodeRune(r)
		}
		h = h*31 + uint32(r)
	}

	return hues[h%uint32(len(hues))]
}

// jsRound is JavaScript's Math.round.
func jsRound(x float64) int64 { return int64(math.Floor(x + 0.5)) }

// jsNumber formats x as JavaScript prints a number (for the values here).
func jsNumber(x float64) string { return strconv.FormatFloat(x, 'f', -1, 64) }
