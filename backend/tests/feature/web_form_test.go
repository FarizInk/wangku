package feature_test

// The record / edit slip (Trx/Create, Trx/Edit). Ported from
// backend/tests/web.form.test.ts and the web-form case of fixes.test.ts (F8:
// item rows with gaps), plus the parsing rules of parseTxForm in
// backend/src/routes/web.tsx. The slip is an Inertia page: a rejected save
// goes back with errors under the fields, a good one redirects with a toast.

import (
	"net/http"
	"net/url"
	"testing"
	"time"

	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/categories"
	"app/models"
	"app/transactions"
)

func TestRecordSlipProps(t *testing.T) {
	client, user := webUser(t, "budi")
	client.TravelTo(time.Date(2026, 11, 10, 22, 0, 0, 0, time.UTC))
	food := categoryID(t, client, "out", "Food")
	salary := categoryID(t, client, "in", "Salary")
	upsert(t, client, user, webTx(func(in *transactions.Input) { in.Dompet = ptrTo("GoPay") }))

	client.Get("/baru").AssertOK().
		AssertInertia("Trx/Create").
		AssertProp("action", "/trx").
		AssertProp("submitLabel", "Save").
		AssertProp("values.arah", "out").
		AssertProp("values.tanggal", "2026-11-10").
		AssertProp("values.amount", "").
		AssertProp("values.source", "manual").
		AssertProp("values.photo", "").
		AssertProp("values.items", []any{}).
		AssertPropMissing("photoId").
		AssertInertiaMatches(func(props *webtest.JSON) {
			// Both directions are offered: the slip swaps them client-side.
			props.Contains("categories", map[string]any{"id": food, "name": "Food", "arah": "out"}).
				Contains("categories", map[string]any{"id": salary, "name": "Salary", "arah": "in"}).
				Contains("wallets", "GoPay").
				Etc()
		})
}

func TestStoreSavesItemsAndRedirectsHome(t *testing.T) {
	client, user := webUser(t, "budi")
	client.TravelTo(time.Date(2026, 11, 10, 8, 30, 0, 0, time.UTC))
	food := categoryID(t, client, "out", "Food")

	client.WithoutRedirects().Post("/trx", url.Values{
		"arah":                 {"out"},
		"tanggal":              {"2026-11-06"},
		"amount":               {"35000"},
		"kategori":             {food},
		"pihak":                {"Indomaret"},
		"dompet":               {"Tunai"},
		"title":                {"Belanja malam"},
		"catatan":              {""},
		"items[0][nama]":       {"Aqua 600ml"},
		"items[0][qty]":        {"2"},
		"items[0][unit_price]": {"3500"},
		"items[0][line_total]": {"7000"},
		"items[1][nama]":       {"Roti"},
		"items[1][qty]":        {"1"},
		"items[1][unit_price]": {"28000"},
		"items[1][line_total]": {"28000"},
		"source":               {"manual"},
	}).AssertFound().AssertHeader("Location", "/")

	row, err := model.Query[models.Transaction]().WhereEq("user_id", user.ID).WhereEq("title", "Belanja malam").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if row.Amount != 35000 || row.Source != "manual" || row.Catatan != nil || *row.KategoriID != food {
		t.Errorf("row = %+v", row)
	}
	if row.CreatedAt != "2026-11-10T08:30:00.000Z" || row.UpdatedAt != row.CreatedAt {
		t.Errorf("timestamps = %q / %q, want the clock's", row.CreatedAt, row.UpdatedAt)
	}
	if len(row.ID) != 36 {
		t.Errorf("id = %q, want a UUID", row.ID)
	}
	tx, _ := transactions.Get(client.Context(), user.ID, row.ID)
	if len(tx.Items) != 2 || tx.Items[0].Nama != "Aqua 600ml" || tx.Items[1].Qty != 1 || *tx.Items[0].LineTotal != 7000 {
		t.Errorf("items = %+v", tx.Items)
	}
}

