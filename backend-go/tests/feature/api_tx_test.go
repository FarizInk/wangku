package feature_test

import (
	"encoding/json"
	"io"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/database/factories"
	"app/database/seeders"
	"app/models"
	"app/tests"
)

// apiUser makes a user and returns a client carrying their bearer token.
func apiUser(t *testing.T, client *laraveltest.Client, username string) (*laraveltest.Client, models.User) {
	t.Helper()
	user := makeUser(t, client, username, "pw123456")

	return client.WithToken(login(t, client, username, "pw123456")), user
}

// txBody is a POST /api/transactions body as the APK sends it.
func txBody(id string, change ...func(map[string]any)) map[string]any {
	body := map[string]any{
		"id":          id,
		"arah":        "out",
		"tanggal":     "2026-11-05",
		"amount":      25000,
		"title":       "Makan siang",
		"kategori_id": nil,
		"pihak":       "Warteg Bu Siti",
		"dompet":      "Tunai",
		"catatan":     nil,
		"photo":       nil,
		"source":      "manual",
		"items":       []any{},
		"updated_at":  "2026-11-05T10:00:00.000Z",
	}
	for _, c := range change {
		c(body)
	}

	return body
}

func set(key string, value any) func(map[string]any) {
	return func(m map[string]any) { m[key] = value }
}

func assertBody(t *testing.T, got, want string) {
	t.Helper()
	if got != want {
		t.Errorf("body =\n%s\nwant\n%s", got, want)
	}
}

const txJSON = `{"id":"tx-1","arah":"out","tanggal":"2026-11-05","amount":25000,"title":"Makan siang","kategori_id":null,` +
	`"pihak":"Warteg Bu Siti","dompet":"Tunai","catatan":null,"photo":null,"source":"manual","deleted":false,` +
	`"created_at":"2026-11-05T10:00:00.000Z","updated_at":"2026-11-05T10:00:00.000Z",` +
	`"items":[{"nama":"nasi goreng","qty":1,"unit_price":25000,"line_total":25000}]}`

func TestTransactionsHappyPath(t *testing.T) {
	client := tests.New(t)
	api, _ := apiUser(t, client, "admin")
	body := txBody("tx-1", set("items", []any{map[string]any{"nama": "nasi goreng", "qty": 1, "unit_price": 25000, "line_total": 25000}}))

	post := api.PostJSON("/api/transactions", body).AssertOK()
	assertBody(t, post.Body, `{"transaction":`+txJSON+`,"stale":false}`)

	list := api.GetJSON("/api/transactions?month=2026-11").AssertOK()
	assertBody(t, list.Body, `{"transactions":[`+txJSON+`],"summary":{"keluar":25000,"masuk":0}}`)

	show := api.GetJSON("/api/transactions/tx-1").AssertOK()
	assertBody(t, show.Body, `{"transaction":`+txJSON+`}`)

	del := api.DeleteJSON("/api/transactions/tx-1", map[string]string{"updated_at": "2026-11-05T10:00:00.002Z"}).AssertOK()
	assertBody(t, del.Body, `{"stale":false}`)

	assertBody(t, api.GetJSON("/api/transactions?month=2026-11").Body, `{"transactions":[],"summary":{"keluar":0,"masuk":0}}`)
	// The tombstone is still readable by id.
	if !strings.Contains(api.GetJSON("/api/transactions/tx-1").AssertOK().Body, `"deleted":true`) {
		t.Error("tombstone not served")
	}
}

func TestPostStaleTransactionAnswersStaleTrue(t *testing.T) {
	client := tests.New(t)
	api, _ := apiUser(t, client, "admin")
	api.PostJSON("/api/transactions", txBody("tx-s", set("updated_at", "2026-11-05T12:00:00.000Z"))).AssertOK()

	res := api.PostJSON("/api/transactions", txBody("tx-s", set("amount", 1), set("updated_at", "2026-11-05T09:00:00.000Z"))).AssertOK()
	body := res.JSON[struct {
		Transaction struct {
			Amount int64 `json:"amount"`
		} `json:"transaction"`
		Stale bool `json:"stale"`
	}]()
	if !body.Stale || body.Transaction.Amount != 25000 {
		t.Errorf("body = %s", res.Body)
	}
	// Equal timestamps: the server wins.
	if !strings.HasSuffix(api.PostJSON("/api/transactions", txBody("tx-s", set("updated_at", "2026-11-05T12:00:00.000Z"))).Body, `"stale":true}`) {
		t.Error("tie was not stale")
	}
}

