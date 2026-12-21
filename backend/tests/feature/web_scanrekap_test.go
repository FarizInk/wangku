package feature_test

// Ported from backend/tests/web.scanrekap.test.ts, plus the markup of
// scan.tsx and rekap.tsx that the Go port checks against Bun's.

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/categories"
	"app/models"
	"app/rupiah"
	"app/services"
	"app/tests"
	"app/transactions"
)

// webScanUser is a signed-in web user with the AI settings stored and
// 9Router replaced by a fake that reads the good receipt.
func webScanUser(t *testing.T) (*laraveltest.Client, models.User, *fakeAI) {
	t.Helper()
	client, user := webUser(t, "budi")
	storeAISettings(t, client)
	ai := &fakeAI{answer: func(int) (map[string]any, error) { return goodReceipt(), nil }}
	services.From(client.Context()).AI = ai

	return client, user, ai
}

func webScan(client *laraveltest.Client, content []byte) *webtest.Response {
	return client.WithHeader("Referer", "http://localhost/scan").
		Upload("/scan-upload", nil, webtest.File{Field: "photo", Name: "struk.jpg", Content: content})
}

func TestScanUploadFlashesTheDraftAndRedirectsToTheScanPage(t *testing.T) {
	client, user, _ := webScanUser(t)

	webScan(client.WithoutRedirects(), []byte{1, 2, 3}).AssertRedirect("/scan")
	photo, err := model.Query[models.Photo]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	client.Disk("uploads").AssertExists(photo.Filename)

	client.Get("/scan").AssertOK().
		AssertInertia("Scan").
		AssertFlash("draft.pihak", "INDOMARET").
		AssertFlash("draft.amount", "29395").
		AssertFlash("draft.items.0.nama", "AQUA 600ML").
		AssertFlash("draft.dompet", "QRIS").
		AssertFlash("draft.tanggal", "2026-11-05").
		AssertFlash("draft.photoId", photo.ID).
		AssertFlash("draft.photo", photo.ID).
		AssertFlash("draft.source", "scan").
		AssertFlash("draft.arah", "out")
}

func TestScanPageProps(t *testing.T) {
	client, _ := webUser(t, "budi")

	client.Get("/scan").AssertOK().
		AssertInertia("Scan").
		AssertTitle("Scan receipt · Wangku").
		AssertPropMissing("values")
	res := client.Get("/scan").AssertInertia("Scan")
	if n := len(res.Prop[[]map[string]any]("categories")); n == 0 {
		t.Errorf("categories = %d, want the user's", n)
	}
}

func TestScanUploadItemsFillMissingSubtotals(t *testing.T) {
	client, _, ai := webScanUser(t)
	ai.answer = func(int) (map[string]any, error) {
		receipt := goodReceipt()
		receipt["items"] = []any{
			map[string]any{"nama": "AQUA 600ML", "qty": float64(1), "unit_price": float64(3500), "line_total": float64(3500)},
			// No subtotal: qty × price, as Bun's ScanResultForm filled it.
			map[string]any{"nama": "ROTI", "qty": float64(2), "unit_price": float64(4000)},
			// No price either: 0.
			map[string]any{"nama": "PLASTIK", "qty": float64(1)},
		}
		return receipt, nil
	}

	webScan(client, []byte{1, 2, 3}).AssertOK().AssertInertia("Scan").
		AssertFlash("draft.items.0.line_total", "3500").
		AssertFlash("draft.items.1.line_total", "8000").
		AssertFlash("draft.items.1.unit_price", "4000").
		AssertFlash("draft.items.2.unit_price", "").
		AssertFlash("draft.items.2.line_total", "0")
}