// F8: a row deleted in the browser leaves a gap in the indexes; empty rows
// are dropped, and blank qty, price and subtotal read as 1, 0 and null.
func TestStoreItemsSurviveRowGaps(t *testing.T) {
	client, user := webUser(t, "budi")

	client.WithoutRedirects().Post("/trx", url.Values{
		"arah": {"out"}, "tanggal": {"2026-11-06"}, "amount": {"9000"}, "title": {"Gap"},
		"items[1][nama]": {"Teh"}, "items[1][qty]": {"3"}, "items[1][unit_price]": {"3000"}, "items[1][line_total]": {""},
		"items[4][nama]": {"Es"}, "items[4][qty]": {""}, "items[4][unit_price]": {""},
		"items[2][nama]": {"   "}, "items[2][qty]": {"1"},
	}).AssertFound()

	row, err := model.Query[models.Transaction]().WhereEq("user_id", user.ID).WhereEq("title", "Gap").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	tx, _ := transactions.Get(client.Context(), user.ID, row.ID)
	want := []transactions.Item{{Nama: "Teh", Qty: 3, UnitPrice: 3000}, {Nama: "Es", Qty: 1, UnitPrice: 0}}
	if len(tx.Items) != 2 {
		t.Fatalf("items = %+v, want %+v", tx.Items, want)
	}
	for i, it := range tx.Items {
		if it.Nama != want[i].Nama || it.Qty != want[i].Qty || it.UnitPrice != want[i].UnitPrice || it.LineTotal != nil {
			t.Errorf("item %d = %+v, want %+v", i, it, want[i])
		}
	}
	if row.Source != "manual" || row.Arah != "out" || row.Dompet != nil {
		t.Errorf("row = %+v", row)
	}
}

func TestStoreTrimsAndNullsTextFields(t *testing.T) {
	client, user := webUser(t, "budi")

	client.WithoutRedirects().Post("/trx", url.Values{
		"arah": {"in"}, "tanggal": {"2026-11-06"}, "amount": {" 500 "}, "source": {"scan"},
		"title": {"  Gaji  "}, "pihak": {"   "}, "dompet": {" BCA "}, "catatan": {" "}, "kategori": {"  "},
	}).AssertFound()

	row, err := model.Query[models.Transaction]().WhereEq("user_id", user.ID).First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if *row.Title != "Gaji" || row.Pihak != nil || *row.Dompet != "BCA" || row.Catatan != nil || row.KategoriID != nil ||
		row.Arah != "in" || row.Amount != 500 || row.Source != "scan" {
		t.Errorf("row = %+v", row)
	}
}

func TestStoreCreatesOrReusesANewCategory(t *testing.T) {
	client, user := webUser(t, "budi")

	post := func(title, baru, arah string) models.Transaction {
		t.Helper()
		client.WithoutRedirects().Post("/trx", url.Values{
			"arah": {arah}, "tanggal": {"2026-11-06"}, "amount": {"1000"}, "title": {title},
			"kategori": {categoryID(t, client, "out", "Food")}, "kategori_baru": {baru},
		}).AssertFound()
		row, err := model.Query[models.Transaction]().WhereEq("user_id", user.ID).WhereEq("title", title).First(client.Context())
		if err != nil {
			t.Fatal(err)
		}

		return row
	}

	first := post("one", " Kopi ", "out")
	cats, _ := categories.List(client.Context(), user.ID, ptrTo("out"))
	var kopi *categories.Category
	for _, c := range cats {
		if c.Nama == "Kopi" {
			kopi = &c
		}
	}
	if kopi == nil || !kopi.Mine || *first.KategoriID != kopi.ID {
		t.Fatalf("kopi = %+v, tx kategori = %v", kopi, first.KategoriID)
	}
	// The same name again, and a global one, are reused rather than refused.
	if second := post("two", "Kopi", "out"); *second.KategoriID != kopi.ID {
		t.Errorf("second kategori = %v, want %s", *second.KategoriID, kopi.ID)
	}
	if third := post("three", "Salary", "in"); *third.KategoriID != categoryID(t, client, "in", "Salary") {
		t.Errorf("third kategori = %v, want Salary", *third.KategoriID)
	}
}

