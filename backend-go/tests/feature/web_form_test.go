package feature_test

// Ported from backend/tests/web.form.test.ts and the web-form case of
// fixes.test.ts (F8: item rows with gaps), plus the parsing rules of
// parseTxForm in backend/src/routes/web.tsx.

import (
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"go.laravel.com/model"

	"app/categories"
	"app/models"
	"app/transactions"
)

func TestAddFormHasTheFields(t *testing.T) {
	client, _ := webUser(t, "budi")

	res := client.Get("/baru").AssertOK().
		AssertSee("Store").
		AssertSee("From whom").
		AssertSee("Save").
		AssertSee(`name="amount"`).
		AssertSee(`name="tanggal"`).
		AssertSee("Add item").
		AssertSee("Add transaction").
		AssertSee("<title>Add · Wangku</title>")
	assertCSRFWired(t, res.Body)
}

func TestAddFormMatchesBunMarkup(t *testing.T) {
	client, _ := webUser(t, "budi")
	client.TravelTo(time.Date(2026, 11, 10, 22, 0, 0, 0, time.UTC))
	food := categoryID(t, client, "out", "Food")

	res := client.Get("/baru").AssertOK()
	for _, fragment := range []string{
		`<h1 class="text-xl font-bold mb-4">Add transaction</h1>`,
		`<form method="post" action="/trx" class="space-y-4" id="tx-form">`,
		`<input type="hidden" name="source" value="manual">`,
		`<input type="radio" name="arah" value="out" checked class="peer sr-only" data-toggles="pihak-label">`,
		`<input type="radio" name="arah" value="in" class="peer sr-only" data-toggles="pihak-label">`,
		`<input type="date" name="tanggal" value="2026-11-10" required class="w-full bg-w-sunken border border-w-halo rounded-xl px-4 py-3 mt-1.5 text-body text-w-ink placeholder:text-w-faint focus:border-w-brand focus:ring-2 focus:ring-w-brand/20 outline-none">`,
		`<input type="number" name="amount" min="0" step="1" value="" required data-manual="" placeholder="0"`,
		`data-arah-in="[[`,
		`<option value="` + food + `">Food</option>`,
		`<input type="text" name="kategori_baru" placeholder="+ new category (optional)" autocomplete="off"`,
		`<span class="text-xs font-medium text-w-soft hidden" data-pihak-label="in">From whom</span>`,
		`<datalist id="dompet-list">`,
		`<textarea name="catatan" rows="2" class="w-full bg-w-sunken`,
		`<details class="bg-w-sunken border border-w-halo rounded-2xl p-4">`,
		`<button type="button" id="tambah-item" class="mt-2 text-sm text-w-brand hover:underline">+ Add item</button>`,
		`<button type="submit" class="w-full md:w-auto bg-w-brand text-white rounded-xl px-8 py-3 font-bold hover:bg-w-brand-strong active:scale-[.99] transition shadow-sm flex items-center justify-center gap-2">`,
		`var idx = form.querySelectorAll('.item-row').length;`,
		`onclick="this.closest(\'.item-row\').remove()"`,
	} {
		if !strings.Contains(res.Body, fragment) {
			t.Errorf("form lacks %s", fragment)
		}
	}
	// Income categories are not options while Expense is selected.
	if strings.Contains(res.Body, `">Salary</option>`) {
		t.Errorf("form lists income categories as options")
	}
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

func TestEditFormIsFilledAndOwnerOnly(t *testing.T) {
	client, user := webUser(t, "budi")
	in := webTx(func(in *transactions.Input) {
		in.Tanggal, in.Amount, in.Title, in.Pihak, in.Dompet = "2026-11-07", 123000, ptrTo("Milik admin"), ptrTo("Alfamart"), ptrTo("GoPay")
		in.Arah, in.Catatan = "in", ptrTo("note <b>")
		in.Items = []transactions.Item{{Nama: "Kopi", Qty: 0.5, UnitPrice: 2000, LineTotal: ptrTo(int64(1000))}}
	})
	upsert(t, client, user, in)

	res := client.Get("/trx/" + in.ID + "/edit").AssertOK().
		AssertSee("Milik admin").
		AssertSee("Alfamart").
		AssertSee("Edit transaction").
		AssertSee("<title>Edit · Wangku</title>")
	for _, fragment := range []string{
		`<form method="post" action="/trx/` + in.ID + `" class="space-y-4" id="tx-form">`,
		`<input type="radio" name="arah" value="in" checked`,
		`value="2026-11-07"`,
		`value="123000" required data-manual="1"`,
		`<option value="GoPay">`,
		`>note &lt;b&gt;</textarea>`,
		`<details class="bg-w-sunken border border-w-halo rounded-2xl p-4" open>`,
		`<input name="items[0][nama]" value="Kopi"`,
		`<input name="items[0][qty]" type="number" step="any" min="0" value="0.5"`,
		`<input name="items[0][line_total]" type="number" step="1" min="0" value="1000"`,
		`">Salary</option>`,
	} {
		if !strings.Contains(res.Body, fragment) {
			t.Errorf("edit form lacks %s", fragment)
		}
	}
	assertCSRFWired(t, res.Body)

	sari := client.NewBrowser()
	makeUser(t, client, "sari", "pw123456")
	signIn(sari, "sari", "pw123456").AssertAuthenticated()
	assertError(t, sari.Get("/trx/"+in.ID+"/edit"), 404, "not found")
	assertError(t, sari.Post("/trx/"+in.ID, url.Values{"arah": {"out"}, "tanggal": {"2026-11-07"}, "amount": {"1"}}), 404, "not found")
	if after, _ := transactions.Get(client.Context(), user.ID, in.ID); after.Amount != 123000 {
		t.Errorf("sari changed admin's transaction: %+v", after)
	}
}

// The edit form posts the photo back, so saving keeps the receipt.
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

	client.Get("/trx/" + in.ID + "/edit").AssertOK().
		AssertSee(`<input type="hidden" name="photo" value="` + photo.ID + `">`).
		AssertSee(`<input type="hidden" name="source" value="scan">`).
		AssertSee(`Receipt attached: <a href="/photo/` + photo.ID + `" class="text-w-brand underline">view photo</a>`)

	client.WithoutRedirects().Post("/trx/"+in.ID, url.Values{
		"arah": {"out"}, "tanggal": {"2026-11-05"}, "amount": {"30000"}, "photo": {photo.ID}, "source": {"scan"},
	}).AssertFound()

	after, _ := transactions.Get(client.Context(), user.ID, in.ID)
	if after.Photo == nil || *after.Photo != photo.ID || after.Source != "scan" || after.Amount != 30000 {
		t.Errorf("after = %+v, want the photo kept", after)
	}
}