func TestScanUploadAIFailureFlashesAnEmptyDraftWithWarning(t *testing.T) {
	client, _, ai := webScanUser(t)
	client.TravelTo(time.Date(2026, 11, 10, 9, 0, 0, 0, time.UTC))
	ai.answer = func(int) (map[string]any, error) { return nil, nil }

	webScan(client, []byte{1, 2, 3}).AssertOK().AssertInertia("Scan").
		AssertFlash("draft.warnings.0", "AI failed to read the receipt").
		AssertFlash("draft.amount", "0").
		AssertFlash("draft.tanggal", "2026-11-10").
		AssertFlash("draft.items", []any{})
}

func TestScanUploadNeedsAPhotoUpTo10MB(t *testing.T) {
	client, _, ai := webScanUser(t)
	back := client.WithoutRedirects().WithHeader("Referer", "http://localhost/scan")

	const choose = "Choose a receipt photo first."
	back.Upload("/scan-upload", nil).AssertRedirect("/scan").AssertInvalidMessage("photo", choose)
	back.Upload("/scan-upload", nil, webtest.File{Field: "other", Name: "x.jpg", Content: []byte{1}}).
		AssertRedirect("/scan").AssertInvalidMessage("photo", choose)
	webScan(back, []byte{}).AssertRedirect("/scan").AssertInvalidMessage("photo", choose)
	webScan(back, make([]byte, 11<<20)).AssertRedirect("/scan").AssertInvalidMessage("photo", "Photo must be at most 10MB.")
	if ai.calls != 0 {
		t.Errorf("AI called %d times, want 0", ai.calls)
	}

	webScan(client, make([]byte, 10<<20)).AssertOK().AssertInertia("Scan").AssertFlash("draft.pihak", "INDOMARET")
}

// Web and API scans share one limit per user, as in Bun.
func TestScanUploadSharesTheAPIRateLimit(t *testing.T) {
	client, _, ai := webScanUser(t)
	api := client.WithToken(login(t, client, "budi", "pw123456"))

	for range 20 {
		scanPhoto(api, []byte{1}).AssertOK()
	}
	webScan(client, []byte{1}).AssertOK().AssertInertia("Scan").
		AssertFlash("draft.warnings.0", "Too many scans, try again later")
	if ai.calls != 20 {
		t.Errorf("AI called %d times, want 20", ai.calls)
	}
}

// Review Focus 5: a scanned slip that fails to save goes back to the scan
// page with the message under its field, and the photo stays unlinked and
// stored for the next try.
func TestScannedSlipValidationFailureKeepsThePhoto(t *testing.T) {
	client, user, _ := webScanUser(t)
	webScan(client.WithoutRedirects(), []byte{1, 2, 3}).AssertRedirect("/scan")
	photo, err := model.Query[models.Photo]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	client.WithoutRedirects().WithHeader("X-Inertia", "true").WithHeader("Referer", "http://localhost/scan").
		Post("/trx", url.Values{"arah": {"out"}, "tanggal": {"2026-11-05"}, "amount": {"abc"}, "photo": {photo.ID}, "source": {"scan"}}).
		AssertRedirect("/scan").
		AssertInvalidMessage("amount", "Amount must be a whole number, 0 or more.")

	kept, err := model.Query[models.Photo]().WhereEq("id", photo.ID).First(client.Context())
	if err != nil {
		t.Fatalf("photo row gone: %v", err)
	}
	if !kept.Temp {
		t.Errorf("photo = %+v, want it still temporary (unlinked)", kept)
	}
	client.Disk("uploads").AssertExists(kept.Filename)
}

func TestScanAndRecapSendGuestsToLogin(t *testing.T) {
	client := tests.New(t).WithoutRedirects()

	for _, res := range []*webtest.Response{
		client.Get("/scan"),
		client.Get("/rekap"),
		client.Upload("/scan-upload", nil, webtest.File{Field: "photo", Name: "struk.jpg", Content: []byte{1}}),
	} {
		if res.Status != http.StatusFound || !strings.HasSuffix(res.Header.Get("Location"), "/login") {
			t.Errorf("→ %d %q, want a redirect to /login", res.Status, res.Header.Get("Location"))
		}
	}
}

