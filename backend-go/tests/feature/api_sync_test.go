package feature_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/webtest"

	"app/models"
	"app/tests"
)

func upsertOp(tx map[string]any) map[string]any {
	return map[string]any{"op": "upsert", "transaction": tx}
}

func deleteOp(id, updatedAt string) map[string]any {
	return map[string]any{"op": "delete", "id": id, "updated_at": updatedAt}
}

func push(api *laraveltest.Client, ops ...any) *webtest.Response {
	return api.PostJSON("/api/sync/push", map[string]any{"ops": ops})
}

type pulled struct {
	Transactions []struct {
		ID        string `json:"id"`
		Amount    int64  `json:"amount"`
		Deleted   bool   `json:"deleted"`
		UpdatedAt string `json:"updated_at"`
	} `json:"transactions"`
	ServerTime string `json:"serverTime"`
}

func (p pulled) ids() []string {
	out := []string{}
	for _, tx := range p.Transactions {
		out = append(out, tx.ID)
	}

	return out
}

func pull(t *testing.T, api *laraveltest.Client, query string) pulled {
	t.Helper()
	res := api.GetJSON("/api/sync/pull" + query).AssertOK()
	var p pulled
	if err := json.Unmarshal([]byte(res.Body), &p); err != nil {
		t.Fatal(err)
	}

	return p
}

func TestPushUpsertsAndDeleteThenPullServesTombstone(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC))
	api, _ := apiUser(t, client, "admin")

	res := push(api,
		upsertOp(txBody("tx-1")), upsertOp(txBody("tx-2")), upsertOp(txBody("tx-3")),
		deleteOp("tx-3", "2026-11-06T10:00:00.000Z"),
	).AssertOK()
	assertBody(t, res.Body, `{"results":[{"id":"tx-1","status":"applied"},{"id":"tx-2","status":"applied"},`+
		`{"id":"tx-3","status":"applied"},{"id":"tx-3","status":"applied"}],"serverTime":"2026-11-10T00:00:00.000Z"}`)

	got := api.GetJSON("/api/sync/pull").AssertOK().Body
	row := func(id, deleted, updatedAt string) string {
		return fmt.Sprintf(`{"id":%q,"arah":"out","tanggal":"2026-11-05","amount":25000,"title":"Makan siang","kategori_id":null,`+
			`"pihak":"Warteg Bu Siti","dompet":"Tunai","catatan":null,"photo":null,"source":"manual","deleted":%s,`+
			`"created_at":"2026-11-05T10:00:00.000Z","updated_at":%q,"items":[]}`, id, deleted, updatedAt)
	}
	assertBody(t, got, `{"transactions":[`+
		row("tx-1", "false", "2026-11-05T10:00:00.000Z")+","+row("tx-2", "false", "2026-11-05T10:00:00.000Z")+","+
		row("tx-3", "true", "2026-11-06T10:00:00.000Z")+`],"serverTime":"2026-11-10T00:00:00.000Z"}`)
}

func TestPushOlderUpdatedAtIsStale(t *testing.T) {
	client := tests.New(t)
	api, _ := apiUser(t, client, "admin")
	push(api, upsertOp(txBody("tx", set("updated_at", "2026-11-05T12:00:00.000Z")))).AssertOK()

	res := push(api,
		upsertOp(txBody("tx", set("amount", 1), set("updated_at", "2026-11-05T09:00:00.000Z"))),
		upsertOp(txBody("tx", set("amount", 2), set("updated_at", "2026-11-05T12:00:00.000Z"))), // tie: server wins
		deleteOp("tx", "2026-11-05T11:00:00.000Z"),
		deleteOp("nope", "2026-11-05T11:00:00.000Z"),
	).AssertOK()
	if !strings.HasPrefix(res.Body, `{"results":[{"id":"tx","status":"stale"},{"id":"tx","status":"stale"},{"id":"tx","status":"stale"},{"id":"nope","status":"stale"}],"serverTime":"`) {
		t.Errorf("body = %s", res.Body)
	}
	if p := pull(t, api, ""); len(p.Transactions) != 1 || p.Transactions[0].Amount != 25000 || p.Transactions[0].Deleted {
		t.Errorf("stale push changed the row: %+v", p.Transactions)
	}
}

