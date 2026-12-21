package trx

import (
	"context"
	"math"
	"regexp"
	"strconv"
	"strings"

	"go.laravel.com/web"

	"app/categories"
	"app/clock"
	"app/transactions"
)

// txForm is the form as posted. Every field is text: the rules of Bun's
// parseTxForm decide what blank and malformed values mean.
type txForm struct {
	Arah         string     `json:"arah"`
	Tanggal      string     `json:"tanggal"`
	Amount       string     `json:"amount"`
	Kategori     string     `json:"kategori"`
	KategoriBaru string     `json:"kategori_baru"`
	Title        string     `json:"title"`
	Pihak        string     `json:"pihak"`
	Dompet       string     `json:"dompet"`
	Catatan      string     `json:"catatan"`
	Photo        string     `json:"photo"`
	Source       string     `json:"source"`
	Items        []itemForm `json:"items"`
}

// itemForm is a receipt row. Rows the browser removed leave gaps in the
// indexes (items[0], items[2]); binding orders the rest by index.
type itemForm struct {
	Nama      string `json:"nama"`
	Qty       string `json:"qty"`
	UnitPrice string `json:"unit_price"`
	LineTotal string `json:"line_total"`
}

// invalidError is a form the slip sends back, its message shown under the
// field.
type invalidError struct{ field, msg string }

func (e *invalidError) Error() string { return e.msg }

var tanggalPattern = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)

// readForm turns the posted form into the transaction id, stamped with the
// clock. A new category typed into the form is created, or reused when the
// user already has one of that name (spec §6).
func readForm(r *web.Request, userID, id string) (transactions.Input, error) {
	f, err := r.Bind[txForm]()
	if err != nil {
		return transactions.Input{}, err
	}

	items := []transactions.Item{}
	for _, row := range f.Items {
		if strings.TrimSpace(row.Nama) == "" {
			continue
		}
		it, err := readItem(row)
		if err != nil {
			return transactions.Input{}, err
		}
		items = append(items, it)
	}
	arah := "out"
	if f.Arah == "in" {
		arah = "in"
	}
	if !tanggalPattern.MatchString(f.Tanggal) {
		return transactions.Input{}, &invalidError{"tanggal", "Enter a valid date."}
	}
	if strings.TrimSpace(f.Amount) == "" {
		return transactions.Input{}, &invalidError{"amount", "Enter an amount."}
	}
	amount, ok := wholeNumber(f.Amount)
	if !ok {
		return transactions.Input{}, &invalidError{"amount", "Amount must be a whole number, 0 or more."}
	}
	for _, it := range items {
		if !(it.Qty > 0) {
			return transactions.Input{}, &invalidError{"items", "Item quantity must be more than 0."}
		}
	}
	kategori, err := category(r, userID, arah, f.Kategori, f.KategoriBaru)
	if err != nil {
		return transactions.Input{}, err
	}
	source := "manual"
	if f.Source == "scan" {
		source = "scan"
	}

	return transactions.Input{
		ID:         id,
		Arah:       arah,
		Tanggal:    f.Tanggal,
		Amount:     amount,
		Title:      trimmed(f.Title),
		KategoriID: kategori,
		Pihak:      trimmed(f.Pihak),
		Dompet:     trimmed(f.Dompet),
		Catatan:    trimmed(f.Catatan),
		Photo:      trimmed(f.Photo),
		Source:     source,
		Items:      items,
		UpdatedAt:  clock.ISO(r),
	}, nil
}

// readItem reads a row as Bun did: a blank qty is 1, a blank price 0, a
// blank subtotal none. The name is kept as typed.
func readItem(row itemForm) (transactions.Item, error) {
	it := transactions.Item{Nama: row.Nama, Qty: 1}
	if row.Qty != "" {
		it.Qty = number(row.Qty)
	}
	var ok bool
	if it.UnitPrice, ok = wholeNumber(row.UnitPrice); !ok {
		return it, &invalidError{"items", "Item price must be a whole number, 0 or more."}
	}
	if strings.TrimSpace(row.LineTotal) != "" {
		total, ok := wholeNumber(row.LineTotal)
		if !ok {
			return it, &invalidError{"items", "Item subtotal must be a whole number, 0 or more."}
		}
		it.LineTotal = &total
	}

	return it, nil
}

func category(ctx context.Context, userID, arah, picked, typed string) (*string, error) {
	typed = strings.TrimSpace(typed)
	if typed == "" {
		return trimmed(picked), nil
	}
	created, err := categories.CreateForUser(ctx, userID, arah, typed)
	if err == nil {
		return &created.ID, nil
	}
	existing, listErr := categories.List(ctx, userID, &arah)
	if listErr != nil {
		return nil, listErr
	}
	for _, c := range existing {
		if c.Nama == typed {
			return &c.ID, nil
		}
	}

	return nil, &invalidError{"kategori_baru", err.Error()}
}

// number reads text as JavaScript's Number did: surrounding space ignored,
// blank is 0, anything else not a number is NaN.
func number(s string) float64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	n, err := strconv.ParseFloat(s, 64)
	if err != nil || math.IsInf(n, 0) {
		return math.NaN()
	}

	return n
}

// wholeNumber reads a non-negative integer (blank is 0, as Number("") was),
// at most 2^53 so it round-trips through the APK's JSON.
func wholeNumber(s string) (int64, bool) {
	n := number(s)
	if n != math.Trunc(n) || n < 0 || n > 1<<53 {
		return 0, false
	}

	return int64(n), true
}

func trimmed(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}

	return &s
}