// recapData is web.scanrekap.test.ts's November: Food 25000 + 15000,
// Transport 8000, Salary 5000000, and a deleted 777000.
func recapData(t *testing.T, client *laraveltest.Client, user models.User) {
	t.Helper()
	food := categoryID(t, client, "out", "Food")
	transport := categoryID(t, client, "out", "Transport")
	salary := categoryID(t, client, "in", "Salary")

	upsert(t, client, user, webTx(func(in *transactions.Input) { in.Amount, in.KategoriID, in.Tanggal = 25000, &food, "2026-11-01" }))
	upsert(t, client, user, webTx(func(in *transactions.Input) { in.Amount, in.KategoriID, in.Tanggal = 15000, &food, "2026-11-02" }))
	upsert(t, client, user, webTx(func(in *transactions.Input) { in.Amount, in.KategoriID, in.Tanggal = 8000, &transport, "2026-11-03" }))
	upsert(t, client, user, webTx(func(in *transactions.Input) {
		in.Arah, in.Amount, in.KategoriID, in.Tanggal, in.UpdatedAt = "in", 5000000, &salary, "2026-11-01", "2026-11-01T08:00:00.000Z"
	}))
	deleted := webTx(func(in *transactions.Input) {
		in.Amount, in.KategoriID, in.Tanggal, in.UpdatedAt = 777000, &transport, "2026-11-04", "2026-11-04T08:00:00.000Z"
	})
	upsert(t, client, user, deleted)
	if _, err := transactions.SoftDelete(client.Context(), user.ID, deleted.ID, "2026-11-04T09:00:00.000Z"); err != nil {
		t.Fatal(err)
	}
}

func TestRecapPerCategoryTotalsExcludeDeleted(t *testing.T) {
	client, user := webUser(t, "budi")
	recapData(t, client, user)

	client.Get("/rekap?month=2026-11").AssertOK().
		AssertInertia("Recap").
		AssertTitle("Recap · Wangku").
		AssertProp("categoriesOut.0.name", "Food").
		AssertProp("categoriesOut.0.total", 40000).
		AssertProp("categoriesOut.0.totalLabel", "Rp 40.000").
		AssertProp("categoriesOut.1.name", "Transport").
		AssertProp("categoriesOut.1.totalLabel", "Rp 8.000").
		AssertProp("categoriesIn.0.name", "Salary").
		AssertProp("categoriesIn.0.totalLabel", "Rp 5.000.000").
		AssertProp("closing.out", 48000).
		AssertProp("closing.outLabel", "Rp 48.000").
		// The deleted 777000 is in no total and no row.
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("entries", 4).
				Each("entries", func(e *webtest.JSON) { e.Where("amount", func(a int) bool { return a != 777000 }).Etc() }).
				Each("categoriesOut", func(c *webtest.JSON) { c.Where("total", func(a int) bool { return a != 777000 }).Etc() })
		})
}

