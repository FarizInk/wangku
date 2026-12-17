package feature_test

// Ported from backend/tests/web.home.test.ts, plus the structure of the
// home page and its delete button that the Go port checks against Bun's
// markup.

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/str"

	"app/database/seeders"
	"app/models"
	"app/tests"
	"app/transactions"
)

// webUser seeds the default categories (and the bootstrap admin), makes a user and signs them in
// through the real login form; the client then carries their session.
func webUser(t *testing.T, username string) (*laraveltest.Client, models.User) {
	t.Helper()
	seeders.Out = io.Discard
	client := tests.New(t).Seed("bootstrap")
	user := makeUser(t, client, username, "pw123456")
	signIn(client, username, "pw123456").AssertAuthenticatedAs(&user)

	return client, user
}

// webTx is a transaction as web.home.test.ts's mkTx made it.
func webTx(change ...func(*transactions.Input)) transactions.Input {
	in := transactions.Input{
		ID:        str.UUID(),
		Arah:      "out",
		Tanggal:   "2026-11-05",
		Amount:    25000,
		Dompet:    ptrTo("Tunai"),
		Source:    "manual",
		Items:     []transactions.Item{},
		UpdatedAt: "2026-11-05T10:00:00.000Z",
	}
	for _, c := range change {
		c(&in)
	}

	return in
}

func ptrTo[T any](v T) *T { return &v }

func upsert(t *testing.T, client *laraveltest.Client, user models.User, in transactions.Input) {
	t.Helper()
	if _, err := transactions.Upsert(client.Context(), user.ID, in); err != nil {
		t.Fatal(err)
	}
}

func categoryID(t *testing.T, client *laraveltest.Client, arah, nama string) string {
	t.Helper()
	cat, err := model.Query[models.Category]().WhereNull("user_id").WhereEq("arah", arah).WhereEq("nama", nama).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}

	return cat.ID
}

func TestHomeSummaryDayGroupsMonthLinksAndTitleFallback(t *testing.T) {
	client, user := webUser(t, "budi")
	client.TravelTo(time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC))
	food := categoryID(t, client, "out", "Food")

	upsert(t, client, user, webTx(func(in *transactions.Input) {
		in.Title, in.Pihak = ptrTo("Makan siang"), ptrTo("Warteg")
	}))
	upsert(t, client, user, webTx(func(in *transactions.Input) {
		in.Tanggal, in.Amount, in.KategoriID, in.UpdatedAt = "2026-11-09", 15000, &food, "2026-11-09T10:00:00.000Z"
	}))
	deleted := webTx(func(in *transactions.Input) {
		in.Tanggal, in.Amount, in.Title, in.UpdatedAt = "2026-11-10", 999000, ptrTo("BIG DELETED"), "2026-11-10T09:00:00.000Z"
	})
	upsert(t, client, user, deleted)
	if _, err := transactions.SoftDelete(client.Context(), user.ID, deleted.ID, "2026-11-10T10:00:00.000Z"); err != nil {
		t.Fatal(err)
	}

	client.Get("/?month=2026-11").AssertOK().
		AssertSee("Rp 40.000").
		AssertDontSee("BIG DELETED").
		AssertDontSee("999.000").
		AssertSee("Thu, 5 Nov 2026").
		AssertSee("Yesterday").
		AssertSee("Makan siang").
		AssertSee("Food").
		AssertSee("?month=2026-10").
		AssertSee("?month=2026-12").
		AssertSee("NOVEMBER 2026").
		AssertSee("/baru").
		AssertSee("Add").
		AssertSee("<title>Home · Wangku</title>")
}

func TestHomeMonthNavigationWrapsTheYear(t *testing.T) {
	client, _ := webUser(t, "budi")
	client.TravelTo(time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC))

	client.Get("/?month=2026-12").AssertOK().
		AssertSee("?month=2026-11").
		AssertSee("?month=2027-01").
		AssertSee("DECEMBER 2026")
}

func TestHomeDefaultsToTheClockMonth(t *testing.T) {
	client, _ := webUser(t, "budi")
	client.TravelTo(time.Date(2026, 7, 4, 0, 0, 0, 0, time.UTC))

	client.Get("/").AssertOK().AssertSee("JULY 2026")
	// Not a month: falls back to the clock's.
	client.Get("/?month=2026-7").AssertOK().AssertSee("JULY 2026")
	client.Get("/?month=2026-13").AssertOK().AssertSee("JULY 2026")
}

