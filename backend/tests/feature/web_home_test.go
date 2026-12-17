package feature_test

// Ported from backend/tests/web.home.test.ts: the Home and Landing Inertia
// pages' props, and the delete action the home list posts.

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/str"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
	"app/transactions"
)

// webUser seeds the default categories (and the bootstrap admin), makes a user and signs them in
// through the real login form; the client then carries their session.
func webUser(t *testing.T, username string) (*laraveltest.Client, models.User) {
	t.Helper()
	tests.QuietSeeders(t)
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
		AssertInertia("Home").
		AssertTitle("Home · Wangku").
		AssertProp("month", "2026-11").
		AssertProp("monthLabel", "November 2026").
		AssertProp("prev", "2026-10").
		AssertProp("next", "2026-12").
		AssertProp("summary.out", 40000).
		AssertProp("summary.outLabel", "Rp 40.000").
		// Newest first; the deleted 999000 is in no row and no total.
		AssertInertiaMatches(func(props *webtest.JSON) {
			props.Count("entries", 2).
				Each("entries", func(e *webtest.JSON) { e.Where("amount", func(a int) bool { return a != 999000 }).Etc() })
		}).
		AssertProp("entries.0.date", "2026-11-09").
		AssertProp("entries.0.dayLabel", "Yesterday").
		// No title and no party: the category names the row.
		AssertProp("entries.0.title", "Food").
		AssertProp("entries.0.category", "Food").
		AssertProp("entries.1.dayLabel", "Thu, 5 Nov 2026").
		AssertProp("entries.1.title", "Makan siang").
		AssertProp("entries.1.party", "Warteg")
}

func TestHomeMonthNavigationWrapsTheYear(t *testing.T) {
	client, _ := webUser(t, "budi")
	client.TravelTo(time.Date(2026, 12, 15, 0, 0, 0, 0, time.UTC))

	client.Get("/?month=2026-12").AssertOK().
		AssertInertia("Home").
		AssertProp("prev", "2026-11").
		AssertProp("next", "2027-01").
		AssertProp("monthLabel", "December 2026")
}

func TestHomeDefaultsToTheClockMonth(t *testing.T) {
	client, _ := webUser(t, "budi")
	client.TravelTo(time.Date(2026, 7, 4, 0, 0, 0, 0, time.UTC))

	client.Get("/").AssertOK().AssertProp("month", "2026-07").AssertProp("monthLabel", "July 2026")
	// Not a month: falls back to the clock's.
	client.Get("/?month=2026-7").AssertOK().AssertProp("month", "2026-07")
	client.Get("/?month=2026-13").AssertOK().AssertProp("month", "2026-07")
}

func TestHomeTodayLabelEmptyStateAndOtherUsers(t *testing.T) {
	client, user := webUser(t, "budi")
	client.TravelTo(time.Date(2026, 11, 10, 8, 0, 0, 0, time.UTC))

	client.Get("/").AssertOK().AssertProp("entries", []any{})

	upsert(t, client, user, webTx(func(in *transactions.Input) { in.Tanggal, in.Pihak = "2026-11-10", ptrTo("Indomaret") }))
	sari := makeUser(t, client, "sari", "pw123456")
	upsert(t, client, sari, webTx(func(in *transactions.Input) { in.Title = ptrTo("Punya Sari") }))

	client.Get("/").AssertOK().
		AssertInertiaMatches(func(props *webtest.JSON) { props.Count("entries", 1) }).
		AssertProp("entries.0.dayLabel", "Today").
		// No title: the party names the row.
		AssertProp("entries.0.title", "Indomaret").
		AssertProp("entries.0.party", "Indomaret")
}

func TestHomeRowFallsBackToUntitledAndShowsSubtitle(t *testing.T) {
	client, user := webUser(t, "budi")
	client.TravelTo(time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC))
	upsert(t, client, user, webTx(func(in *transactions.Input) { in.Dompet = nil }))
	upsert(t, client, user, webTx(func(in *transactions.Input) {
		in.Title, in.Pihak, in.Arah, in.Amount = ptrTo("Gaji"), ptrTo("PT Maju"), "in", 7500000
	}))

	res := client.Get("/").AssertOK().
		AssertInertia("Home").
		AssertProp("summary", map[string]any{
			"out": 25000, "in": 7500000, "net": 7475000,
			"outLabel": "Rp 25.000", "inLabel": "Rp 7.500.000", "netLabel": "+Rp 7.475.000",
		}).
		// Same day: the later one first.
		AssertProp("entries.1.title", "Untitled").
		AssertProp("entries.1.wallet", "").
		AssertProp("entries.1.direction", "out")
	res.AssertProp("entries.0", map[string]any{
		"id": res.Prop[string]("entries.0.id"), "date": "2026-11-05", "dateLabel": "05.11", "dayLabel": "Thu, 5 Nov 2026",
		"title": "Gaji", "party": "PT Maju", "wallet": "Tunai", "category": "", "direction": "in",
		"amount": 7500000, "amountLabel": "Rp 7.500.000",
	})
}