func TestUpdateChangesTheTransaction(t *testing.T) {
	client, user := webUser(t, "budi")
	client.TravelTo(time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC))
	food := categoryID(t, client, "out", "Food")
	in := webTx(func(in *transactions.Input) {
		in.Tanggal, in.Amount, in.Title, in.Dompet, in.UpdatedAt = "2026-11-06", 10000, ptrTo("Awal"), nil, "2026-11-09T23:59:55.000Z"
	})
	upsert(t, client, user, in)

	client.WithoutRedirects().Post("/trx/"+in.ID, url.Values{
		"arah": {"out"}, "tanggal": {"2026-11-06"}, "amount": {"55000"}, "kategori": {food},
		"pihak": {""}, "dompet": {""}, "title": {"Awal (edit)"}, "catatan": {"catatan baru"}, "source": {"manual"},
	}).AssertFound().AssertHeader("Location", "/")

	after, _ := transactions.Get(client.Context(), user.ID, in.ID)
	if after.Amount != 55000 || *after.Title != "Awal (edit)" || *after.Catatan != "catatan baru" ||
		after.UpdatedAt != "2026-11-10T00:00:00.000Z" || after.CreatedAt != "2026-11-09T23:59:55.000Z" {
		t.Errorf("after = %+v", after)
	}
}

func TestEditSlipIsFilledAndOwnerOnly(t *testing.T) {
	client, user := webUser(t, "budi")
	in := webTx(func(in *transactions.Input) {
		in.Tanggal, in.Amount, in.Title, in.Pihak, in.Dompet = "2026-11-07", 123000, ptrTo("Milik admin"), ptrTo("Alfamart"), ptrTo("GoPay")
		in.Arah, in.Catatan = "in", ptrTo("note <b>")
		in.Items = []transactions.Item{{Nama: "Kopi", Qty: 0.5, UnitPrice: 2000, LineTotal: ptrTo(int64(1000))}}
	})
	upsert(t, client, user, in)

	client.Get("/trx/"+in.ID+"/edit").AssertOK().
		AssertInertia("Trx/Edit").
		AssertProp("id", in.ID).
		AssertProp("action", "/trx/"+in.ID).
		AssertProp("submitLabel", "Save changes").
		AssertProp("values.arah", "in").
		AssertProp("values.tanggal", "2026-11-07").
		AssertProp("values.amount", "123000").
		AssertProp("values.title", "Milik admin").
		AssertProp("values.pihak", "Alfamart").
		AssertProp("values.dompet", "GoPay").
		AssertProp("values.catatan", "note <b>").
		AssertProp("values.items.0.nama", "Kopi").
		AssertProp("values.items.0.qty", "0.5").
		AssertProp("values.items.0.unit_price", "2000").
		AssertProp("values.items.0.line_total", "1000").
		AssertInertiaMatches(func(props *webtest.JSON) { props.Contains("wallets", "GoPay").Etc() })

	sari := client.NewBrowser()
	makeUser(t, client, "sari", "pw123456")
	signIn(sari, "sari", "pw123456").AssertAuthenticated()
	assertError(t, sari.Get("/trx/"+in.ID+"/edit"), 404, "not found")
	assertError(t, sari.Post("/trx/"+in.ID, url.Values{"arah": {"out"}, "tanggal": {"2026-11-07"}, "amount": {"1"}}), 404, "not found")
	if after, _ := transactions.Get(client.Context(), user.ID, in.ID); after.Amount != 123000 {
		t.Errorf("sari changed admin's transaction: %+v", after)
	}
}

// The slip posts the photo back, so saving keeps the receipt.
func TestEditKeepsTheReceiptPhoto(t *testing.T) {
	client, user := webUser(t, "budi")
	photo := models.Photo{UserID: user.ID, Filename: "r.jpg", Temp: true}
	if err := model.Create(client.Context(), &photo); err != nil {
		t.Fatal(err)
	}
	in := webTx(func(in *transactions.Input) {
		in.Photo, in.Source, in.UpdatedAt = &photo.ID, "scan", "2020-01-01T00:00:00.000Z"
	})
	upsert(t, client, user, in)

	client.Get("/trx/"+in.ID+"/edit").AssertOK().
		AssertProp("photoId", photo.ID).
		AssertProp("values.photo", photo.ID).
		AssertProp("values.source", "scan")

	client.WithoutRedirects().Post("/trx/"+in.ID, url.Values{
		"arah": {"out"}, "tanggal": {"2026-11-05"}, "amount": {"30000"}, "photo": {photo.ID}, "source": {"scan"},
	}).AssertFound()

	after, _ := transactions.Get(client.Context(), user.ID, in.ID)
	if after.Photo == nil || *after.Photo != photo.ID || after.Source != "scan" || after.Amount != 30000 {
		t.Errorf("after = %+v, want the photo kept", after)
	}
}