func TestStoreInvalidInputIs400ErrorPage(t *testing.T) {
	client, _ := webUser(t, "budi")

	for _, c := range []struct {
		form url.Values
		msg  string
	}{
		{url.Values{"arah": {"out"}, "tanggal": {"bukan-tanggal"}, "amount": {"-5"}, "source": {"manual"}}, "invalid date (YYYY-MM-DD)"},
		{url.Values{"tanggal": {"2026-11-06"}, "amount": {"-5"}}, "amount must be a whole number ≥ 0"},
		{url.Values{"tanggal": {"2026-11-06"}, "amount": {"1.5"}}, "amount must be a whole number ≥ 0"},
		{url.Values{"tanggal": {"2026-11-06"}, "amount": {"abc"}}, "amount must be a whole number ≥ 0"},
		{url.Values{"tanggal": {"2026-11-06"}, "amount": {"1"}, "items[0][nama]": {"x"}, "items[0][qty]": {"0"}}, "item qty must be &gt; 0"},
	} {
		res := client.Post("/trx", c.form).AssertStatus(http.StatusBadRequest).
			AssertSee("Failed to save").
			AssertSee("<title>Error · Wangku</title>").
			AssertSee(`<a href="/baru" class="text-w-brand underline">try again</a>`)
		if !strings.Contains(res.Body, `<p class="text-w-expense">`+c.msg+`</p>`) {
			t.Errorf("%v: body lacks %q", c.form, c.msg)
		}
	}
}

func TestStoreRejectedByTheServiceIs400WithBackLink(t *testing.T) {
	client, _ := webUser(t, "budi")

	client.Post("/trx", url.Values{"tanggal": {"2026-11-06"}, "amount": {"1"}, "photo": {"someone-elses"}}).
		AssertStatus(http.StatusBadRequest).
		AssertSee("Failed to save").
		AssertSee(`<p class="text-w-expense">invalid photo</p>`).
		AssertSee(`<a href="/" class="text-w-brand underline">back</a>`)
}

func TestUpdateInvalidInputIs400WithoutLink(t *testing.T) {
	client, user := webUser(t, "budi")
	in := webTx()
	upsert(t, client, user, in)

	client.Post("/trx/"+in.ID, url.Values{"tanggal": {"x"}, "amount": {"1"}}).
		AssertStatus(http.StatusBadRequest).
		AssertSee(`<p class="text-w-expense">invalid date (YYYY-MM-DD)</p>`).
		AssertDontSee("try again")
}
