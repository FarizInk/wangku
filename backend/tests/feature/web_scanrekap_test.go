package feature_test

// Ported from backend/tests/web.scanrekap.test.ts, plus the markup of
// scan.tsx and rekap.tsx that the Go port checks against Bun's.

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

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
	return client.Upload("/scan-upload", nil, webtest.File{Field: "photo", Name: "struk.jpg", Content: content})
}

func assertFragments(t *testing.T, what, body string, fragments ...string) {
	t.Helper()
	for _, fragment := range fragments {
		if !strings.Contains(body, fragment) {
			t.Errorf("%s lacks %s", what, fragment)
		}
	}
}

func TestScanUploadPrefillsTheForm(t *testing.T) {
	client, user, _ := webScanUser(t)

	res := webScan(client, []byte{1, 2, 3}).AssertOK().
		AssertSee("INDOMARET").
		AssertSee("29395").
		AssertSee("AQUA 600ML").
		AssertSee("QRIS").
		AssertSee("2026-11-05").
		AssertSee(`name="photo"`).
		AssertSee("scan")

	photo, err := model.Query[models.Photo]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	res.AssertSee(`<input type="hidden" name="photo" value="` + photo.ID + `">`)
	client.Disk("uploads").AssertExists(photo.Filename)
}

func TestScanUploadAIFailureShowsEmptyFormWithWarning(t *testing.T) {
	client, _, ai := webScanUser(t)
	client.TravelTo(time.Date(2026, 11, 10, 9, 0, 0, 0, time.UTC))
	ai.answer = func(int) (map[string]any, error) { return nil, nil }

	webScan(client, []byte{1, 2, 3}).AssertOK().
		AssertSee("AI failed to read the receipt").
		AssertSee(`name="amount"`).
		AssertSee(`name="photo"`).
		AssertSee(`<input type="number" name="amount" min="0" step="1" value="0" required data-manual="1"`).
		AssertSee(`<input type="date" name="tanggal" value="2026-11-10" required`)
}

func TestScanPageHasTheUploadForm(t *testing.T) {
	client, _ := webUser(t, "budi")

	res := client.Get("/scan").AssertOK().
		AssertSee(`type="file"`).
		AssertSee("scan-upload").
		AssertSee("<title>Scan receipt · Wangku</title>")
	assertFragments(t, "scan page", res.Body,
		`<h1 class="text-xl font-bold mb-4">Scan receipt</h1>`,
		`<div class="grid lg:grid-cols-2 gap-8 items-start">`,
		`<form hx-post="/scan-upload" hx-target="#hasil" enctype="multipart/form-data" class="space-y-3">`,
		`<input type="file" name="photo" accept="image/*" capture="environment" required`,
		`class="w-full bg-w-surface border border-w-halo rounded-lg px-3 py-2 text-w-soft file:mr-3 file:rounded-md file:border-0 file:bg-w-brand file:px-3 file:py-1.5 file:text-white file:text-sm file:font-semibold">`,
		`<button type="submit" class="bg-w-brand text-white rounded-lg px-4 py-2 font-semibold hover:bg-w-brand-strong">`,
		`<span class="flex items-center justify-center gap-2"><i data-lucide="scan-line" class="w-5 h-5"></i> Read receipt</span>`,
		`<p class="text-xs text-w-faint mt-3">JPG, PNG or WebP up to 10MB. The AI drafts the form — nothing saves until you check it.</p>`,
		`<div id="hasil" class="lg:border-l lg:border-w-halo lg:pl-8"></div>`,
	)
	assertCSRFWired(t, res.Body)
}

