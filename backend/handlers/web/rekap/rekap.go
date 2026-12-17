// Package rekap serves GET /rekap: a month's statement with a running
// balance, its spending and income per category, and the six-month spending
// trend, as the Recap Inertia page.
package rekap

import (
	"math"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	"go.laravel.com/date"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/calendar"
	"app/models"
	"app/rupiah"
	"app/transactions"
)

// hueCount is the number of category hue slots (design/02-tokens.md). The
// page maps a slot index to a colour in CSS: emerald, sky, amber, rose,
// violet, teal, orange.
const hueCount = 7

// Props are the Recap page's props.
type Props struct {
	Month         string     `json:"month"`
	MonthLabel    string     `json:"monthLabel"`
	Prev          string     `json:"prev"`
	Next          string     `json:"next"`
	Entries       []Entry    `json:"entries"`
	Closing       Closing    `json:"closing"`
	CategoriesOut []Category `json:"categoriesOut"`
	CategoriesIn  []Category `json:"categoriesIn"`
	Trend         []Bar      `json:"trend"`
}

// Component names the page file.
func (Props) Component() string { return "Recap" }

// Entry is one statement row; Balance is the month's net up to and
// including it.
type Entry struct {
	ID           string `json:"id"`
	Date         string `json:"date"`
	DateLabel    string `json:"dateLabel"`
	Title        string `json:"title"`
	Party        string `json:"party"`
	Wallet       string `json:"wallet"`
	Direction    string `json:"direction"`
	Amount       int64  `json:"amount"`
	AmountLabel  string `json:"amountLabel"`
	Balance      int64  `json:"balance"`
	BalanceLabel string `json:"balanceLabel"`
}

// Closing is the month's closing line: total out, total in and the net
// kept. NetLabel carries a plus sign when the month kept money.
type Closing struct {
	Out      int64  `json:"out"`
	In       int64  `json:"in"`
	Net      int64  `json:"net"`
	OutLabel string `json:"outLabel"`
	InLabel  string `json:"inLabel"`
	NetLabel string `json:"netLabel"`
}

// Category is one category's subtotal. Share is its total over the largest
// category's (0–1), and 0 when every total is 0; Hue is its colour slot.
type Category struct {
	Name       string  `json:"name"`
	Total      int64   `json:"total"`
	TotalLabel string  `json:"totalLabel"`
	Share      float64 `json:"share"`
	Hue        int     `json:"hue"`
}

// Bar is one month of the spending trend; Height is a percentage of the
// tallest month, never below 2.
type Bar struct {
	Month       string  `json:"month"`
	Label       string  `json:"label"`
	AmountLabel string  `json:"amountLabel"`
	Height      float64 `json:"height"`
	Selected    bool    `json:"selected"`
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	month := r.URL.Query().Get("month")
	if !calendar.IsMonth(month) {
		month = date.Now(r).UTC().Format("2006-01")
	}

	statement, err := transactions.Statement(r, user.ID, month)
	if err != nil {
		return web.Fail(err)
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

	head.Merge(r, head.Head{Title: "Recap"})

	return inertia.RenderPage(Props{
		Month:         month,
		MonthLabel:    monthTitle(month),
		Prev:          calendar.ShiftMonth(month, -1),
		Next:          calendar.ShiftMonth(month, 1),
		Entries:       entries(statement.Entries),
		Closing:       closing(statement),
		CategoriesOut: categories(out),
		CategoriesIn:  categories(in),
		Trend:         trend(month, spent),
	})
}

func entries(rows []transactions.StatementEntry) []Entry {
	list := make([]Entry, len(rows))
	for i, e := range rows {
		list[i] = Entry{
			ID: e.ID, Date: e.Tanggal, DateLabel: dayMonth(e.Tanggal),
			Title: e.Title, Party: e.Pihak, Wallet: e.Dompet, Direction: e.Arah,
			Amount: e.Amount, AmountLabel: rupiah.Format(e.Amount),
			Balance: e.Balance, BalanceLabel: rupiah.Format(e.Balance),
		}
	}

	return list
}

func closing(s transactions.StatementPage) Closing {
	net := rupiah.Format(s.Net)
	if s.Net > 0 {
		net = "+" + net
	}

	return Closing{
		Out: s.Out, In: s.In, Net: s.Net,
		OutLabel: rupiah.Format(s.Out), InLabel: rupiah.Format(s.In), NetLabel: net,
	}
}

func categories(totals []transactions.CategoryTotal) []Category {
	var largest int64
	for _, t := range totals {
		largest = max(largest, t.Jumlah)
	}
	list := make([]Category, len(totals))
	for i, t := range totals {
		list[i] = Category{Name: t.Nama, Total: t.Jumlah, TotalLabel: rupiah.Format(t.Jumlah), Hue: hueOf(t.Nama)}
		if largest > 0 {
			list[i].Share = float64(t.Jumlah) / float64(largest)
		}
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
			Month:    m,
			Label:    label[:3],
			Height:   max(float64(s)/float64(tallest)*100, 2),
			Selected: m == month,
		}
		if s > 0 {
			bars[i].AmountLabel = strconv.FormatInt(jsRound(float64(s)/1000), 10) + "k"
		}
	}

	return bars
}

// monthTitle renders a month as "November 2026".
func monthTitle(month string) string {
	t, err := time.Parse("2006-01", month)
	if err != nil {
		return month
	}

	return t.Format("January 2006")
}

// dayMonth renders a day as the passbook's "03.12".
func dayMonth(day string) string {
	t, err := time.Parse(time.DateOnly, day)
	if err != nil {
		return day
	}

	return t.Format("02.01")
}

// hueOf hashes the name as rekap.tsx did: h = h*31 + UTF-16 code unit of
// each character's first unit, in 32 bits; the slot is h mod 7.
func hueOf(nama string) int {
	var h uint32
	for _, r := range nama {
		if r > 0xFFFF {
			r, _ = utf16.EncodeRune(r)
		}
		h = h*31 + uint32(r)
	}

	return int(h % hueCount)
}

// jsRound is JavaScript's Math.round.
func jsRound(x float64) int64 { return int64(math.Floor(x + 0.5)) }