// Inertia's form helper posts JSON, with the items as a list.
func TestStoreTakesAnInertiaJSONVisit(t *testing.T) {
	client, user := webUser(t, "budi")

	client.WithoutRedirects().WithHeader("X-Inertia", "true").PostJSON("/trx", map[string]any{
		"arah": "in", "tanggal": "2026-11-06", "amount": "9000", "title": "Json", "source": "manual",
		"items": []map[string]any{{"nama": "Teh", "qty": "3", "unit_price": "3000", "line_total": ""}},
	}).AssertFound().AssertHeader("Location", "/")

	row, err := model.Query[models.Transaction]().WhereEq("user_id", user.ID).WhereEq("title", "Json").First(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	tx, _ := transactions.Get(client.Context(), user.ID, row.ID)
	if row.Arah != "in" || row.Amount != 9000 || len(tx.Items) != 1 || tx.Items[0].Qty != 3 || tx.Items[0].LineTotal != nil {
		t.Errorf("row = %+v, items = %+v", row, tx.Items)
	}
}

func TestSavingToastsOnTheNextPage(t *testing.T) {
	client, user := webUser(t, "budi")
	client.TravelTo(time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC))

	client.Post("/trx", url.Values{"arah": {"out"}, "tanggal": {"2026-11-06"}, "amount": {"1000"}}).
		AssertOK().AssertInertia("Home").AssertFlash("toast", "Entry saved.")

	in := webTx()
	upsert(t, client, user, in)
	client.Post("/trx/"+in.ID, url.Values{"arah": {"out"}, "tanggal": {"2026-11-05"}, "amount": {"2000"}}).
		AssertOK().AssertInertia("Home").AssertFlash("toast", "Entry saved.")
}

// A rejected save goes back to the slip with its message under the field.
func TestStoreInvalidInputGoesBackWithFieldErrors(t *testing.T) {
	client, user := webUser(t, "budi")
	back := client.WithoutRedirects().WithHeader("X-Inertia", "true").WithHeader("Referer", "http://localhost/baru")

	for _, c := range []struct {
		form  url.Values
		field string
		msg   string
	}{
		{url.Values{"arah": {"out"}, "tanggal": {"bukan-tanggal"}, "amount": {"-5"}, "source": {"manual"}}, "tanggal", "Enter a valid date."},
		{url.Values{"tanggal": {"2026-11-06"}, "amount": {"-5"}}, "amount", "Amount must be a whole number, 0 or more."},
		{url.Values{"tanggal": {"2026-11-06"}, "amount": {"1.5"}}, "amount", "Amount must be a whole number, 0 or more."},
		{url.Values{"tanggal": {"2026-11-06"}, "amount": {"abc"}}, "amount", "Amount must be a whole number, 0 or more."},
		{url.Values{"tanggal": {"2026-11-06"}, "amount": {"1"}, "items[0][nama]": {"x"}, "items[0][qty]": {"0"}}, "items", "Item quantity must be more than 0."},
		{url.Values{"tanggal": {"2026-11-06"}, "amount": {"1"}, "items[0][nama]": {"x"}, "items[0][unit_price]": {"-1"}}, "items", "Item price must be a whole number, 0 or more."},
		{url.Values{"tanggal": {"2026-11-06"}, "amount": {"1"}, "items[0][nama]": {"x"}, "items[0][line_total]": {"1.5"}}, "items", "Item subtotal must be a whole number, 0 or more."},
		{url.Values{"tanggal": {"2026-11-06"}, "amount": {"1"}, "photo": {"someone-elses"}}, "photo", "The attached receipt photo is not available."},
		{url.Values{"tanggal": {"2026-11-06"}, "amount": {"1"}, "kategori": {"no-such-category"}}, "kategori", "Pick a category from the list."},
	} {
		back.Post("/trx", c.form).AssertRedirect("/baru").AssertInvalid(c.field).AssertInvalidMessage(c.field, c.msg)
	}
	if n, _ := model.Query[models.Transaction]().WhereEq("user_id", user.ID).Count(client.Context()); n != 0 {
		t.Errorf("%d transactions saved, want none", n)
	}
}

