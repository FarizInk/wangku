package trx

import (
	"context"
	"encoding/json"
	"strconv"

	"go.laravel.com/date"

	"app/categories"
	"app/transactions"
)

// Form is the data of the shared transaction form (backend/src/views/form.tsx):
// empty for a new transaction, filled from the stored one when editing or
// from a receipt's draft after a scan.
type Form struct {
	Action   string
	Warnings []string

	// AmountSet is true when the amount comes from a stored transaction or
	// a scanned receipt: the form's script then stops summing the items into it.
	AmountSet bool
	Source    string
	// Photo is posted back so a save keeps the receipt; SavedPhoto is the
	// stored transaction's, which the form links to.
	Photo, SavedPhoto string

	Arah, Tanggal, Amount, KategoriID string
	Title, Pihak, Dompet, Catatan     string
	Options                           []categories.Category
	CategoriesIn                      string
	CategoriesOut                     string
	Dompets                           []string
	Items                             []FormItem
}

// FormItem is a receipt line as the form's inputs hold it.
type FormItem struct {
	Nama, Qty, UnitPrice, LineTotal string
}

// Page is the data of the add/edit page.
type Page struct {
	Title   string
	Heading string
	Form    Form
}

// NewForm loads what the form offers the user: their categories for both
// directions and the wallets they used before.
func NewForm(ctx context.Context, userID, action string, tx *transactions.JSON) (Form, error) {
	f := Form{Action: action, Source: "manual", Arah: "out", Tanggal: date.Now(ctx).UTC().Format("2006-01-02")}
	if tx != nil {
		f.AmountSet, f.Source, f.Arah, f.Tanggal = true, tx.Source, tx.Arah, tx.Tanggal
		f.Amount = strconv.FormatInt(tx.Amount, 10)
		f.KategoriID, f.Title, f.Pihak, f.Dompet, f.Catatan = text(tx.KategoriID), text(tx.Title), text(tx.Pihak), text(tx.Dompet), text(tx.Catatan)
		f.Photo, f.SavedPhoto = text(tx.Photo), text(tx.Photo)
		for _, it := range tx.Items {
			lineTotal := ""
			if it.LineTotal != nil {
				lineTotal = strconv.FormatInt(*it.LineTotal, 10)
			}
			f.Items = append(f.Items, FormItem{
				Nama:      it.Nama,
				Qty:       strconv.FormatFloat(it.Qty, 'f', -1, 64),
				UnitPrice: strconv.FormatInt(it.UnitPrice, 10),
				LineTotal: lineTotal,
			})
		}
	}

	var in, out []categories.Category
	var err error
	if in, err = categories.List(ctx, userID, ptr("in")); err != nil {
		return f, err
	}
	if out, err = categories.List(ctx, userID, ptr("out")); err != nil {
		return f, err
	}
	f.Options = out
	if f.Arah == "in" {
		f.Options = in
	}
	if f.CategoriesIn, err = pairs(in); err != nil {
		return f, err
	}
	if f.CategoriesOut, err = pairs(out); err != nil {
		return f, err
	}
	f.Dompets, err = transactions.ListDompet(ctx, userID)

	return f, err
}

func text(s *string) string {
	if s == nil {
		return ""
	}

	return *s
}

// pairs is the [[id, nama], …] list the form's script swaps options from.
func pairs(cats []categories.Category) (string, error) {
	list := make([][2]string, len(cats))
	for i, c := range cats {
		list[i] = [2]string{c.ID, c.Nama}
	}
	b, err := json.Marshal(list)

	return string(b), err
}

func ptr[T any](v T) *T { return &v }
