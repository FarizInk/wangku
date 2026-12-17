package trx

import (
	"context"
	"strconv"

	"go.laravel.com/date"

	"app/categories"
	"app/transactions"
)

// Form is the data of the transaction slip: empty for a new transaction, or
// filled from the stored one when editing. Slip turns it into the Slip
// component's props.
type Form struct {
	Action string
	Source string
	// Photo is posted back so a save keeps the receipt; SavedPhoto is the
	// stored transaction's, which the form links to.
	Photo, SavedPhoto string

	Arah, Tanggal, Amount, KategoriID string
	Title, Pihak, Dompet, Catatan     string
	Categories                        []Option
	Dompets                           []string
	Items                             []ItemValues
}

// Option is one category the Slip offers; it shows the ones of the chosen
// direction.
type Option struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Arah string `json:"arah"`
}

// Values are the slip's fields as the browser posts them back (the names
// readForm binds), so every value is text.
type Values struct {
	Arah         string       `json:"arah"`
	Tanggal      string       `json:"tanggal"`
	Amount       string       `json:"amount"`
	Kategori     string       `json:"kategori"`
	KategoriBaru string       `json:"kategori_baru"`
	Title        string       `json:"title"`
	Pihak        string       `json:"pihak"`
	Dompet       string       `json:"dompet"`
	Catatan      string       `json:"catatan"`
	Photo        string       `json:"photo"`
	Source       string       `json:"source"`
	Items        []ItemValues `json:"items"`
}

// ItemValues is a receipt row of the slip.
type ItemValues struct {
	Nama      string `json:"nama"`
	Qty       string `json:"qty"`
	UnitPrice string `json:"unit_price"`
	LineTotal string `json:"line_total"`
}

// Slip is what the Slip component takes: where it posts, what it holds, what
// it offers to pick from and the receipt photo it links to.
type Slip struct {
	Action      string   `json:"action"`
	Values      Values   `json:"values"`
	Categories  []Option `json:"categories"`
	Wallets     []string `json:"wallets"`
	PhotoID     string   `json:"photoId,omitempty"`
	SubmitLabel string   `json:"submitLabel"`
}

// Slip turns the form into the Slip's props.
func (f Form) Slip(submitLabel string) Slip {
	items := f.Items
	if items == nil {
		items = []ItemValues{}
	}
	wallets := f.Dompets
	if wallets == nil {
		wallets = []string{}
	}

	return Slip{
		Action: f.Action,
		Values: Values{
			Arah: f.Arah, Tanggal: f.Tanggal, Amount: f.Amount, Kategori: f.KategoriID,
			Title: f.Title, Pihak: f.Pihak, Dompet: f.Dompet, Catatan: f.Catatan,
			Photo: f.Photo, Source: f.Source, Items: items,
		},
		Categories:  f.Categories,
		Wallets:     wallets,
		PhotoID:     f.SavedPhoto,
		SubmitLabel: submitLabel,
	}
}

// NewForm loads what the form offers the user: their categories for both
// directions and the wallets they used before.
func NewForm(ctx context.Context, userID, action string, tx *transactions.JSON) (Form, error) {
	f := Form{Action: action, Source: "manual", Arah: "out", Tanggal: date.Now(ctx).UTC().Format("2006-01-02")}
	if tx != nil {
		f.Source, f.Arah, f.Tanggal = tx.Source, tx.Arah, tx.Tanggal
		f.Amount = strconv.FormatInt(tx.Amount, 10)
		f.KategoriID, f.Title, f.Pihak, f.Dompet, f.Catatan = text(tx.KategoriID), text(tx.Title), text(tx.Pihak), text(tx.Dompet), text(tx.Catatan)
		f.Photo, f.SavedPhoto = text(tx.Photo), text(tx.Photo)
		for _, it := range tx.Items {
			lineTotal := ""
			if it.LineTotal != nil {
				lineTotal = strconv.FormatInt(*it.LineTotal, 10)
			}
			f.Items = append(f.Items, ItemValues{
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
	f.Categories = make([]Option, 0, len(out)+len(in))
	for _, c := range out {
		f.Categories = append(f.Categories, Option{ID: c.ID, Name: c.Nama, Arah: "out"})
	}
	for _, c := range in {
		f.Categories = append(f.Categories, Option{ID: c.ID, Name: c.Nama, Arah: "in"})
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

func ptr[T any](v T) *T { return &v }