func TestUpdateInvalidInputGoesBackToTheEditSlip(t *testing.T) {
	client, user := webUser(t, "budi")
	in := webTx()
	upsert(t, client, user, in)

	client.WithoutRedirects().WithHeader("X-Inertia", "true").WithHeader("Referer", "http://localhost/trx/"+in.ID+"/edit").
		Post("/trx/"+in.ID, url.Values{"tanggal": {"x"}, "amount": {"1"}}).
		AssertRedirect("/trx/"+in.ID+"/edit").
		AssertInvalidMessage("tanggal", "Enter a valid date.")
	if after, _ := transactions.Get(client.Context(), user.ID, in.ID); after.Amount != in.Amount {
		t.Errorf("after = %+v, want it unchanged", after)
	}
}

// Without the XSRF header (and Sec-Fetch-Site saying the request is not
// same-origin) the save is refused and nothing is written.
func TestStoreNeedsTheXSRFToken(t *testing.T) {
	client, user := webUser(t, "budi")
	page := client.Get("/baru").AssertOK().AssertInertia("Trx/Create")
	var xsrf string
	for _, c := range (&http.Response{Header: page.Header}).Cookies() {
		if c.Name == "XSRF-TOKEN" {
			xsrf, _ = url.QueryUnescape(c.Value)
		}
	}
	if xsrf == "" {
		t.Fatal("the slip sets no XSRF-TOKEN cookie")
	}
	visit := client.WithoutRedirects().WithHeader("Sec-Fetch-Site", "cross-site").WithHeader("X-Inertia", "true")
	form := url.Values{"arah": {"out"}, "tanggal": {"2026-11-06"}, "amount": {"1000"}, "title": {"Csrf"}}

	visit.Post("/trx", form).AssertStatus(http.StatusForbidden)
	if n, _ := model.Query[models.Transaction]().WhereEq("user_id", user.ID).Count(client.Context()); n != 0 {
		t.Fatalf("%d transactions saved without a token", n)
	}
	visit.WithHeader("X-XSRF-TOKEN", xsrf).Post("/trx", form).AssertFound().AssertHeader("Location", "/")
	if n, _ := model.Query[models.Transaction]().WhereEq("user_id", user.ID).Count(client.Context()); n != 1 {
		t.Errorf("%d transactions saved with the token, want 1", n)
	}
}

// Deleting from the edit slip can't go "back" to a page that no longer
// exists: it lands on Home with the toast.
func TestDeleteFromTheEditSlipGoesHome(t *testing.T) {
	client, user := webUser(t, "budi")
	client.TravelTo(time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC))
	in := webTx()
	upsert(t, client, user, in)

	client.WithHeader("X-Inertia", "true").WithHeader("Referer", "http://localhost/trx/"+in.ID+"/edit").
		WithoutRedirects().Post("/trx/"+in.ID+"/delete", nil).AssertRedirect("/")
	if tx, _ := transactions.Get(client.Context(), user.ID, in.ID); tx == nil || !tx.Deleted {
		t.Errorf("tx = %+v, want deleted", tx)
	}
	client.Get("/").AssertInertia("Home").AssertFlash("toast", "Entry deleted.")
}

// The scan page is still a plain html/template form: without X-Inertia a
// rejected save keeps the 400 "Failed to save" page and its message.
func TestPlainFormRejectionKeepsTheFailedPage(t *testing.T) {
	client, user := webUser(t, "budi")

	client.Post("/trx", url.Values{"tanggal": {"bukan-tanggal"}, "amount": {"1"}}).
		AssertStatus(http.StatusBadRequest).
		AssertSee("Failed to save").
		AssertSee("Enter a valid date.").
		AssertSee(`<a href="/baru" class="text-w-brand underline">try again</a>`)
	client.Post("/trx", url.Values{"tanggal": {"2026-11-06"}, "amount": {"1"}, "photo": {"someone-elses"}}).
		AssertStatus(http.StatusBadRequest).
		AssertSee("The attached receipt photo is not available.").
		AssertSee(`<a href="/" class="text-w-brand underline">back</a>`)

	in := webTx()
	upsert(t, client, user, in)
	client.Post("/trx/"+in.ID, url.Values{"tanggal": {"x"}, "amount": {"1"}}).
		AssertStatus(http.StatusBadRequest).
		AssertSee("Enter a valid date.").
		AssertDontSee("try again")
}