func TestPullSinceServerTimeReturnsOnlyLaterChanges(t *testing.T) {
	client := tests.New(t)
	client.TravelTo(time.Date(2026, 11, 10, 0, 0, 0, 0, time.UTC))
	api, _ := apiUser(t, client, "admin")
	push(api, upsertOp(txBody("t1", set("updated_at", "2026-11-05T10:00:00.000Z")))).AssertOK()
	first := pull(t, api, "")
	if !slices.Equal(first.ids(), []string{"t1"}) {
		t.Fatalf("first pull = %v", first.ids())
	}

	client.TravelTo(time.Date(2026, 11, 10, 1, 0, 0, 0, time.UTC))
	push(api, upsertOp(txBody("t2", set("updated_at", "2026-11-10T01:30:00.000Z")))).AssertOK()

	second := pull(t, api, "?since="+first.ServerTime)
	if !slices.Equal(second.ids(), []string{"t2"}) || second.ServerTime != "2026-11-10T01:00:00.000Z" {
		t.Errorf("second pull = %v at %s", second.ids(), second.ServerTime)
	}
	// since is the exclusive lower bound, compared as a string.
	if got := pull(t, api, "?since=2026-11-10T01:30:00.000Z").ids(); len(got) != 0 {
		t.Errorf("since == updated_at = %v", got)
	}
	assertBody(t, api.GetJSON("/api/sync/pull?since=2027").Body, `{"transactions":[],"serverTime":"2026-11-10T01:00:00.000Z"}`)
}

func TestPullLimitDefaultsCapsAndOrdersByUpdatedAt(t *testing.T) {
	client := tests.New(t)
	api, _ := apiUser(t, client, "admin")
	var ops []any
	for i := range 503 {
		ops = append(ops, upsertOp(txBody("t"+strconv.Itoa(1000+i), set("updated_at", "2026-11-05T10:"+pad(i/60)+":"+pad(i%60)+"Z"))))
	}
	// Batches of at most 500 operations.
	push(api, ops[:500]...).AssertOK()
	push(api, ops[500:]...).AssertOK()

	if n := len(pull(t, api, "").Transactions); n != 500 {
		t.Errorf("default limit gave %d", n)
	}
	if n := len(pull(t, api, "?limit=9999").Transactions); n != 500 {
		t.Errorf("capped limit gave %d", n)
	}
	// Oldest change first: the page is the oldest changes.
	if got := pull(t, api, "?limit=2").ids(); !slices.Equal(got, []string{"t1000", "t1001"}) {
		t.Errorf("limit=2 = %v", got)
	}
	if got := pull(t, api, "?limit=2.9").ids(); !slices.Equal(got, []string{"t1000", "t1001"}) {
		t.Errorf("limit=2.9 = %v", got)
	}
	for _, limit := range []string{"1e0", " 1 ", "0x1", "+1"} {
		if n := len(pull(t, api, "?limit="+strings.ReplaceAll(limit, " ", "%20")).Transactions); n != 1 {
			t.Errorf("limit=%q gave %d", limit, n)
		}
	}
	// A page's last updated_at continues the pull.
	if got := pull(t, api, "?limit=2&since=2026-11-05T10:00:01Z").ids(); !slices.Equal(got, []string{"t1002", "t1003"}) {
		t.Errorf("continued = %v", got)
	}
	for _, limit := range []string{"0", "-3", "0.5", "abc", "", "NaN", "Infinity", "1_0", "0x", "1e999", "0b2"} {
		assertError(t, api.GetJSON("/api/sync/pull?limit="+limit), http.StatusBadRequest, "must be a number")
	}
}

func pad(n int) string {
	if n < 10 {
		return "0" + strconv.Itoa(n)
	}

	return strconv.Itoa(n)
}

func TestPushMoreThan500OpsIs400(t *testing.T) {
	client := tests.New(t)
	api, _ := apiUser(t, client, "admin")
	ops := func(n int) []any {
		out := make([]any, n)
		for i := range out {
			out[i] = deleteOp("x", "2026-01-01T00:00:00.000Z")
		}

		return out
	}

	assertError(t, push(api, ops(501)...), http.StatusBadRequest, "ops: Too big: expected array to have <=500 items")
	push(api, ops(500)...).AssertOK()
	assertBody(t, push(api).AssertOK().Body[:15], `{"results":[],"`)
	// An invalid operation is reported before the size.
	assertError(t, push(api, append(ops(500), 5)...), http.StatusBadRequest, "ops.500: Invalid input")
}

