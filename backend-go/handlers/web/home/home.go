// Package home serves "/": the public landing for guests, the app's home for
// signed-in users (backend/src/views/home.tsx).
package home

import (
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/calendar"
	"app/categories"
	"app/models"
	"app/transactions"
	"app/uploads"
)

// Landing is the data of the landing view.
type Landing struct {
	APKAvailable bool
}

// Page is the data of the home view: one month of the user's money.
type Page struct {
	MonthLabel       string
	Prev, Next       string
	Today, Yesterday string
	Keluar, Masuk    int64
	Days             []Day
}

// Net is the month's income minus its spending.
func (p Page) Net() int64 { return p.Masuk - p.Keluar }

// Day is the transactions of one date, newest first.
type Day struct {
	Tanggal string
	Rows    []Row
}

// Row is one transaction as the list shows it.
type Row struct {
	ID       string
	Arah     string
	Label    string
	Subtitle string
	Amount   int64
}

func Show(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user == nil {
		apk, err := model.Query[models.Setting]().WhereEq("key", uploads.APKSetting).Exists(r)
		if err != nil {
			return web.Fail(err)
		}

		return web.View("landing", Landing{APKAvailable: apk})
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
	summary, err := transactions.MonthSummary(r, user.ID, month)
	if err != nil {
		return web.Fail(err)
	}
	cats, err := categories.List(r, user.ID, nil)
	if err != nil {
		return web.Fail(err)
	}
	names := make(map[string]string, len(cats))
	for _, c := range cats {
		names[c.ID] = c.Nama
	}

	return web.View("home", Page{
		MonthLabel: calendar.MonthLabel(month),
		Prev:       calendar.ShiftMonth(month, -1),
		Next:       calendar.ShiftMonth(month, 1),
		Today:      now.Format("2006-01-02"),
		Yesterday:  now.AddDate(0, 0, -1).Format("2006-01-02"),
		Keluar:     summary.Keluar,
		Masuk:      summary.Masuk,
		Days:       byDay(txs, names),
	})
}

// byDay groups the list, already sorted by date, into days.
func byDay(txs []transactions.JSON, categoryNames map[string]string) []Day {
	var days []Day
	for _, tx := range txs {
		if len(days) == 0 || days[len(days)-1].Tanggal != tx.Tanggal {
			days = append(days, Day{Tanggal: tx.Tanggal})
		}
		day := &days[len(days)-1]
		day.Rows = append(day.Rows, row(tx, categoryNames))
	}

	return days
}

// row labels a transaction by its title, else its party, else its category
// (spec §16.12); the subtitle is the party under a title, else the category.
func row(tx transactions.JSON, categoryNames map[string]string) Row {
	title, pihak, category := text(tx.Title), text(tx.Pihak), ""
	if tx.KategoriID != nil {
		category = categoryNames[*tx.KategoriID]
	}
	r := Row{ID: tx.ID, Arah: tx.Arah, Amount: tx.Amount, Label: "Untitled", Subtitle: category}
	switch {
	case title != "":
		r.Label = title
	case pihak != "":
		r.Label = pihak
	case category != "":
		r.Label = category
	}
	if pihak != "" && title != "" {
		r.Subtitle = pihak
	}

	return r
}

func text(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}