func TestOtherUsersTransactionIs404AndDeleteIsStale(t *testing.T) {
	client := tests.New(t)
	admin, _ := apiUser(t, client, "admin")
	sari, _ := apiUser(t, client, "sari")
	admin.PostJSON("/api/transactions", txBody("tx-a")).AssertOK()

	assertError(t, sari.GetJSON("/api/transactions/tx-a"), http.StatusNotFound, "not found")
	assertBody(t, sari.DeleteJSON("/api/transactions/tx-a", map[string]string{"updated_at": "2027-01-01T00:00:00.000Z"}).AssertOK().Body, `{"stale":true}`)
	admin.GetJSON("/api/transactions/tx-a").AssertOK()
	assertBody(t, sari.GetJSON("/api/transactions?month=2026-11").Body, `{"transactions":[],"summary":{"keluar":0,"masuk":0}}`)
	// Reusing another user's id is refused, not an overwrite.
	assertError(t, sari.PostJSON("/api/transactions", txBody("tx-a", set("updated_at", "2027-01-01T00:00:00.000Z"))),
		http.StatusBadRequest, "UNIQUE constraint failed: transactions.id")
}

func TestTransactionRoutesRequireAuth(t *testing.T) {
	client := tests.New(t)

	assertError(t, client.GetJSON("/api/transactions?month=2026-11"), http.StatusUnauthorized, "unauthorized")
	assertError(t, client.GetJSON("/api/transactions/x"), http.StatusUnauthorized, "unauthorized")
	assertError(t, client.PostJSON("/api/transactions", txBody("x")), http.StatusUnauthorized, "unauthorized")
	assertError(t, client.DeleteJSON("/api/transactions/x", map[string]string{"updated_at": "x"}), http.StatusUnauthorized, "unauthorized")
	assertError(t, client.GetJSON("/api/categories?arah=out"), http.StatusUnauthorized, "unauthorized")
	assertError(t, client.PostJSON("/api/categories", map[string]string{"arah": "out", "nama": "x"}), http.StatusUnauthorized, "unauthorized")
	assertError(t, client.GetJSON("/api/dompet"), http.StatusUnauthorized, "unauthorized")
	// A guest's malformed body is still a guest.
	assertError(t, client.PostBody("/api/transactions", "application/json", []byte("{bad")), http.StatusUnauthorized, "unauthorized")
	assertError(t, client.PostBody("/api/auth/change-password", "application/json", []byte("{bad")), http.StatusUnauthorized, "unauthorized")
}