func TestSyncRoutesRequireAuth(t *testing.T) {
	client := tests.New(t)

	assertError(t, client.GetJSON("/api/sync/pull"), http.StatusUnauthorized, "unauthorized")
	assertError(t, client.PostJSON("/api/sync/push", map[string]any{"ops": []any{}}), http.StatusUnauthorized, "unauthorized")
	assertError(t, client.PostBody("/api/sync/push", "application/json", []byte("{bad")), http.StatusUnauthorized, "unauthorized")
}

func TestPushBadOpIsErrorAndNeighboursStillApply(t *testing.T) {
	client := tests.New(t)
	api, _ := apiUser(t, client, "admin")
	sari, _ := apiUser(t, client, "sari")
	sari.PostJSON("/api/transactions", txBody("hers")).AssertOK()

	res := push(api,
		upsertOp(txBody("bad-photo", set("photo", "photoIdSegala"))),
		upsertOp(txBody("ok", set("title", "OK"))),
		upsertOp(txBody("bad-category", set("kategori_id", "nope"))),
		upsertOp(txBody("hers", set("updated_at", "2027-01-01T00:00:00.000Z"))),
		deleteOp("hers", "2027-01-01T00:00:00.000Z"),
	).AssertOK()
	if !strings.HasPrefix(res.Body, `{"results":[{"id":"bad-photo","status":"error"},{"id":"ok","status":"applied"},`+
		`{"id":"bad-category","status":"error"},{"id":"hers","status":"error"},{"id":"hers","status":"stale"}],"serverTime":"`) {
		t.Errorf("body = %s", res.Body)
	}
	if got := pull(t, api, "").ids(); !slices.Equal(got, []string{"ok"}) {
		t.Errorf("pulled %v", got)
	}
	// The other user's row is untouched.
	if p := pull(t, sari, ""); len(p.Transactions) != 1 || p.Transactions[0].Deleted || p.Transactions[0].UpdatedAt != "2026-11-05T10:00:00.000Z" {
		t.Errorf("hers = %+v", p.Transactions)
	}
}

func TestPushUpsertNewerThanTombstoneResurrects(t *testing.T) {
	client := tests.New(t)
	api, _ := apiUser(t, client, "admin")
	push(api, upsertOp(txBody("r1", set("updated_at", "2026-11-05T10:00:00.000Z"))),
		deleteOp("r1", "2026-11-06T10:00:00.000Z")).AssertOK()
	if p := pull(t, api, ""); len(p.Transactions) != 1 || !p.Transactions[0].Deleted {
		t.Fatal("not deleted")
	}

	res := push(api, upsertOp(txBody("r1", set("amount", 99000), set("updated_at", "2026-11-07T10:00:00.000Z")))).AssertOK()
	if !strings.Contains(res.Body, `{"id":"r1","status":"applied"}`) {
		t.Errorf("body = %s", res.Body)
	}
	if p := pull(t, api, ""); len(p.Transactions) != 1 || p.Transactions[0].Deleted || p.Transactions[0].Amount != 99000 {
		t.Errorf("after = %+v", p.Transactions)
	}
}

func TestPushRepeatedIDInOneBatchResolvesInOrder(t *testing.T) {
	client := tests.New(t)
	api, _ := apiUser(t, client, "admin")

	res := push(api,
		upsertOp(txBody("dup", set("amount", 1), set("updated_at", "2026-11-05T10:00:00.000Z"))),
		upsertOp(txBody("dup", set("amount", 2), set("updated_at", "2026-11-05T10:00:00.001Z"))),
		upsertOp(txBody("dup", set("amount", 3), set("updated_at", "2026-11-05T10:00:00.000Z"))),
	).AssertOK()
	if !strings.HasPrefix(res.Body, `{"results":[{"id":"dup","status":"applied"},{"id":"dup","status":"applied"},{"id":"dup","status":"stale"}]`) {
		t.Errorf("body = %s", res.Body)
	}
	if p := pull(t, api, ""); len(p.Transactions) != 1 || p.Transactions[0].Amount != 2 {
		t.Errorf("pulled %+v", p.Transactions)
	}
	if n, _ := model.Query[models.Transaction]().Count(client.Context()); n != 1 {
		t.Errorf("%d rows", n)
	}
}