func TestHomeTodayLabelEmptyStateAndOtherUsers(t *testing.T) {
	client, user := webUser(t, "budi")
	client.TravelTo(time.Date(2026, 11, 10, 8, 0, 0, 0, time.UTC))

	client.Get("/").AssertOK().AssertSee("No transactions this month yet.")

	upsert(t, client, user, webTx(func(in *transactions.Input) { in.Tanggal, in.Pihak = "2026-11-10", ptrTo("Indomaret") }))
	sari := makeUser(t, client, "sari", "pw123456")
	upsert(t, client, sari, webTx(func(in *transactions.Input) { in.Title = ptrTo("Punya Sari") }))

	client.Get("/").AssertOK().
		AssertSee("Today").
		AssertSee("Indomaret").
		AssertDontSee("Punya Sari").
		AssertDontSee("No transactions this month yet.")
}

func TestHomeRowFallsBackToUntitledAndShowsSubtitle(t *testing.T) {
	client, user := webUser(t, "budi")
	client.TravelTo(time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC))
	upsert(t, client, user, webTx(func(in *transactions.Input) { in.Dompet = nil }))
	upsert(t, client, user, webTx(func(in *transactions.Input) {
		in.Title, in.Pihak, in.Arah, in.Amount = ptrTo("Gaji"), ptrTo("PT Maju"), "in", 7500000
	}))

	res := client.Get("/").AssertOK().AssertSee("Untitled")
	for _, fragment := range []string{
		`<a href="/trx/`,
		`class="block truncate font-medium leading-snug hover:underline">Gaji</a>`,
		`<div class="text-xs text-w-faint truncate">PT Maju</div>`,
		`<span class="shrink-0 font-semibold tabular-nums text-w-income">`,
		`bg-w-income-bg text-w-income`,
		`+ Rp 7.500.000 income`,
		`<span class="text-w-soft">Net</span>`,
	} {
		if !strings.Contains(res.Body, fragment) {
			t.Errorf("home lacks %s", fragment)
		}
	}
}

func TestHomeMatchesBunMarkup(t *testing.T) {
	client, user := webUser(t, "budi")
	client.TravelTo(time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC))
	in := webTx(func(in *transactions.Input) { in.Title = ptrTo("Makan siang") })
	upsert(t, client, user, in)

	res := client.Get("/?month=2026-11").AssertOK()
	for _, fragment := range []string{
		`<a href="/?month=2026-10" class="w-9 h-9 flex items-center justify-center text-w-soft hover:bg-w-halo rounded-full text-lg w-motion-sm" aria-label="Previous month"><i data-lucide="chevron-left" class="w-5 h-5"></i></a>`,
		`<span class="font-bold text-sm tracking-widest">NOVEMBER 2026</span>`,
		`<div class="bg-nebula-950 bg-[radial-gradient(120%_140%_at_20%_0%,#4A2595_0%,#241649_60%)] text-white rounded-2xl p-5 md:p-6 mb-5 shadow-sm w-fade flex flex-wrap items-center gap-x-6 gap-y-3">`,
		`<div class="text-3xl font-bold tabular-nums tracking-tight">Rp 25.000</div>`,
		`<div class="text-sm text-nebula-200">spent in november 2026</div>`,
		`<div class="grid lg:grid-cols-[minmax(0,7fr)_minmax(0,5fr)] gap-8 items-start">`,
		`<h2 class="text-xs font-semibold text-w-faint uppercase tracking-wide mb-1.5 px-1">Thu, 5 Nov 2026</h2>`,
		`<ul class="bg-w-surface rounded-2xl divide-y divide-w-halo shadow-sm">`,
		`<span class="shrink-0 text-[11px] font-semibold px-2 py-1 rounded-lg w-motion-sm bg-w-expense-bg text-w-expense">`,
		`<a href="/trx/` + in.ID + `/edit" class="block truncate font-medium leading-snug hover:underline">Makan siang</a>`,
		`<span class="shrink-0 font-semibold tabular-nums text-w-ink">`,
		`<form method="post" action="/trx/` + in.ID + `/delete"`,
		`hx-post="/trx/` + in.ID + `/delete"`,
		`hx-confirm="Delete this transaction?"`,
		`hx-target="closest li" hx-swap="outerHTML"`,
		`<button type="submit" class="text-w-faint hover:text-w-expense hover:bg-w-expense-bg w-motion-sm p-1.5 rounded-full" aria-label="Delete">`,
		`<aside class="hidden lg:block lg:sticky lg:top-6 space-y-4">`,
		`<h2 class="text-title-sm font-bold mb-3">At a glance</h2>`,
		`<span class="font-bold tabular-nums text-w-expense">`,
		`-Rp 25.000`,
		`<a href="/baru" class="w-motion-sm inline-flex items-center gap-2 bg-w-brand text-white rounded-xl px-4 py-2.5 text-sm font-semibold hover:bg-w-brand-strong">`,
		`<i data-lucide="scan-line" class="w-4 h-4"></i>Scan receipt`,
		`<a href="/baru" class="lg:hidden fixed bottom-24 right-5 bg-w-brand text-white w-14 h-14 rounded-2xl shadow-lg shadow-nebula-600/30 flex items-center justify-center hover:bg-w-brand-strong hover:shadow-xl active:scale-95 transition-all duration-200" aria-label="Add transaction">`,
	} {
		if !strings.Contains(res.Body, fragment) {
			t.Errorf("home lacks %s", fragment)
		}
	}
	assertCSRFWired(t, res.Body)
}