func TestRecapProps(t *testing.T) {
	client, user := webUser(t, "budi")
	recapData(t, client, user)
	// Another user's spending never shows.
	other := makeUser(t, client, "sari", "pw123456")
	upsert(t, client, other, webTx(func(in *transactions.Input) { in.Amount, in.Tanggal = 123456, "2026-10-05" }))
	// October, uncategorized: the trend's other bar.
	upsert(t, client, user, webTx(func(in *transactions.Input) { in.Amount, in.Tanggal = 12000, "2026-10-05" }))

	hues := categoryHues(t, client, user)
	client.Get("/rekap?month=2026-11").AssertOK().
		AssertInertia("Recap").
		AssertProp("month", "2026-11").
		AssertProp("monthLabel", "November 2026").
		AssertProp("prev", "2026-10").
		AssertProp("next", "2026-12").
		// Shares are of the largest category; hues are the categories' own slots.
		AssertProp("categoriesOut", []map[string]any{
			{"name": "Food", "total": 40000, "totalLabel": "Rp 40.000", "share": 1, "hue": hues["out/Food"]},
			{"name": "Transport", "total": 8000, "totalLabel": "Rp 8.000", "share": 0.2, "hue": hues["out/Transport"]},
		}).
		AssertProp("categoriesIn", []map[string]any{
			{"name": "Salary", "total": 5000000, "totalLabel": "Rp 5.000.000", "share": 1, "hue": hues["in/Salary"]},
		}).
		// Six months, June to November; November is the selected one.
		AssertInertiaMatches(func(props *webtest.JSON) { props.Count("trend", 6) }).
		AssertProp("trend.0", map[string]any{"month": "2026-06", "label": "JUN", "amountLabel": "", "height": 2, "selected": false}).
		// October is budi's 12000 alone; sari's 123456 would make it 135k.
		AssertProp("trend.4", map[string]any{"month": "2026-10", "label": "OCT", "amountLabel": "12k", "height": 25, "selected": false}).
		AssertProp("trend.5", map[string]any{"month": "2026-11", "label": "NOV", "amountLabel": "48k", "height": 100, "selected": true})
}

// The statement is Task 2's December: oldest first, a running balance from 0.
func TestRecapStatementProps(t *testing.T) {
	client, user := webUser(t, "budi")
	mk := func(arah, day string, amount int64, title string) {
		upsert(t, client, user, webTx(func(in *transactions.Input) {
			in.Arah, in.Tanggal, in.Amount, in.Title, in.Pihak = arah, day, amount, ptrTo(title), ptrTo("Warteg Bu Siti")
		}))
	}
	mk("in", "2026-12-15", 8500000, "December salary")
	mk("out", "2026-12-05", 210000, "Medicine")
	mk("in", "2026-12-03", 750000, "Freelance project")
	mk("out", "2026-12-14", 450000, "Electricity")

	res := client.Get("/rekap?month=2026-12").AssertOK().
		AssertInertia("Recap").
		AssertInertiaMatches(func(props *webtest.JSON) { props.Count("entries", 4) }).
		AssertProp("entries.0.balanceLabel", rupiah.Format(750000)).
		AssertProp("closing.net", 8590000).
		AssertProp("closing", map[string]any{
			"out": 660000, "in": 9250000, "net": 8590000,
			"outLabel": "Rp 660.000", "inLabel": "Rp 9.250.000", "netLabel": "+Rp 8.590.000",
		})
	res.AssertProp("entries.0", map[string]any{
		"id": res.Prop[string]("entries.0.id"), "date": "2026-12-03", "dateLabel": "03.12",
		"title": "Freelance project", "party": "Warteg Bu Siti", "wallet": "Tunai", "category": "", "hue": nil, "direction": "in",
		"amount": 750000, "amountLabel": "Rp 750.000", "balance": 750000, "balanceLabel": "Rp 750.000",
	})
	res.AssertProp("entries.2.balance", 90000).
		AssertProp("entries.2.direction", "out").
		AssertProp("entries.2.amountLabel", "Rp 450.000")
}

// A Home row, a Recap row and the Recap subtotal of one category share its
// name and hue slot.
func TestCategoryHueIsTheSameOnEveryPage(t *testing.T) {
	client, user := webUser(t, "budi")
	food := categoryID(t, client, "out", "Food")
	upsert(t, client, user, webTx(func(in *transactions.Input) { in.KategoriID = &food }))
	hue := categoryHues(t, client, user)["out/Food"]

	client.Get("/?month=2026-11").AssertOK().
		AssertProp("entries.0.category", "Food").
		AssertProp("entries.0.hue", hue)
	client.Get("/rekap?month=2026-11").AssertOK().
		AssertProp("entries.0.category", "Food").
		AssertProp("entries.0.hue", hue).
		AssertProp("categoriesOut.0.hue", hue)
}