// LWW compares updated_at as plain strings, as Bun's SQL did, and the value
// the client sent is what comes back: never reformatted to the ms layout.
func TestPullEchoesClientUpdatedAtVerbatim(t *testing.T) {
	client := tests.New(t)
	api, _ := apiUser(t, client, "admin")
	whole, micro := "2026-11-05T10:00:00Z", "2026-11-05T10:00:00.123456Z"
	push(api, upsertOp(txBody("whole", set("updated_at", whole))), upsertOp(txBody("micro", set("updated_at", micro)))).AssertOK()

	body := api.GetJSON("/api/sync/pull").AssertOK().Body
	for id, at := range map[string]string{"whole": whole, "micro": micro} {
		if !strings.Contains(body, `"id":"`+id+`"`) || !strings.Contains(body, `"created_at":"`+at+`","updated_at":"`+at+`"`) {
			t.Errorf("%s not echoed verbatim: %s", id, body)
		}
	}

	// ".5Z" sorts after ".123456Z": applied. Then "Z" (0x5A) sorts after
	// ".": a stored "…:00Z" beats an incoming "…:00.000Z", the same instant
	// but not the same string, and ".5Z" beats ".50Z" likewise.
	res := push(api,
		upsertOp(txBody("micro", set("amount", 5), set("updated_at", "2026-11-05T10:00:00.5Z"))),
		upsertOp(txBody("micro", set("amount", 6), set("updated_at", "2026-11-05T10:00:00.50Z"))),
		upsertOp(txBody("whole", set("amount", 7), set("updated_at", "2026-11-05T10:00:00.000Z"))),
		upsertOp(txBody("whole", set("amount", 8), set("updated_at", "2026-11-05T10:00:00.1Z"))),
	).AssertOK()
	if !strings.HasPrefix(res.Body, `{"results":[{"id":"micro","status":"applied"},{"id":"micro","status":"stale"},`+
		`{"id":"whole","status":"stale"},{"id":"whole","status":"stale"}]`) {
		t.Errorf("body = %s", res.Body)
	}
	// The same string order decides pull's since: "…:00Z" sorts after
	// "…:00.3Z", so the whole-second row counts as newer than it.
	got := api.GetJSON("/api/sync/pull?since=2026-11-05T10:00:00.3Z").AssertOK().Body
	if !strings.Contains(got, `"id":"micro"`) || !strings.Contains(got, `"updated_at":"2026-11-05T10:00:00.5Z"`) || !strings.Contains(got, `"id":"whole"`) {
		t.Errorf("pull since = %s", got)
	}
}