func TestDeleteSoftDeletesOwnTransaction(t *testing.T) {
	client, user := webUser(t, "budi")
	client.TravelTo(time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC))
	in := webTx()
	upsert(t, client, user, in)

	client.WithoutRedirects().Post("/trx/"+in.ID+"/delete", nil).AssertFound().AssertHeader("Location", "/")

	tx, err := transactions.Get(client.Context(), user.ID, in.ID)
	if err != nil || tx == nil || !tx.Deleted || tx.UpdatedAt != "2026-11-10T00:00:00.000Z" {
		t.Fatalf("tx = %+v, %v; want a tombstone stamped with the clock", tx, err)
	}
}

func TestDeleteViaHtmxAnswersAnEmptyBody(t *testing.T) {
	client, user := webUser(t, "budi")
	client.TravelTo(time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC))
	in := webTx()
	upsert(t, client, user, in)

	res := client.WithHeader("HX-Request", "true").Post("/trx/"+in.ID+"/delete", nil).AssertOK()
	if res.Body != "" {
		t.Errorf("body = %q, want empty (htmx removes the row)", res.Body)
	}
	if tx, _ := transactions.Get(client.Context(), user.ID, in.ID); tx == nil || !tx.Deleted {
		t.Errorf("tx = %+v, want deleted", tx)
	}
}

func TestDeleteLeavesOtherUsersTransactionAlone(t *testing.T) {
	client, _ := webUser(t, "budi")
	client.TravelTo(time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC))
	sari := makeUser(t, client, "sari", "pw123456")
	in := webTx()
	upsert(t, client, sari, in)

	client.WithoutRedirects().Post("/trx/"+in.ID+"/delete", nil).AssertFound().AssertHeader("Location", "/")
	client.WithoutRedirects().Post("/trx/no-such-id/delete", nil).AssertFound()

	if tx, _ := transactions.Get(client.Context(), sari.ID, in.ID); tx == nil || tx.Deleted {
		t.Errorf("sari's tx = %+v, want untouched", tx)
	}
}

func TestSignedInPagesSendGuestsToLogin(t *testing.T) {
	client := tests.New(t).WithoutRedirects()

	for _, path := range []string{"/baru", "/trx/x/edit"} {
		res := client.Get(path).AssertFound()
		if loc := res.Header.Get("Location"); !strings.HasSuffix(loc, "/login") {
			t.Errorf("GET %s → Location %q, want /login", path, loc)
		}
	}
	for _, path := range []string{"/trx", "/trx/x", "/trx/x/delete"} {
		res := client.Post(path, nil)
		if res.Status != http.StatusFound || !strings.HasSuffix(res.Header.Get("Location"), "/login") {
			t.Errorf("POST %s → %d %q, want a redirect to /login", path, res.Status, res.Header.Get("Location"))
		}
	}
}
