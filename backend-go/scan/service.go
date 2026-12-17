// Package scan turns a receipt photo into a transaction draft with 9Router,
// as Bun's services/scan.ts did. Run never fails a scan because of the AI:
// the photo is always kept and problems come back as warnings.
package scan

import (
	"context"
	"errors"
	"math"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/rate"
	"go.laravel.com/str"

	"app/models"
	"app/uploads"
)

// The warnings the Android client shows verbatim.
const (
	WarnNotConfigured = "AI is not configured yet"
	WarnTooMany       = "Too many scans, try again later"
	WarnFailed        = "AI failed to read the receipt"
)

// MaxPhotoBytes is the largest receipt photo the web and the API accept.
const MaxPhotoBytes = 10 << 20

// AttemptTimeout bounds one AI read, as Bun's AbortController did. A
// variable so tests can shorten it.
var AttemptTimeout = 25 * time.Second

// attempts is how many times Run asks the AI: one retry.
const attempts = 2

// RouteTimeout is the timeout of the routes that scan: every AI attempt run
// into its deadline plus room for the upload and storage. The framework's
// 30 s default would answer 503 during the retry, where Bun answered 200
// with the empty draft and a warning.
func RouteTimeout() time.Duration { return attempts*AttemptTimeout + 25*time.Second }

// tempTTL is how long an unclaimed photo is kept.
const tempTTL = 24 * time.Hour

// Item is a receipt line. UnitPrice and LineTotal are null when unreadable.
type Item struct {
	Nama      string  `json:"nama"`
	Qty       float64 `json:"qty"`
	UnitPrice *int64  `json:"unit_price"`
	LineTotal *int64  `json:"line_total"`
}

// Draft prefills the transaction form; it is always an expense.
type Draft struct {
	Arah        string  `json:"arah"`
	Merchant    *string `json:"merchant"`
	Tanggal     *string `json:"tanggal"`
	Total       *int64  `json:"total"`
	MetodeBayar *string `json:"metode_bayar"`
	Items       []Item  `json:"items"`
}

// Result is POST /api/scan's body.
type Result struct {
	Draft    Draft    `json:"draft"`
	PhotoID  string   `json:"photoId"`
	Warnings []string `json:"warnings"`
}

// EmptyDraft is the draft of a scan the AI could not read.
func EmptyDraft() Draft { return Draft{Arah: "out", Items: []Item{}} }

// Run stores the photo as a temp photo of the user, then asks ai to read it:
// at most 20 AI reads per user per hour, one retry. Only storage and
// database errors are returned.
func Run(ctx context.Context, ai Extractor, userID string, photo []byte, mime string) (Result, error) {
	if err := sweep(ctx); err != nil {
		return Result{}, err
	}
	id, err := store(ctx, userID, photo, mime)
	if err != nil {
		return Result{}, err
	}
	result := Result{Draft: EmptyDraft(), PhotoID: id, Warnings: []string{}}

	cfg, err := aiSettings(ctx)
	if err != nil {
		return Result{}, err
	}
	if !cfg.complete() {
		result.Warnings = append(result.Warnings, WarnNotConfigured)
		return result, nil
	}
	if _, err := rate.Attempt(ctx, "scan:"+userID, rate.PerHour(20)); err != nil {
		if _, ok := errors.AsType[*rate.TooManyAttemptsError](err); ok {
			result.Warnings = append(result.Warnings, WarnTooMany)
			return result, nil
		}
		return Result{}, err
	}

	for range attempts {
		if raw := extract(ctx, ai, photo, mime); raw != nil {
			result.Draft = Normalize(raw)
			return result, nil
		}
	}
	result.Warnings = append(result.Warnings, WarnFailed)

	return result, nil
}

// extract is one AI read within AttemptTimeout; nil when it failed.
func extract(ctx context.Context, ai Extractor, photo []byte, mime string) map[string]any {
	ctx, cancel := context.WithTimeout(ctx, AttemptTimeout)
	defer cancel()
	raw, err := ai.Extract(ctx, photo, mime)
	if err != nil {
		return nil
	}

	return raw
}

func store(ctx context.Context, userID string, photo []byte, mime string) (string, error) {
	p := models.Photo{ID: str.UUID(), UserID: userID, Temp: true}
	p.Filename = p.ID + "." + uploads.ExtOf(mime)
	if err := uploads.Disk().Put(ctx, p.Filename, photo); err != nil {
		return "", err
	}
	if err := model.Create(ctx, &p); err != nil {
		return "", errors.Join(err, uploads.Disk().Delete(ctx, p.Filename))
	}

	return p.ID, nil
}

// sweep deletes temp photos (file and row) older than a day.
func sweep(ctx context.Context) error {
	old, err := model.Query[models.Photo]().WhereEq("temp", true).
		WhereLt("created_at", date.Now(ctx).Add(-tempTTL)).Get(ctx)
	if err != nil {
		return err
	}
	for _, p := range old {
		if err := uploads.Disk().Delete(ctx, p.Filename); err != nil {
			return err
		}
		if err := model.Delete(ctx, &p); err != nil {
			return err
		}
	}

	return nil
}

// Normalize reads the AI's object the way Bun's rawReceiptSchema (zod 4)
// did: a field of the wrong type becomes null, amounts may be rupiah
// strings, a bad qty becomes 1, and one malformed item drops every item.
func Normalize(raw map[string]any) Draft {
	d := EmptyDraft()
	d.Merchant = stringOrNull(raw["merchant"])
	d.Tanggal = stringOrNull(raw["tanggal"])
	d.Total = rupiah(raw["total"])
	d.MetodeBayar = stringOrNull(raw["metode_bayar"])
	if list, ok := raw["items"].([]any); ok {
		d.Items = items(list)
	}

	return d
}

func items(list []any) []Item {
	out := make([]Item, 0, len(list))
	for _, v := range list {
		obj, ok := v.(map[string]any)
		if !ok {
			return []Item{}
		}
		nama, ok := obj["nama"].(string)
		if !ok {
			return []Item{}
		}
		out = append(out, Item{Nama: nama, Qty: qty(obj["qty"]), UnitPrice: rupiah(obj["unit_price"]), LineTotal: rupiah(obj["line_total"])})
	}

	return out
}

func stringOrNull(v any) *string {
	if s, ok := v.(string); ok {
		return &s
	}

	return nil
}

// rupiah is an integer amount, a rupiah string, or null.
func rupiah(v any) *int64 {
	switch v := v.(type) {
	case string:
		if n, ok := ParseRupiah(v); ok {
			return &n
		}
	case float64:
		if safeInteger(v) {
			n := int64(v)
			return &n
		}
	case int:
		n := int64(v)
		return &n
	}

	return nil
}

// qty is a positive number; strings may use a decimal comma. Else 1.
func qty(v any) float64 {
	n := 1.0
	switch v := v.(type) {
	case string:
		parsed, err := strconv.ParseFloat(strings.TrimSpace(strings.Replace(v, ",", ".", 1)), 64)
		if err != nil {
			return 1
		}
		n = parsed
	case float64:
		n = v
	case int:
		n = float64(v)
	}
	if n <= 0 || math.IsInf(n, 0) || math.IsNaN(n) {
		return 1
	}

	return n
}
