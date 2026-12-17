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
		AssertSee("Food").
		AssertSee("Rp 40.000").
		AssertSee("Rp 8.000").
		AssertSee("Salary").
		AssertSee("Rp 5.000.000").
		AssertDontSee("777").
		AssertSee("<title>Recap · Wangku</title>")
}

func TestRecapMatchesBunMarkup(t *testing.T) {
	client, user := webUser(t, "budi")
	recapData(t, client, user)
	// Another user's spending never shows.
	other := makeUser(t, client, "sari", "pw123456")
	upsert(t, client, other, webTx(func(in *transactions.Input) { in.Amount, in.Tanggal = 123456, "2026-10-05" }))
	// October, uncategorized: the trend's other bar.
	upsert(t, client, user, webTx(func(in *transactions.Input) { in.Amount, in.Tanggal = 12000, "2026-10-05" }))

	res := client.Get("/rekap?month=2026-11").AssertOK().AssertDontSee("123")
	assertFragments(t, "recap", res.Body,
		`<a href="/rekap?month=2026-10" class="w-9 h-9 flex items-center justify-center text-w-soft hover:bg-w-halo rounded-full text-lg" aria-label="Previous month"><i data-lucide="chevron-left" class="w-5 h-5"></i></a>`,
		`<span class="font-bold text-sm tracking-widest">NOVEMBER 2026</span>`,
		`<a href="/rekap?month=2026-12" class="w-9 h-9 flex items-center justify-center text-w-soft hover:bg-w-halo rounded-full text-lg" aria-label="Next month">`,
		`<div class="grid lg:grid-cols-[minmax(0,7fr)_minmax(0,5fr)] gap-8 items-start">`,
		`<h2 class="text-xs font-semibold text-w-faint uppercase tracking-wide mb-1.5 px-1">Expenses by category</h2>`,
		`<div class="bg-w-surface rounded-2xl shadow-sm divide-y divide-w-halo w-stagger">`,
		// Food: 40000 of 48000; violet by the name hash.
		`<span class="text-[11px] font-semibold px-2 py-0.5 rounded-lg bg-violet-50 dark:bg-violet-950/40 text-violet-700 dark:text-violet-300">Food</span>`,
		`<span class="font-semibold tabular-nums">Rp 40.000</span>`,
		`<span class="text-xs text-w-faint tabular-nums w-9 text-right">83%</span>`,
		// Bars are the hue's 600 (design/02-tokens.md), not Bun's dark chip fill.
		`<div class="h-1.5 rounded-full transition-all duration-700 ease-out bg-violet-600"`,
		`style="width: 83.33333333333334%"`,
		`<span class="text-xs text-w-faint tabular-nums w-9 text-right">17%</span>`,
		`style="width: 16.666666666666664%"`,
		`<div class="px-4 py-3 flex justify-between font-semibold bg-w-halo rounded-b-2xl">`,
		`<span class="tabular-nums">Rp 48.000</span>`,
		`<h2 class="text-xs font-semibold text-w-faint uppercase tracking-wide mb-1.5 px-1">Income by category</h2>`,
		`<span class="text-[11px] font-semibold px-2 py-0.5 rounded-lg bg-sky-50 dark:bg-sky-950/40 text-sky-700 dark:text-sky-300">Salary</span>`,
		`<span class="font-semibold tabular-nums text-w-income">Rp 5.000.000</span>`,
		`<h2 class="text-xs font-semibold text-w-faint uppercase tracking-wide mb-1.5 px-1">6-month expense trend</h2>`,
		`<div class="flex items-end gap-2 h-36">`,
		// Six months, June to November; November is the selected one.
		`<span class="text-[10px] text-w-faint">JUN</span>`,
		`<span class="text-[10px] text-w-faint tabular-nums">12k</span>`,
		`<div class="w-full rounded-t-md bg-nebula-300/40 dark:bg-nebula-800"`,
		`style="height: 25%"`,
		`<span class="text-[10px] text-w-faint tabular-nums">48k</span>`,
		`<div class="w-full rounded-t-md bg-w-brand"`,
		`style="height: 100%"`,
		`style="height: 2%"`,
		`<span class="text-[10px] font-bold text-w-brand">NOV</span>`,
	)
	if strings.Contains(res.Body, `ease-out dark:bg-`) {
		t.Errorf("a bar uses the chip's dark fill")
	}
	if n := strings.Count(res.Body, `<div class="flex-1 flex flex-col items-center justify-end h-full gap-1">`); n != 6 {
		t.Errorf("trend has %d bars, want 6", n)
	}
	if strings.Contains(res.Body, "No expenses yet.") || strings.Contains(res.Body, "No income yet.") {
		t.Errorf("empty states shown for a month with data")
	}
	assertCSRFWired(t, res.Body)
}

func TestRecapEmptyMonthAndUncategorized(t *testing.T) {
	client, user := webUser(t, "budi")
	client.TravelTo(time.Date(2026, 7, 4, 0, 0, 0, 0, time.UTC))

	// Default month = the clock's; nothing spent yet.
	res := client.Get("/rekap").AssertOK().
		AssertSee("JULY 2026").
		AssertSee(`<div class="px-4 py-4 text-w-soft text-sm">No expenses yet.</div>`).
		AssertSee(`<div class="px-4 py-4 text-w-soft text-sm">No income yet.</div>`).
		AssertDontSee("rounded-b-2xl")
	if n := strings.Count(res.Body, `style="height: 2%"`); n != 6 {
		t.Errorf("%d minimum-height trend bars, want 6", n)
	}
	// Not a month: falls back to the clock's.
	client.Get("/rekap?month=2026-13").AssertOK().AssertSee("JULY 2026")

	upsert(t, client, user, webTx(func(in *transactions.Input) { in.Amount, in.Tanggal = 500, "2026-07-02" }))
	client.Get("/rekap").AssertOK().
		AssertSee(`text-violet-700 dark:text-violet-300">Uncategorized</span>`).
		AssertSee(`<span class="text-xs text-w-faint tabular-nums w-9 text-right">100%</span>`).
		AssertSee(`<span class="text-[10px] text-w-faint tabular-nums">1k</span>`)
}

func TestRecapEscapesCategoryNames(t *testing.T) {
	client, user := webUser(t, "budi")
	cat := models.Category{UserID: &user.ID, Arah: "out", Nama: `<script>alert(1)</script>`}
	if err := model.Create(client.Context(), &cat); err != nil {
		t.Fatal(err)
	}
	upsert(t, client, user, webTx(func(in *transactions.Input) { in.KategoriID = &cat.ID }))

	client.Get("/rekap?month=2026-11").AssertOK().
		AssertDontSeeHTML(`<script>alert(1)</script>`).
		AssertSeeHTML(`&lt;script&gt;alert(1)&lt;/script&gt;</span>`)
}
