// Package scan serves the web receipt scan: GET /scan and POST /scan-upload,
// which flashes what the AI read as a draft for the scan page's slip.
package scan

import (
	"context"
	"io"
	"strconv"

	"go.laravel.com/date"
	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/handlers/web/trx"
	"app/models"
	receipts "app/scan"
	"app/services"
	"app/uploads"
)

// Props are the Scan page's props: what the slip offers to pick from. The
// draft itself arrives in the flash, as `draft`.
type Props struct {
	Categories []trx.Option `json:"categories"`
	Wallets    []string     `json:"wallets"`
}

// Component names the page file.
func (Props) Component() string { return "Scan" }

// Draft is what the scan read, flashed for the page: the slip's values plus
// the photo's id and the warnings the AI raised.
type Draft struct {
	trx.Values
	PhotoID  string   `json:"photoId"`
	Warnings []string `json:"warnings"`
}

func Create(r *web.Request) *web.Response {
	form, err := trx.NewForm(r, models.CurrentUser(r).ID, "/trx", nil)
	if err != nil {
		return web.Fail(err)
	}
	head.Merge(r, head.Head{Title: "Scan receipt"})
	slip := form.Slip("Save")

	return inertia.RenderPage(Props{Categories: slip.Categories, Wallets: slip.Wallets})
}

// Store scans the uploaded photo and flashes the draft for the scan page.
// Problems with the upload go back to it as an error on `photo`.
func Store(r *web.Request) *web.Response {
	var form struct {
		Photo *web.Upload `json:"photo"`
	}
	if err := r.BindInto(&form); err != nil || form.Photo == nil || form.Photo.Size == 0 {
		return web.Invalid("photo", "Choose a receipt photo first.")
	}
	if form.Photo.Size > receipts.MaxPhotoBytes {
		return web.Invalid("photo", "Photo must be at most 10MB.")
	}
	file, err := form.Photo.Open()
	if err != nil {
		return web.Fail(err)
	}
	defer file.Close()
	photo, err := io.ReadAll(file)
	if err != nil {
		return web.Fail(err)
	}

	user := models.CurrentUser(r)
	result, err := receipts.Run(r, services.From(r).AI, user.ID, photo, uploads.PhotoMime(form.Photo.ContentType()))
	if err != nil {
		return web.Fail(err)
	}
	inertia.Flash(r, "draft", draft(r, result))

	return web.Redirect("/scan")
}

// draft is a new expense filled from the scan, as Bun's ScanResultForm built
// it: today when the receipt has no date, 0 when it has no total, and a
// missing subtotal is qty × price.
func draft(ctx context.Context, result receipts.Result) Draft {
	d := result.Draft
	v := trx.Values{
		Arah: "out", Amount: "0", Source: "scan", Photo: result.PhotoID,
		Tanggal: date.Now(ctx).UTC().Format("2006-01-02"),
		Items:   []trx.ItemValues{},
	}
	if d.Total != nil {
		v.Amount = strconv.FormatInt(*d.Total, 10)
	}
	if d.Tanggal != nil {
		v.Tanggal = *d.Tanggal
	}
	if d.Merchant != nil {
		v.Pihak = *d.Merchant
	}
	if d.MetodeBayar != nil {
		v.Dompet = *d.MetodeBayar
	}
	for _, it := range d.Items {
		var unitPrice int64
		item := trx.ItemValues{Nama: it.Nama, Qty: strconv.FormatFloat(it.Qty, 'f', -1, 64)}
		if it.UnitPrice != nil {
			unitPrice = *it.UnitPrice
			item.UnitPrice = strconv.FormatInt(unitPrice, 10)
		}
		if it.LineTotal != nil {
			item.LineTotal = strconv.FormatInt(*it.LineTotal, 10)
		} else {
			item.LineTotal = strconv.FormatFloat(it.Qty*float64(unitPrice), 'f', -1, 64)
		}
		v.Items = append(v.Items, item)
	}
	warnings := result.Warnings
	if warnings == nil {
		warnings = []string{}
	}

	return Draft{Values: v, PhotoID: result.PhotoID, Warnings: warnings}
}
