// Package home serves "/": the Landing page for guests, and for signed-in
// users the Home page, this month's open page of the passbook.
package home

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/calendar"
	"app/categories"
	"app/models"
	"app/rupiah"
	"app/transactions"
	"app/uploads"
)

// Landing is the guest page's props: whether the APK can be downloaded yet.
type Landing struct {
	APKAvailable bool `json:"apkAvailable"`
}

// Component names the page file.
func (Landing) Component() string { return "Landing" }

// Props are the Home page's props.
type Props struct {
	Month      string  `json:"month"`
	MonthLabel string  `json:"monthLabel"`
	Prev       string  `json:"prev"`
	Next       string  `json:"next"`
	Summary    Summary `json:"summary"`
	Entries    []Entry `json:"entries"`
}

// Component names the page file.
func (Props) Component() string { return "Home" }

// Summary is the month so far: total out, total in and the net. NetLabel
// carries a plus sign when the month kept money.
type Summary struct {
	Out      int64  `json:"out"`
	In       int64  `json:"in"`
	Net      int64  `json:"net"`
	OutLabel string `json:"outLabel"`
	InLabel  string `json:"inLabel"`
	NetLabel string `json:"netLabel"`
}

// Entry is one row of the home list, newest first: a Recap entry without
// the running balance, plus the day it falls under ("Today", "Yesterday",
// "Thu, 5 Nov 2026") and its category's name and hue slot (null without one).
type Entry struct {
	ID          string `json:"id"`
	Date        string `json:"date"`
	DateLabel   string `json:"dateLabel"`
	DayLabel    string `json:"dayLabel"`
	Title       string `json:"title"`
	Party       string `json:"party"`
	Wallet      string `json:"wallet"`
	Category    string `json:"category"`
	Hue         *int   `json:"hue"`
	Direction   string `json:"direction"`
	Amount      int64  `json:"amount"`
	AmountLabel string `json:"amountLabel"`
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		apk, err := model.Query[models.Setting]().WhereEq("key", uploads.APKSetting).Exists(r)
		if err != nil {
			return web.Fail(err)
		}

		return inertia.RenderPage(Landing{APKAvailable: apk})
	}

	now := date.Now(r).UTC()
	month := r.URL.Query().Get("month")
	if !calendar.IsMonth(month) {
		month = now.Format("2006-01")
	}
	txs, err := transactions.ListByMonth(r, user.ID, month)
	if err != nil {
		return web.Fail(err)
	}
	sum, err := transactions.MonthSummary(r, user.ID, month)
	if err != nil {
		return web.Fail(err)
	}
	cats, err := categories.List(r, user.ID, nil)
	if err != nil {
		return web.Fail(err)
	}
	hues, err := categories.Hues(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}
	names := make(map[string]string, len(cats))
	for _, c := range cats {
		names[c.ID] = c.Nama
	}

	head.Merge(r, head.Head{Title: "Home"})

	days := dayLabels{
		today:     now.Format(time.DateOnly),
		yesterday: now.AddDate(0, 0, -1).Format(time.DateOnly),
	}
	entries := make([]Entry, len(txs))
	for i, tx := range txs {
		entries[i] = entry(tx, names, hues, days)
	}

	return inertia.RenderPage(Props{
		Month:      month,
		MonthLabel: calendar.MonthTitle(month),
		Prev:       calendar.ShiftMonth(month, -1),
		Next:       calendar.ShiftMonth(month, 1),
		Summary:    summary(sum),
		Entries:    entries,
	})
}

func summary(s transactions.Summary) Summary {
	net := s.Masuk - s.Keluar
	netLabel := rupiah.Format(net)
	if net > 0 {
		netLabel = "+" + netLabel
	}

	return Summary{
		Out: s.Keluar, In: s.Masuk, Net: net,
		OutLabel: rupiah.Format(s.Keluar), InLabel: rupiah.Format(s.Masuk), NetLabel: netLabel,
	}
}

type dayLabels struct{ today, yesterday string }

func (d dayLabels) of(day string) string {
	switch day {
	case d.today:
		return "Today"
	case d.yesterday:
		return "Yesterday"
	}

	return calendar.DayLabel(day)
}

// entry titles a transaction by its title, else its party, else its
// category, else "Untitled" (spec §16.12).
func entry(tx transactions.JSON, categoryNames map[string]string, hues map[string]int, days dayLabels) Entry {
	e := Entry{
		ID: tx.ID, Date: tx.Tanggal, DateLabel: calendar.DayMonth(tx.Tanggal), DayLabel: days.of(tx.Tanggal),
		Party: text(tx.Pihak), Wallet: text(tx.Dompet), Direction: tx.Arah,
		Amount: tx.Amount, AmountLabel: rupiah.Format(tx.Amount),
	}
	if tx.KategoriID != nil {
		e.Category = categoryNames[*tx.KategoriID]
		if hue, ok := hues[*tx.KategoriID]; ok {
			e.Hue = &hue
		}
	}
	switch title := text(tx.Title); {
	case title != "":
		e.Title = title
	case e.Party != "":
		e.Title = e.Party
	case e.Category != "":
		e.Title = e.Category
	default:
		e.Title = "Untitled"
	}

	return e
}

func text(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}