// The messages follow Bun's z.union of the upsert and the delete shape:
// recorded from zod 4.6.7 with the same schemas.
func TestPushBodyValidationMessages(t *testing.T) {
	client := tests.New(t)
	api, _ := apiUser(t, client, "admin")
	item := map[string]any{"nama": "x", "qty": 1, "unit_price": 1000, "line_total": nil}
	items := func(change ...func(map[string]any)) func(map[string]any) {
		m := map[string]any{}
		for k, v := range item {
			m[k] = v
		}
		for _, c := range change {
			c(m)
		}

		return set("items", []any{m})
	}
	without := func(key string) func(map[string]any) { return func(m map[string]any) { delete(m, key) } }
	up := func(change ...func(map[string]any)) any { return upsertOp(txBody("x", change...)) }

	for name, tc := range map[string]struct {
		body any
		want string
	}{
		"null body":             {nil, ": Invalid input: expected object, received null"},
		"array body":            {[]any{}, ": Invalid input: expected object, received array"},
		"ops missing":           {map[string]any{}, "ops: Invalid input: expected array, received undefined"},
		"ops text":              {map[string]any{"ops": "x"}, "ops: Invalid input: expected array, received string"},
		"ops null":              {map[string]any{"ops": nil}, "ops: Invalid input: expected array, received null"},
		"op number":             {map[string]any{"ops": []any{1}}, "ops.0: Invalid input"},
		"op null":               {map[string]any{"ops": []any{nil}}, "ops.0: Invalid input"},
		"op empty":              {map[string]any{"ops": []any{map[string]any{}}}, "ops.0: Invalid input"},
		"op unknown":            {map[string]any{"ops": []any{map[string]any{"op": "x"}}}, "ops.0: Invalid input"},
		"upsert no transaction": {map[string]any{"ops": []any{map[string]any{"op": "upsert"}}}, "ops.0: Invalid input"},
		"upsert tx number":      {map[string]any{"ops": []any{map[string]any{"op": "upsert", "transaction": 5}}}, "ops.0: Invalid input"},
		"upsert id empty":       {map[string]any{"ops": []any{up(set("id", ""))}}, "ops.0.transaction.id: Too small: expected string to have >=1 characters"},
		"upsert tanggal":        {map[string]any{"ops": []any{up(set("tanggal", "x"))}}, "ops.0.transaction.tanggal: must be YYYY-MM-DD"},
		"upsert amount < 0":     {map[string]any{"ops": []any{up(set("amount", -1))}}, "ops.0.transaction.amount: amount must be ≥ 0"},
		"upsert amount huge":    {map[string]any{"ops": []any{up(set("amount", 1e20))}}, "ops.0.transaction.amount: Too big: expected int to be <=9007199254740991"},
		"upsert updated_at":     {map[string]any{"ops": []any{up(set("updated_at", "x"))}}, "ops.0.transaction.updated_at: must be ISO UTC (…Z)"},
		"upsert refinements":    {map[string]any{"ops": []any{up(set("id", ""), set("amount", -1))}}, "ops.0.transaction.id: Too small: expected string to have >=1 characters"},
		"item nama":             {map[string]any{"ops": []any{up(items(set("nama", "")))}}, "ops.0.transaction.items.0.nama: Too small: expected string to have >=1 characters"},
		"item qty":              {map[string]any{"ops": []any{up(items(set("qty", 0)))}}, "ops.0.transaction.items.0.qty: qty must be > 0"},
		"item price":            {map[string]any{"ops": []any{up(items(set("unit_price", -1)))}}, "ops.0.transaction.items.0.unit_price: Too small: expected number to be >=0"},
		// A wrong type or option anywhere in the operation hides every message.
		"amount fraction":      {map[string]any{"ops": []any{up(set("amount", 1.5))}}, "ops.0: Invalid input"},
		"amount text":          {map[string]any{"ops": []any{up(set("amount", "5"))}}, "ops.0: Invalid input"},
		"arah unknown":         {map[string]any{"ops": []any{up(set("arah", "x"))}}, "ops.0: Invalid input"},
		"source unknown":       {map[string]any{"ops": []any{up(set("source", "x"))}}, "ops.0: Invalid input"},
		"title number":         {map[string]any{"ops": []any{up(set("title", 5))}}, "ops.0: Invalid input"},
		"title missing":        {map[string]any{"ops": []any{up(without("title"))}}, "ops.0: Invalid input"},
		"items text":           {map[string]any{"ops": []any{up(set("items", "x"))}}, "ops.0: Invalid input"},
		"item price fraction":  {map[string]any{"ops": []any{up(items(set("unit_price", 1.5)))}}, "ops.0: Invalid input"},
		"item total missing":   {map[string]any{"ops": []any{up(items(without("line_total")))}}, "ops.0: Invalid input"},
		"refinement then type": {map[string]any{"ops": []any{up(set("tanggal", "x"), set("title", 5))}}, "ops.0: Invalid input"},
		"delete no updated":    {map[string]any{"ops": []any{map[string]any{"op": "delete", "id": "x"}}}, "ops.0: Invalid input"},
		"delete id number":     {map[string]any{"ops": []any{map[string]any{"op": "delete", "id": 5, "updated_at": ""}}}, "ops.0: Invalid input"},
		"delete id empty":      {map[string]any{"ops": []any{deleteOp("", "")}}, "ops.0.id: Too small: expected string to have >=1 characters"},
		"delete updated":       {map[string]any{"ops": []any{deleteOp("x", "")}}, "ops.0.updated_at: Too small: expected string to have >=1 characters"},
		"second op":            {map[string]any{"ops": []any{deleteOp("x", "y"), 5}}, "ops.1: Invalid input"},
		"first bad op wins":    {map[string]any{"ops": []any{deleteOp("", "y"), 5}}, "ops.0.id: Too small: expected string to have >=1 characters"},
	} {
		t.Run(name, func(t *testing.T) {
			assertError(t, api.PostJSON("/api/sync/push", tc.body), http.StatusBadRequest, tc.want)
		})
	}
	if n, _ := model.Query[models.Transaction]().Count(client.Context()); n != 0 {
		t.Errorf("invalid bodies wrote %d rows", n)
	}
	assertError(t, api.PostBody("/api/sync/push", "application/json", []byte("{bad")), http.StatusBadRequest, ": Invalid input: expected object, received null")
	// Extra keys on operations and transactions are ignored.
	push(api, map[string]any{"op": "delete", "id": "x", "updated_at": "y", "extra": 1}, upsertOp(txBody("e", set("deleted", true), set("created_at", "1999")))).AssertOK()
}