// The messages are the Bun backend's zod messages, "<path>: <message>",
// recorded from zod 4.6.7 with the same schema.
func TestInvalidTransactionBodyIs400WithZodMessage(t *testing.T) {
	client := tests.New(t)
	api, _ := apiUser(t, client, "admin")
	item := func(change ...func(map[string]any)) map[string]any {
		m := map[string]any{"nama": "x", "qty": 1, "unit_price": 1000, "line_total": nil}
		for _, c := range change {
			c(m)
		}

		return m
	}
	without := func(key string) func(map[string]any) {
		return func(m map[string]any) { delete(m, key) }
	}

	for name, tc := range map[string]struct {
		body any
		want string
	}{
		"null body":          {nil, ": Invalid input: expected object, received null"},
		"array body":         {[]any{}, ": Invalid input: expected object, received array"},
		"empty object":       {map[string]any{}, "id: Invalid input: expected string, received undefined"},
		"id empty":           {txBody(""), "id: Too small: expected string to have >=1 characters"},
		"id number":          {txBody("x", set("id", 5)), "id: Invalid input: expected string, received number"},
		"id null":            {txBody("x", set("id", nil)), "id: Invalid input: expected string, received null"},
		"arah unknown":       {txBody("x", set("arah", "x")), `arah: Invalid option: expected one of "in"|"out"`},
		"arah missing":       {txBody("x", without("arah")), `arah: Invalid option: expected one of "in"|"out"`},
		"tanggal word":       {txBody("x", set("tanggal", "kemarin")), "tanggal: must be YYYY-MM-DD"},
		"tanggal number":     {txBody("x", set("tanggal", 5)), "tanggal: Invalid input: expected string, received number"},
		"amount negative":    {txBody("x", set("amount", -5)), "amount: amount must be ≥ 0"},
		"amount fraction":    {txBody("x", set("amount", 1.5)), "amount: Invalid input: expected int, received number"},
		"amount text":        {txBody("x", set("amount", "5")), "amount: Invalid input: expected number, received string"},
		"amount null":        {txBody("x", set("amount", nil)), "amount: Invalid input: expected number, received null"},
		"amount unsafe":      {txBody("x", set("amount", int64(1)<<53)), "amount: Too big: expected int to be <=9007199254740991"},
		"amount -unsafe":     {txBody("x", set("amount", -(int64(1)<<60))), "amount: Too small: expected int to be >=-9007199254740991"},
		"title missing":      {txBody("x", without("title")), "title: Invalid input: expected string, received undefined"},
		"title boolean":      {txBody("x", set("title", true)), "title: Invalid input: expected string, received boolean"},
		"pihak object":       {txBody("x", set("pihak", map[string]any{})), "pihak: Invalid input: expected string, received object"},
		"catatan array":      {txBody("x", set("catatan", []any{})), "catatan: Invalid input: expected string, received array"},
		"source unknown":     {txBody("x", set("source", "x")), `source: Invalid option: expected one of "manual"|"scan"`},
		"items missing":      {txBody("x", without("items")), "items: Invalid input: expected array, received undefined"},
		"items null":         {txBody("x", set("items", nil)), "items: Invalid input: expected array, received null"},
		"items object":       {txBody("x", set("items", map[string]any{})), "items: Invalid input: expected array, received object"},
		"item null":          {txBody("x", set("items", []any{nil})), "items.0: Invalid input: expected object, received null"},
		"item nama empty":    {txBody("x", set("items", []any{item(set("nama", ""))})), "items.0.nama: Too small: expected string to have >=1 characters"},
		"item qty zero":      {txBody("x", set("items", []any{item(set("qty", 0))})), "items.0.qty: qty must be > 0"},
		"item qty text":      {txBody("x", set("items", []any{item(set("qty", "1"))})), "items.0.qty: Invalid input: expected number, received string"},
		"item price -1":      {txBody("x", set("items", []any{item(set("unit_price", -1))})), "items.0.unit_price: Too small: expected number to be >=0"},
		"item price 1.5":     {txBody("x", set("items", []any{item(set("unit_price", 1.5))})), "items.0.unit_price: Invalid input: expected int, received number"},
		"item total 1.5":     {txBody("x", set("items", []any{item(set("line_total", 1.5))})), "items.0.line_total: Invalid input: expected int, received number"},
		"item total missing": {txBody("x", set("items", []any{item(without("line_total"))})), "items.0.line_total: Invalid input: expected number, received undefined"},
		"second item":        {txBody("x", set("items", []any{item(), item(set("qty", -1))})), "items.1.qty: qty must be > 0"},
		"updated_at word":    {txBody("x", set("updated_at", "x")), "updated_at: must be ISO UTC (…Z)"},
		"updated_at missing": {txBody("x", without("updated_at")), "updated_at: Invalid input: expected string, received undefined"},
		"first issue wins":   {txBody("x", set("arah", "x"), set("amount", -1)), `arah: Invalid option: expected one of "in"|"out"`},
	} {
		t.Run(name, func(t *testing.T) {
			assertError(t, api.PostJSON("/api/transactions", tc.body), http.StatusBadRequest, tc.want)
		})
	}
	if n, _ := model.Query[models.Transaction]().Count(client.Context()); n != 0 {
		t.Errorf("invalid bodies wrote %d rows", n)
	}
}

