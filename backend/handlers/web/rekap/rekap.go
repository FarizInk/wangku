// Package rekap serves GET /rekap: a month's statement with a running
// balance, its spending and income per category, and the six-month spending
// trend, as the Recap Inertia page.
package rekap

import (
	"math"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/calendar"
	"app/categories"
	"app/models"
	"app/rupiah"
	"app/transactions"
)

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
// including it. Category is empty and Hue null for a row without a category.
type Entry struct {
	ID           string `json:"id"`
	Date         string `json:"date"`
	DateLabel    string `json:"dateLabel"`
	Title        string `json:"title"`
	Party        string `json:"party"`
	Wallet       string `json:"wallet"`
	Category     string `json:"category"`
	Hue          *int   `json:"hue"`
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
// category's (0–1), and 0 when every total is 0; Hue is its colour slot,
// null for "Uncategorized".
type Category struct {
	Name       string  `json:"name"`
	Total      int64   `json:"total"`
	TotalLabel string  `json:"totalLabel"`
	Share      float64 `json:"share"`
	Hue        *int    `json:"hue"`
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
	hues, err := categories.Hues(r, user.ID)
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
		MonthLabel:    calendar.MonthTitle(month),
		Prev:          calendar.ShiftMonth(month, -1),
		Next:          calendar.ShiftMonth(month, 1),
		Entries:       entries(statement.Entries, hues),
		Closing:       closing(statement),
		CategoriesOut: subtotals(out, hues),
		CategoriesIn:  subtotals(in, hues),
		Trend:         trend(month, spent),
	})
}

func entries(rows []transactions.StatementEntry, hues map[string]int) []Entry {
	list := make([]Entry, len(rows))
	for i, e := range rows {
		list[i] = Entry{
			ID: e.ID, Date: e.Tanggal, DateLabel: calendar.DayMonth(e.Tanggal),
			Title: e.Title, Party: e.Pihak, Wallet: e.Dompet,
			Category: e.Kategori, Hue: hueOf(hues, e.KategoriID), Direction: e.Arah,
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

func subtotals(totals []transactions.CategoryTotal, hues map[string]int) []Category {
	var largest int64
	for _, t := range totals {
		largest = max(largest, t.Jumlah)
	}
	list := make([]Category, len(totals))
	for i, t := range totals {
		list[i] = Category{Name: t.Nama, Total: t.Jumlah, TotalLabel: rupiah.Format(t.Jumlah), Hue: hueOf(hues, t.KategoriID)}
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
			bars[i].AmountLabel = strings.TrimPrefix(rupiah.Format(jsRound(float64(s)/1000)), "Rp ") + "k"
		}
	}

	return bars
}

// hueOf is the category's slot; nil for no category.
func hueOf(hues map[string]int, id string) *int {
	hue, ok := hues[id]
	if !ok {
		return nil
	}

	return &hue
}

// jsRound is JavaScript's Math.round.
func jsRound(x float64) int64 { return int64(math.Floor(x + 0.5)) }
