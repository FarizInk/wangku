// Package scan serves the web receipt scan: GET /scan and the htmx partial
// POST /scan-upload of backend/src/routes/web.tsx, which pre-fills the shared
// transaction form from what the AI read.
package scan

import (
	"context"
	"io"
	"strconv"

	"go.laravel.com/web"

	"app/handlers/web/trx"
	"app/models"
	receipts "app/scan"
	"app/services"
	"app/uploads"
)

// Page is the data of the scan view: its result fragment shows Form, its
// problem fragment shows Problem.
type Page struct {
	Form    trx.Form
	Problem string
}

func Create(r *web.Request) *web.Response {
	return web.View("scan", Page{})
}

// Store scans the uploaded photo and answers the result fragment, which htmx
// puts in #hasil. Problems with the upload answer 200 with a message there
// too, as in Bun.
func Store(r *web.Request) *web.Response {
	var form struct {
		Photo *web.Upload `json:"photo"`
	}
	if err := r.BindInto(&form); err != nil || form.Photo == nil || form.Photo.Size == 0 {
		return problem("Choose a receipt photo first.")
	}
	if form.Photo.Size > receipts.MaxPhotoBytes {
		return problem("Photo must be at most 10MB.")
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
	f, err := draftForm(r, user.ID, result)
	if err != nil {
		return web.Fail(err)
	}

	return web.View("scan", Page{Form: f}).Fragment("scan.result")
}

func problem(message string) *web.Response {
	return web.View("scan", Page{Problem: message}).Fragment("scan.problem")
}

// draftForm is a new expense filled from the scan, as Bun's ScanResultForm
// built it: today when the receipt has no date, 0 when it has no total, and
// a missing subtotal is qty × price.
func draftForm(ctx context.Context, userID string, result receipts.Result) (trx.Form, error) {
	f, err := trx.NewForm(ctx, userID, "/trx", nil)
	if err != nil {
		return f, err
	}
	d := result.Draft
	f.AmountSet, f.Source, f.Photo, f.Warnings = true, "scan", result.PhotoID, result.Warnings
	f.Amount = "0"
	if d.Total != nil {
		f.Amount = strconv.FormatInt(*d.Total, 10)
	}
	if d.Tanggal != nil {
		f.Tanggal = *d.Tanggal
	}
	if d.Merchant != nil {
		f.Pihak = *d.Merchant
	}
	if d.MetodeBayar != nil {
		f.Dompet = *d.MetodeBayar
	}
	for _, it := range d.Items {
		var unitPrice int64
		item := trx.FormItem{Nama: it.Nama, Qty: strconv.FormatFloat(it.Qty, 'f', -1, 64)}
		if it.UnitPrice != nil {
			unitPrice = *it.UnitPrice
			item.UnitPrice = strconv.FormatInt(unitPrice, 10)
		}
		if it.LineTotal != nil {
			item.LineTotal = strconv.FormatInt(*it.LineTotal, 10)
		} else {
			item.LineTotal = strconv.FormatFloat(it.Qty*float64(unitPrice), 'f', -1, 64)
		}
		f.Items = append(f.Items, item)
	}

	return f, nil
}