func TestValidTransactionEdgeValuesAccepted(t *testing.T) {
	client := tests.New(t)
	api, _ := apiUser(t, client, "admin")

	for name, body := range map[string]map[string]any{
		"amount zero":          txBody("e1", set("amount", 0)),
		"amount max safe":      txBody("e2", set("amount", int64(1)<<53-1)),
		"amount 1e3":           txBody("e3", set("amount", 1e3)),
		"negative line_total":  txBody("e4", set("items", []any{map[string]any{"nama": "diskon", "qty": 0.5, "unit_price": 0, "line_total": -500}})),
		"no fraction updated":  txBody("e5", set("updated_at", "2026-11-05T10:00:00Z")),
		"micro updated":        txBody("e6", set("updated_at", "2026-11-05T10:00:00.123456Z")),
		"unknown keys ignored": txBody("e7", set("deleted", true), set("created_at", "1999"), set("extra", 1)),
	} {
		t.Run(name, func(t *testing.T) {
			res := api.PostJSON("/api/transactions", body).AssertOK()
			if !strings.HasSuffix(res.Body, `"stale":false}`) {
				t.Errorf("body = %s", res.Body)
			}
		})
	}
	got := api.GetJSON("/api/transactions/e5").Body
	if !strings.Contains(got, `"created_at":"2026-11-05T10:00:00Z","updated_at":"2026-11-05T10:00:00Z"`) {
		t.Errorf("timestamps not verbatim: %s", got)
	}
	if got := api.GetJSON("/api/transactions/e7").Body; !strings.Contains(got, `"deleted":false,"created_at":"2026-11-05T10:00:00.000Z"`) {
		t.Errorf("client deleted/created_at not ignored: %s", got)
	}
	if got := api.GetJSON("/api/transactions/e4").Body; !strings.Contains(got, `"items":[{"nama":"diskon","qty":0.5,"unit_price":0,"line_total":-500}]`) {
		t.Errorf("item = %s", got)
	}
}

func TestPostWithUnknownPhotoOrCategoryIs400(t *testing.T) {
	client := tests.New(t)
	api, _ := apiUser(t, client, "admin")
	sari := client.Create(factories.User)
	hers := client.Create(factories.Category, func(c *models.Category) { c.UserID = &sari.ID })

	assertError(t, api.PostJSON("/api/transactions", txBody("p", set("photo", "nope"))), http.StatusBadRequest, "invalid photo")
	assertError(t, api.PostJSON("/api/transactions", txBody("k", set("kategori_id", hers.ID))), http.StatusBadRequest, "invalid category")
}

func TestDeleteTransactionValidation(t *testing.T) {
	client := tests.New(t)
	api, _ := apiUser(t, client, "admin")
	api.PostJSON("/api/transactions", txBody("d1")).AssertOK()

	for name, body := range map[string]any{
		"empty":   map[string]any{"updated_at": ""},
		"missing": map[string]any{},
		"number":  map[string]any{"updated_at": 5},
		"null":    nil,
	} {
		t.Run(name, func(t *testing.T) {
			assertError(t, api.DeleteJSON("/api/transactions/d1", body), http.StatusBadRequest, "must be ISO UTC timestamp")
		})
	}
	assertError(t, api.WithHeader("Content-Type", "application/json").Delete("/api/transactions/d1"), http.StatusBadRequest, "must be ISO UTC timestamp")
	assertError(t, api.PostBody("/api/transactions", "application/json", []byte("{bad")), http.StatusBadRequest, ": Invalid input: expected object, received null")
	assertError(t, api.PostBody("/api/categories", "application/json", []byte("{bad")), http.StatusBadRequest, ": Invalid input: expected object, received null")
	// Like Bun, DELETE only needs a non-empty string: no ISO check.
	assertBody(t, api.DeleteJSON("/api/transactions/d1", map[string]string{"updated_at": "zzz"}).AssertOK().Body, `{"stale":false}`)
}

func TestTransactionsMonthDefaultsToCurrentUTCMonth(t *testing.T) {
	client := tests.New(t)
	api, _ := apiUser(t, client, "admin")
	api.PostJSON("/api/transactions", txBody("nov", set("tanggal", "2026-11-30"))).AssertOK()
	api.PostJSON("/api/transactions", txBody("dec", set("tanggal", "2026-12-01"))).AssertOK()

	// 06:30 in Jakarta on 1 December is still November in UTC.
	client.TravelTo(time.Date(2026, 11, 30, 23, 30, 0, 0, time.UTC))
	if got := ids(t, api.GetJSON("/api/transactions").AssertOK().Body); !slices.Equal(got, []string{"nov"}) {
		t.Errorf("default month = %v", got)
	}
	// An empty month matches every month, as Bun's LIKE '' || '%' did.
	if got := ids(t, api.GetJSON("/api/transactions?month=").AssertOK().Body); !slices.Equal(got, []string{"dec", "nov"}) {
		t.Errorf("empty month = %v", got)
	}
}