// An overspent month carries a signed net; no balance is sent per row.
func TestHomeProps(t *testing.T) {
	client, user := webUser(t, "budi")
	client.TravelTo(time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC))
	in := webTx(func(in *transactions.Input) { in.Title = ptrTo("Makan siang") })
	upsert(t, client, user, in)

	client.Get("/?month=2026-11").AssertOK().
		AssertInertia("Home").
		AssertProp("summary.net", -25000).
		AssertProp("summary.netLabel", "-Rp 25.000").
		AssertProp("entries.0.id", in.ID).
		AssertProp("entries.0.amountLabel", "Rp 25.000").
		AssertPropMissing("entries.0.balance").
		AssertPropMissing("entries.0.balanceLabel")
}

// A new user or a future month: zeros and no entries.
func TestHomeOfAnEmptyMonth(t *testing.T) {
	client, user := webUser(t, "budi")
	client.TravelTo(time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC))
	upsert(t, client, user, webTx())

	client.Get("/?month=2030-01").AssertOK().
		AssertInertia("Home").
		AssertProp("entries", []any{}).
		AssertProp("summary", map[string]any{
			"out": 0, "in": 0, "net": 0,
			"outLabel": "Rp 0", "inLabel": "Rp 0", "netLabel": "Rp 0",
		})
}

func TestGuestHomeIsTheLanding(t *testing.T) {
	tests.New(t).Get("/").AssertOK().
		AssertInertia("Landing").
		AssertProp("auth.user", nil).
		AssertProp("appName", "Wangku").
		// No APK uploaded yet: the download shows as coming soon.
		AssertProp("apkAvailable", false)
}

func TestLandingLinksTheAPKOnceUploaded(t *testing.T) {
	client := tests.New(t)
	if err := model.Create(client.Context(), &models.Setting{ID: "apk_filename", Value: "wangku.apk"}); err != nil {
		t.Fatal(err)
	}

	client.Get("/").AssertOK().AssertInertia("Landing").AssertProp("apkAvailable", true)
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

// An Inertia visit returns to the page it came from (the month the user
// was on) with a toast, instead of jumping to the current month.
func TestDeleteFromAnInertiaVisitGoesBack(t *testing.T) {
	client, user := webUser(t, "budi")
	client.TravelTo(time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC))
	in := webTx(func(in *transactions.Input) { in.Tanggal = "2026-10-05" })
	upsert(t, client, user, in)

	res := client.WithoutRedirects().
		WithHeader("X-Inertia", "true").
		WithHeader("Referer", "http://localhost/?month=2026-10").
		Post("/trx/"+in.ID+"/delete", nil)
	if res.Status != http.StatusFound && res.Status != http.StatusSeeOther {
		t.Fatalf("status = %d, want a redirect", res.Status)
	}
	res.AssertRedirect("/?month=2026-10")
	if tx, _ := transactions.Get(client.Context(), user.ID, in.ID); tx == nil || !tx.Deleted {
		t.Errorf("tx = %+v, want deleted", tx)
	}
}

// Home deletes with Inertia's router.post, which sends the XSRF-TOKEN
// cookie back as X-XSRF-TOKEN. Without Sec-Fetch-Site (plain HTTP, older
// browsers) that header is what passes CSRF; without it nothing is deleted.
func TestHomeDeleteNeedsTheXSRFHeader(t *testing.T) {
	client, user := webUser(t, "budi")
	client.TravelTo(time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC))
	in := webTx()
	upsert(t, client, user, in)

	page := client.Get("/").AssertOK().AssertInertia("Home")
	var xsrf string
	for _, c := range (&http.Response{Header: page.Header}).Cookies() {
		if c.Name == "XSRF-TOKEN" {
			xsrf, _ = url.QueryUnescape(c.Value)
		}
	}
	if xsrf == "" {
		t.Fatal("Home sets no XSRF-TOKEN cookie")
	}
	visit := client.WithoutRedirects().WithHeader("Sec-Fetch-Site", "cross-site").WithHeader("X-Inertia", "true")

	visit.Post("/trx/"+in.ID+"/delete", nil).AssertStatus(http.StatusForbidden)
	if tx, _ := transactions.Get(client.Context(), user.ID, in.ID); tx == nil || tx.Deleted {
		t.Fatalf("tx = %+v, want it kept without a token", tx)
	}

	res := visit.WithHeader("X-XSRF-TOKEN", xsrf).Post("/trx/"+in.ID+"/delete", nil)
	if res.Status != http.StatusFound && res.Status != http.StatusSeeOther {
		t.Fatalf("status = %d, want a redirect", res.Status)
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