func TestScanUploadMatchesBunMarkup(t *testing.T) {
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

	res := webScan(client, []byte{1, 2, 3}).AssertOK().
		AssertDontSee("<html").
		AssertDontSee("<title>")
	if !strings.HasPrefix(strings.TrimSpace(res.Body), `<div class="mt-4">`) {
		t.Errorf("partial starts %.60q, want the mt-4 wrapper", strings.TrimSpace(res.Body))
	}
	assertFragments(t, "scan result", res.Body,
		`el.scrollIntoView({ behavior: "smooth", block: "start" });`,
		`<input type="hidden" name="source" value="scan">`,
		`<input type="number" name="amount" min="0" step="1" value="29395" required data-manual="1"`,
		`<input type="text" name="pihak" value="INDOMARET"`,
		`<input type="text" name="dompet" value="QRIS"`,
		`<details class="bg-w-sunken border border-w-halo rounded-2xl p-4" open>`,
		`<input name="items[0][nama]" value="AQUA 600ML"`,
		`<input name="items[0][line_total]" type="number" step="1" min="0" value="3500"`,
		`<input name="items[1][line_total]" type="number" step="1" min="0" value="8000"`,
		`<input name="items[2][unit_price]" type="number" step="1" min="0" value=""`,
		`<input name="items[2][line_total]" type="number" step="1" min="0" value="0"`,
		`<form method="post" action="/trx" class="space-y-4" id="tx-form">`,
		`<input type="hidden" name="_token" value="`,
	)
	if strings.Contains(res.Body, "Receipt attached") {
		t.Errorf("a scan draft links no saved photo")
	}
}

func TestScanUploadNeedsAPhotoUpTo10MB(t *testing.T) {
	client, _, ai := webScanUser(t)

	const choose = `<p class="text-w-expense">Choose a receipt photo first.</p>`
	client.Upload("/scan-upload", nil).AssertOK().AssertSee(choose)
	client.Upload("/scan-upload", nil, webtest.File{Field: "other", Name: "x.jpg", Content: []byte{1}}).AssertOK().AssertSee(choose)
	webScan(client, []byte{}).AssertOK().AssertSee(choose)
	webScan(client, make([]byte, 11<<20)).AssertOK().AssertSee(`<p class="text-w-expense">Photo must be at most 10MB.</p>`)
	if ai.calls != 0 {
		t.Errorf("AI called %d times, want 0", ai.calls)
	}

	webScan(client, make([]byte, 10<<20)).AssertOK().AssertSee("INDOMARET")
}

// Web and API scans share one limit per user, as in Bun.
func TestScanUploadSharesTheAPIRateLimit(t *testing.T) {
	client, _, ai := webScanUser(t)
	api := client.WithToken(login(t, client, "budi", "pw123456"))

	for range 20 {
		scanPhoto(api, []byte{1}).AssertOK()
	}
	webScan(client, []byte{1}).AssertOK().
		AssertSee("Too many scans, try again later").
		AssertSee(`name="photo"`)
	if ai.calls != 20 {
		t.Errorf("AI called %d times, want 20", ai.calls)
	}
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

	client.Get("/rekap?month=2026-11").AssertOK().
		AssertInertia("Recap").
		AssertProp("month", "2026-11").
		AssertProp("monthLabel", "November 2026").
		AssertProp("prev", "2026-10").
		AssertProp("next", "2026-12").
		// Shares are of the largest category; hues by the name hash.
		AssertProp("categoriesOut", []map[string]any{
			{"name": "Food", "total": 40000, "totalLabel": "Rp 40.000", "share": 1, "hue": 4},
			{"name": "Transport", "total": 8000, "totalLabel": "Rp 8.000", "share": 0.2, "hue": 4},
		}).
		AssertProp("categoriesIn", []map[string]any{
			{"name": "Salary", "total": 5000000, "totalLabel": "Rp 5.000.000", "share": 1, "hue": 1},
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
		"title": "Freelance project", "party": "Warteg Bu Siti", "wallet": "Tunai", "direction": "in",
		"amount": 750000, "amountLabel": "Rp 750.000", "balance": 750000, "balanceLabel": "Rp 750.000",
	})
	res.AssertProp("entries.2.balance", 90000).
		AssertProp("entries.2.direction", "out").
		AssertProp("entries.2.amountLabel", "Rp 450.000")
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
			{"name": "Uncategorized", "total": 0, "totalLabel": "Rp 0", "share": 0, "hue": 4},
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
		AssertProp("categoriesOut.0.hue", 4).
		AssertProp("categoriesOut.0.share", 1).
		AssertProp("closing.netLabel", "-Rp 500").
		AssertProp("trend.5.amountLabel", "1k")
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