func ids(t *testing.T, body string) []string {
	t.Helper()
	var list struct {
		Transactions []struct {
			ID string `json:"id"`
		} `json:"transactions"`
	}
	if err := json.Unmarshal([]byte(body), &list); err != nil {
		t.Fatal(err)
	}
	out := []string{}
	for _, tx := range list.Transactions {
		out = append(out, tx.ID)
	}

	return out
}

func TestCategoriesListCreateDuplicate(t *testing.T) {
	seeders.Out = io.Discard
	client := tests.New(t).Seed("bootstrap")
	api, _ := apiUser(t, client, "budi")

	list := api.GetJSON("/api/categories?arah=out").AssertOK()
	var cats struct {
		Categories []map[string]any `json:"categories"`
	}
	if err := json.Unmarshal([]byte(list.Body), &cats); err != nil {
		t.Fatal(err)
	}
	if len(cats.Categories) != 7 || cats.Categories[0]["nama"] != "Bills" {
		t.Fatalf("categories = %s", list.Body)
	}
	if keys := slices.Sorted(maps.Keys(cats.Categories[0])); !slices.Equal(keys, []string{"arah", "icon", "id", "mine", "nama"}) {
		t.Errorf("keys = %v", keys)
	}
	if !strings.Contains(list.Body, `"arah":"out","nama":"Bills","icon":null,"mine":false}`) {
		t.Errorf("category shape = %s", list.Body)
	}
	// Anything but "in" lists outgoing categories.
	if api.GetJSON("/api/categories").Body != list.Body || api.GetJSON("/api/categories?arah=x").Body != list.Body {
		t.Error("default direction is not out")
	}
	if in := api.GetJSON("/api/categories?arah=in").Body; !strings.Contains(in, `"nama":"Salary"`) || strings.Contains(in, `"nama":"Food"`) {
		t.Errorf("in = %s", in)
	}

	made := api.PostJSON("/api/categories", map[string]string{"arah": "out", "nama": "Hobi"}).AssertOK()
	var created struct {
		Category struct {
			ID string `json:"id"`
		} `json:"category"`
	}
	if err := json.Unmarshal([]byte(made.Body), &created); err != nil {
		t.Fatal(err)
	}
	assertBody(t, made.Body, `{"category":{"id":"`+created.Category.ID+`","arah":"out","nama":"Hobi","icon":null,"mine":true}}`)
	if !strings.Contains(api.GetJSON("/api/categories?arah=out").Body, `"nama":"Hobi","icon":null,"mine":true}`) {
		t.Error("new category not listed")
	}

	assertError(t, api.PostJSON("/api/categories", map[string]string{"arah": "out", "nama": "Food"}), http.StatusBadRequest, "category already exists")
	assertError(t, api.PostJSON("/api/categories", map[string]string{"arah": "out", "nama": "Hobi"}), http.StatusBadRequest, "category already exists")
}

func TestCreateCategoryValidation(t *testing.T) {
	client := tests.New(t)
	api, _ := apiUser(t, client, "budi")

	for name, tc := range map[string]struct {
		body any
		want string
	}{
		"null":         {nil, ": Invalid input: expected object, received null"},
		"arah unknown": {map[string]any{"arah": "x", "nama": "a"}, `arah: Invalid option: expected one of "in"|"out"`},
		"arah missing": {map[string]any{"nama": "a"}, `arah: Invalid option: expected one of "in"|"out"`},
		"nama empty":   {map[string]any{"arah": "in", "nama": ""}, "nama: Too small: expected string to have >=1 characters"},
		"nama missing": {map[string]any{"arah": "in"}, "nama: Invalid input: expected string, received undefined"},
	} {
		t.Run(name, func(t *testing.T) {
			assertError(t, api.PostJSON("/api/categories", tc.body), http.StatusBadRequest, tc.want)
		})
	}
	// Names are stored as sent.
	if got := api.PostJSON("/api/categories", map[string]string{"arah": "in", "nama": " Bonus "}).AssertOK().Body; !strings.HasSuffix(got, `"arah":"in","nama":" Bonus ","icon":null,"mine":true}}`) {
		t.Errorf("body = %s", got)
	}
}