// categoryHues maps "arah/nama" to the hue slot of each category user sees.
func categoryHues(t *testing.T, client *laraveltest.Client, user models.User) map[string]int {
	t.Helper()
	slots, err := categories.Hues(client.Context(), user.ID)
	if err != nil {
		t.Fatal(err)
	}
	cats, err := categories.List(client.Context(), user.ID, nil)
	if err != nil {
		t.Fatal(err)
	}
	hues := map[string]int{}
	for _, c := range cats {
		hues[c.Arah+"/"+c.Nama] = slots[c.ID]
	}

	return hues
}

func TestRecapOfAnEmptyMonth(t *testing.T) {
	client, user := webUser(t, "budi")
	recapData(t, client, user)

	client.Get("/rekap?month=2030-01").AssertOK().
		AssertInertia("Recap").
		AssertProp("entries", []any{}).
		AssertProp("closing.net", 0).
		AssertProp("closing.netLabel", "Rp 0").
		AssertProp("categoriesOut", []any{}).
		AssertProp("categoriesIn", []any{}).
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Each("trend", func(bar *webtest.JSON) { bar.Equals("height", 2).Equals("amountLabel", "").Etc() })
		})
}

// Every share is 0 when every category totals 0, never a division by zero.
func TestRecapSharesOfZeroTotals(t *testing.T) {
	client, user := webUser(t, "budi")
	upsert(t, client, user, webTx(func(in *transactions.Input) { in.Amount, in.Tanggal = 0, "2026-11-05" }))

	client.Get("/rekap?month=2026-11").AssertOK().
		AssertProp("categoriesOut", []map[string]any{
			{"name": "Uncategorized", "total": 0, "totalLabel": "Rp 0", "share": 0, "hue": nil},
		}).
		AssertProp("closing.netLabel", "Rp 0")
}

func TestRecapDefaultMonthAndUncategorized(t *testing.T) {
	client, user := webUser(t, "budi")
	client.TravelTo(time.Date(2026, 7, 4, 0, 0, 0, 0, time.UTC))

	// Default month = the clock's; nothing spent yet.
	client.Get("/rekap").AssertOK().
		AssertProp("month", "2026-07").
		AssertProp("monthLabel", "July 2026").
		AssertProp("categoriesOut", []any{}).
		AssertProp("categoriesIn", []any{})
	// Not a month: falls back to the clock's.
	client.Get("/rekap?month=2026-13").AssertOK().AssertProp("month", "2026-07")

	upsert(t, client, user, webTx(func(in *transactions.Input) { in.Amount, in.Tanggal = 500, "2026-07-02" }))
	client.Get("/rekap").AssertOK().
		AssertProp("categoriesOut.0.name", "Uncategorized").
		AssertProp("categoriesOut.0.hue", nil).
		AssertProp("categoriesOut.0.share", 1).
		AssertProp("closing.netLabel", "-Rp 500").
		AssertProp("trend.5.amountLabel", "1k")

	upsert(t, client, user, webTx(func(in *transactions.Input) { in.Amount, in.Tanggal = 2106000, "2026-07-03" }))
	client.Get("/rekap").AssertOK().AssertProp("trend.5.amountLabel", "2.107k")
}

// Names travel raw in the props; Svelte escapes them when it renders.
func TestRecapKeepsCategoryNamesRaw(t *testing.T) {
	client, user := webUser(t, "budi")
	cat := models.Category{UserID: &user.ID, Arah: "out", Nama: `<script>alert(1)</script>`}
	if err := model.Create(client.Context(), &cat); err != nil {
		t.Fatal(err)
	}
	upsert(t, client, user, webTx(func(in *transactions.Input) { in.KategoriID = &cat.ID }))

	client.Get("/rekap?month=2026-11").AssertOK().
		AssertProp("categoriesOut.0.name", `<script>alert(1)</script>`).
		AssertDontSeeHTML(`<script>alert(1)</script>`)
}