func TestDompetDistinctFromOwnTransactions(t *testing.T) {
	client := tests.New(t)
	api, _ := apiUser(t, client, "admin")
	sari, _ := apiUser(t, client, "sari")

	assertBody(t, api.GetJSON("/api/dompet").AssertOK().Body, `{"dompet":[]}`)
	api.PostJSON("/api/transactions", txBody("d1", set("dompet", "Tunai"))).AssertOK()
	api.PostJSON("/api/transactions", txBody("d2", set("dompet", "GoPay"))).AssertOK()
	api.PostJSON("/api/transactions", txBody("d3", set("dompet", "Tunai"))).AssertOK()
	api.PostJSON("/api/transactions", txBody("d4", set("dompet", nil))).AssertOK()
	sari.PostJSON("/api/transactions", txBody("d5", set("dompet", "BCA"))).AssertOK()

	assertBody(t, api.GetJSON("/api/dompet").AssertOK().Body, `{"dompet":["GoPay","Tunai"]}`)
}

// Review Focus #2: amounts above 2^31 and Indonesian text survive
// JSON → SQLite → JSON unchanged.
func TestBigAmountAndUnicodeRoundTrip(t *testing.T) {
	client := tests.New(t)
	api, _ := apiUser(t, client, "admin")
	body := txBody("big",
		set("amount", 3000000000),
		set("title", "Kopi Susu Gula Aren — 2×"),
		set("pihak", "Toko «Sumber Rejeki» & Co"),
		set("catatan", "baris 1\nbaris 2 \"kutip\" <b>"),
		set("items", []any{map[string]any{"nama": "Kopi Susu Gula Aren — 2×", "qty": 2, "unit_price": 1500000000, "line_total": 3000000000}}),
	)
	api.PostJSON("/api/transactions", body).AssertOK()

	got := api.GetJSON("/api/transactions/big").AssertOK().Body
	for _, want := range []string{
		`"amount":3000000000`,
		`"title":"Kopi Susu Gula Aren — 2×"`,
		`"pihak":"Toko «Sumber Rejeki» & Co"`,
		`"catatan":"baris 1\nbaris 2 \"kutip\" <b>"`,
		`"items":[{"nama":"Kopi Susu Gula Aren — 2×","qty":2,"unit_price":1500000000,"line_total":3000000000}]`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("missing %s in %s", want, got)
		}
	}
	if got := api.GetJSON("/api/transactions?month=2026-11").Body; !strings.HasSuffix(got, `],"summary":{"keluar":3000000000,"masuk":0}}`) {
		t.Errorf("list = %s", got)
	}
}

// Review Focus #3: every optional field sent as null is accepted and comes
// back as null — not omitted, not "".
func TestExplicitNullsAcceptedAndEchoed(t *testing.T) {
	client := tests.New(t)
	api, _ := apiUser(t, client, "admin")
	body := txBody("nulls", set("title", nil), set("pihak", nil), set("dompet", nil), set("kategori_id", nil), set("catatan", nil), set("photo", nil),
		set("items", []any{map[string]any{"nama": "x", "qty": 1, "unit_price": 0, "line_total": nil}}))

	want := `{"id":"nulls","arah":"out","tanggal":"2026-11-05","amount":25000,"title":null,"kategori_id":null,"pihak":null,` +
		`"dompet":null,"catatan":null,"photo":null,"source":"manual","deleted":false,"created_at":"2026-11-05T10:00:00.000Z",` +
		`"updated_at":"2026-11-05T10:00:00.000Z","items":[{"nama":"x","qty":1,"unit_price":0,"line_total":null}]}`
	assertBody(t, api.PostJSON("/api/transactions", body).AssertOK().Body, `{"transaction":`+want+`,"stale":false}`)
	assertBody(t, api.GetJSON("/api/transactions/nulls").Body, `{"transaction":`+want+`}`)

	// Empty strings stay empty strings.
	api.PostJSON("/api/transactions", txBody("empty", set("title", ""), set("dompet", ""))).AssertOK()
	if got := api.GetJSON("/api/transactions/empty").Body; !strings.Contains(got, `"title":"",`) || !strings.Contains(got, `"dompet":"",`) {
		t.Errorf("empty strings changed: %s", got)
	}
}
