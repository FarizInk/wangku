package transactions_test

import (
	"context"
	"errors"
	"reflect"
	"slices"
	"testing"

	"go.laravel.com/model"

	"app/database/factories"
	"app/models"
	"app/tests"
	"app/transactions"
)

func setup(t *testing.T) (context.Context, models.User, models.User) {
	t.Helper()
	client := tests.New(t)

	return client.Context(), client.Create(factories.User), client.Create(factories.User)
}

func ptr[T any](v T) *T { return &v }

func mkTx(id string, change ...func(*transactions.Input)) transactions.Input {
	in := transactions.Input{
		ID:        id,
		Arah:      "out",
		Tanggal:   "2026-11-05",
		Amount:    25000,
		Title:     ptr("Makan siang"),
		Pihak:     ptr("Warteg Bu Siti"),
		Dompet:    ptr("Tunai"),
		Source:    "manual",
		Items:     []transactions.Item{{Nama: "nasi goreng", Qty: 1, UnitPrice: 25000, LineTotal: ptr[int64](25000)}},
		UpdatedAt: "2026-11-05T10:00:00.000Z",
	}
	for _, c := range change {
		c(&in)
	}

	return in
}

func updatedAt(s string) func(*transactions.Input) {
	return func(in *transactions.Input) { in.UpdatedAt = s }
}

func upsert(t *testing.T, ctx context.Context, userID string, in transactions.Input) transactions.Result {
	t.Helper()
	res, err := transactions.Upsert(ctx, userID, in)
	if err != nil {
		t.Fatal(err)
	}

	return res
}

func softDelete(t *testing.T, ctx context.Context, userID, id, at string) transactions.Result {
	t.Helper()
	res, err := transactions.SoftDelete(ctx, userID, id, at)
	if err != nil {
		t.Fatal(err)
	}

	return res
}

func get(t *testing.T, ctx context.Context, userID, id string) *transactions.JSON {
	t.Helper()
	tx, err := transactions.Get(ctx, userID, id)
	if err != nil {
		t.Fatal(err)
	}

	return tx
}

func ids(txs []transactions.JSON) []string {
	out := []string{}
	for _, tx := range txs {
		out = append(out, tx.ID)
	}

	return out
}

func TestUpsertInsertThenGetReadsEveryFieldAndItems(t *testing.T) {
	ctx, u1, _ := setup(t)

	if res := upsert(t, ctx, u1.ID, mkTx("tx-1")); res != transactions.Applied {
		t.Fatalf("result = %q", res)
	}
	want := &transactions.JSON{
		ID: "tx-1", Arah: "out", Tanggal: "2026-11-05", Amount: 25000,
		Title: ptr("Makan siang"), Pihak: ptr("Warteg Bu Siti"), Dompet: ptr("Tunai"),
		Source: "manual", Deleted: false,
		CreatedAt: "2026-11-05T10:00:00.000Z", UpdatedAt: "2026-11-05T10:00:00.000Z",
		Items: []transactions.Item{{Nama: "nasi goreng", Qty: 1, UnitPrice: 25000, LineTotal: ptr[int64](25000)}},
	}
	if got := get(t, ctx, u1.ID, "tx-1"); !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

func TestUpsertUpdateReplacesItems(t *testing.T) {
	ctx, u1, _ := setup(t)
	upsert(t, ctx, u1.ID, mkTx("tx-2"))

	res := upsert(t, ctx, u1.ID, mkTx("tx-2", updatedAt("2026-11-05T11:00:00.000Z"), func(in *transactions.Input) {
		in.Amount = 30000
		in.Items = []transactions.Item{
			{Nama: "es teh", Qty: 2, UnitPrice: 5000, LineTotal: ptr[int64](10000)},
			{Nama: "nasi padang", Qty: 1, UnitPrice: 20000, LineTotal: ptr[int64](20000)},
		}
	}))
	if res != transactions.Applied {
		t.Fatalf("result = %q", res)
	}
	tx := get(t, ctx, u1.ID, "tx-2")
	if tx.Amount != 30000 || len(tx.Items) != 2 || tx.Items[0].Nama != "es teh" || tx.Items[1].Nama != "nasi padang" {
		t.Errorf("tx = %+v", tx)
	}
	// created_at keeps the first write; updated_at follows the winner.
	if tx.CreatedAt != "2026-11-05T10:00:00.000Z" || tx.UpdatedAt != "2026-11-05T11:00:00.000Z" {
		t.Errorf("stamps = %s / %s", tx.CreatedAt, tx.UpdatedAt)
	}
	if n, err := model.Query[models.Item]().Count(ctx); err != nil || n != 2 {
		t.Errorf("items rows = %d, %v", n, err)
	}
}

func TestUpsertOlderUpdatedAtIsStale(t *testing.T) {
	ctx, u1, _ := setup(t)
	upsert(t, ctx, u1.ID, mkTx("tx-3", updatedAt("2026-11-05T12:00:00.000Z"), func(in *transactions.Input) { in.Amount = 50000 }))

	res := upsert(t, ctx, u1.ID, mkTx("tx-3", updatedAt("2026-11-05T09:00:00.000Z"), func(in *transactions.Input) {
		in.Amount = 10
		in.Items = nil
	}))
	if res != transactions.Stale {
		t.Errorf("result = %q", res)
	}
	if tx := get(t, ctx, u1.ID, "tx-3"); tx.Amount != 50000 || len(tx.Items) != 1 {
		t.Errorf("stale write changed the row: %+v", tx)
	}
}

func TestUpsertSameUpdatedAtIsStale(t *testing.T) {
	ctx, u1, _ := setup(t)
	upsert(t, ctx, u1.ID, mkTx("tx-3b", updatedAt("2026-11-05T12:00:00.000Z")))

	res := upsert(t, ctx, u1.ID, mkTx("tx-3b", updatedAt("2026-11-05T12:00:00.000Z"), func(in *transactions.Input) { in.Amount = 99 }))
	if res != transactions.Stale {
		t.Errorf("result = %q", res)
	}
}

func TestOtherUsersTransactionIsInvisible(t *testing.T) {
	ctx, u1, u2 := setup(t)
	upsert(t, ctx, u1.ID, mkTx("tx-4"))

	if tx := get(t, ctx, u2.ID, "tx-4"); tx != nil {
		t.Errorf("u2 sees %+v", tx)
	}
	list, err := transactions.ListByMonth(ctx, u2.ID, "2026-11")
	if err != nil || len(list) != 0 {
		t.Errorf("u2 list = %+v, %v", list, err)
	}
}

func TestSoftDeleteKeepsTombstoneOutOfListAndSummary(t *testing.T) {
	ctx, u1, _ := setup(t)
	upsert(t, ctx, u1.ID, mkTx("tx-5"))

	if res := softDelete(t, ctx, u1.ID, "tx-5", "2026-11-06T08:00:00.000Z"); res != transactions.Applied {
		t.Fatalf("result = %q", res)
	}
	tx := get(t, ctx, u1.ID, "tx-5")
	if tx == nil || !tx.Deleted || tx.UpdatedAt != "2026-11-06T08:00:00.000Z" {
		t.Errorf("tombstone = %+v", tx)
	}
	if list, err := transactions.ListByMonth(ctx, u1.ID, "2026-11"); err != nil || len(list) != 0 {
		t.Errorf("list = %+v, %v", list, err)
	}
	if sum, err := transactions.MonthSummary(ctx, u1.ID, "2026-11"); err != nil || sum != (transactions.Summary{}) {
		t.Errorf("summary = %+v, %v", sum, err)
	}
}

func TestSoftDeleteOlderIsStale(t *testing.T) {
	ctx, u1, _ := setup(t)
	upsert(t, ctx, u1.ID, mkTx("tx-5b", updatedAt("2026-11-06T10:00:00.000Z")))

	if res := softDelete(t, ctx, u1.ID, "tx-5b", "2026-11-06T09:00:00.000Z"); res != transactions.Stale {
		t.Errorf("result = %q", res)
	}
	if get(t, ctx, u1.ID, "tx-5b").Deleted {
		t.Error("stale delete applied")
	}
}

func TestSoftDeleteOtherUsersTransactionIsStale(t *testing.T) {
	ctx, u1, u2 := setup(t)
	upsert(t, ctx, u1.ID, mkTx("tx-5c"))

	if res := softDelete(t, ctx, u2.ID, "tx-5c", "2026-11-07T00:00:00.000Z"); res != transactions.Stale {
		t.Errorf("result = %q", res)
	}
	if get(t, ctx, u1.ID, "tx-5c").Deleted {
		t.Error("another user deleted the transaction")
	}
	if res := softDelete(t, ctx, u1.ID, "missing", "2026-11-07T00:00:00.000Z"); res != transactions.Stale {
		t.Errorf("unknown id: result = %q", res)
	}
}

func TestChangedSinceIncludesTombstonesInUpdatedAtOrder(t *testing.T) {
	ctx, u1, u2 := setup(t)
	upsert(t, ctx, u1.ID, mkTx("tx-6", updatedAt("2026-11-06T10:00:00.000Z")))
	upsert(t, ctx, u1.ID, mkTx("tx-7", updatedAt("2026-11-07T10:00:00.000Z")))
	upsert(t, ctx, u1.ID, mkTx("tx-8", updatedAt("2026-11-09T10:00:00.000Z")))
	upsert(t, ctx, u2.ID, mkTx("tx-9", updatedAt("2026-11-09T10:00:00.000Z")))
	softDelete(t, ctx, u1.ID, "tx-6", "2026-11-08T10:00:00.000Z")

	changed, err := transactions.ChangedSince(ctx, u1.ID, "2026-11-07T10:00:00.000Z", 0)
	if err != nil {
		t.Fatal(err)
	}
	if got := ids(changed); !slices.Equal(got, []string{"tx-6", "tx-8"}) {
		t.Fatalf("changed = %v", got)
	}
	if !changed[0].Deleted || len(changed[1].Items) != 1 {
		t.Errorf("changed = %+v", changed)
	}

	limited, err := transactions.ChangedSince(ctx, u1.ID, "", 2)
	if err != nil || !slices.Equal(ids(limited), []string{"tx-7", "tx-6"}) {
		t.Errorf("limited = %v, %v", ids(limited), err)
	}
}

func TestListByMonthFiltersAndSortsNewestFirst(t *testing.T) {
	ctx, u1, _ := setup(t)
	upsert(t, ctx, u1.ID, mkTx("tx-a", updatedAt("2026-11-01T05:00:00.000Z"), func(in *transactions.Input) { in.Tanggal = "2026-11-01" }))
	upsert(t, ctx, u1.ID, mkTx("tx-b", updatedAt("2026-11-30T05:00:00.000Z"), func(in *transactions.Input) { in.Tanggal = "2026-11-30" }))
	upsert(t, ctx, u1.ID, mkTx("tx-c", updatedAt("2026-12-31T05:00:00.000Z"), func(in *transactions.Input) { in.Tanggal = "2026-12-31" }))
	// Same day: the later created_at comes first.
	upsert(t, ctx, u1.ID, mkTx("tx-d", updatedAt("2026-11-30T09:00:00.000Z"), func(in *transactions.Input) { in.Tanggal = "2026-11-30" }))

	nov, err := transactions.ListByMonth(ctx, u1.ID, "2026-11")
	if err != nil || !slices.Equal(ids(nov), []string{"tx-d", "tx-b", "tx-a"}) {
		t.Errorf("nov = %v, %v", ids(nov), err)
	}
	dec, err := transactions.ListByMonth(ctx, u1.ID, "2026-12")
	if err != nil || !slices.Equal(ids(dec), []string{"tx-c"}) {
		t.Errorf("dec = %v, %v", ids(dec), err)
	}
	if len(nov[0].Items) != 1 {
		t.Errorf("items not loaded: %+v", nov[0])
	}
}

func TestMonthSummaryExcludesDeleted(t *testing.T) {
	ctx, u1, u2 := setup(t)
	upsert(t, ctx, u1.ID, mkTx("tx-o1", updatedAt("2026-11-01T05:00:00.000Z"), func(in *transactions.Input) { in.Amount = 50000 }))
	upsert(t, ctx, u1.ID, mkTx("tx-o2", updatedAt("2026-11-02T05:00:00.000Z"), func(in *transactions.Input) { in.Amount = 25000 }))
	upsert(t, ctx, u1.ID, mkTx("tx-i1", updatedAt("2026-11-03T05:00:00.000Z"), func(in *transactions.Input) {
		in.Arah = "in"
		in.Amount = 5000000
	}))
	upsert(t, ctx, u1.ID, mkTx("tx-o3", updatedAt("2026-11-04T05:00:00.000Z"), func(in *transactions.Input) { in.Amount = 99000 }))
	upsert(t, ctx, u2.ID, mkTx("tx-o4", updatedAt("2026-11-04T05:00:00.000Z"), func(in *transactions.Input) { in.Amount = 1 }))
	softDelete(t, ctx, u1.ID, "tx-o3", "2026-11-05T05:00:00.000Z")

	sum, err := transactions.MonthSummary(ctx, u1.ID, "2026-11")
	if err != nil || sum != (transactions.Summary{Keluar: 75000, Masuk: 5000000}) {
		t.Errorf("summary = %+v, %v", sum, err)
	}
}

func TestListDompetDistinctOwnNotDeleted(t *testing.T) {
	ctx, u1, u2 := setup(t)
	dompet := func(id, d, at string) transactions.Input {
		return mkTx(id, updatedAt(at), func(in *transactions.Input) { in.Dompet = &d })
	}
	upsert(t, ctx, u1.ID, dompet("tx-d1", "Tunai", "2026-11-01T05:00:00.000Z"))
	upsert(t, ctx, u1.ID, dompet("tx-d2", "GoPay", "2026-11-02T05:00:00.000Z"))
	upsert(t, ctx, u1.ID, dompet("tx-d3", "Tunai", "2026-11-03T05:00:00.000Z"))
	upsert(t, ctx, u2.ID, dompet("tx-d4", "BCA", "2026-11-04T05:00:00.000Z"))
	upsert(t, ctx, u1.ID, dompet("tx-d5", "DANA", "2026-11-05T05:00:00.000Z"))
	upsert(t, ctx, u1.ID, mkTx("tx-d6", updatedAt("2026-11-05T05:00:00.000Z"), func(in *transactions.Input) { in.Dompet = nil }))
	softDelete(t, ctx, u1.ID, "tx-d5", "2026-11-06T05:00:00.000Z")

	got, err := transactions.ListDompet(ctx, u1.ID)
	if err != nil || !slices.Equal(got, []string{"GoPay", "Tunai"}) {
		t.Errorf("dompet = %v, %v", got, err)
	}
	none, err := transactions.ListDompet(ctx, "nobody")
	if err != nil || none == nil || len(none) != 0 {
		t.Errorf("no dompet = %#v, %v", none, err)
	}
}

func TestUpsertNewerThanTombstoneResurrects(t *testing.T) {
	ctx, u1, _ := setup(t)
	upsert(t, ctx, u1.ID, mkTx("r1", updatedAt("2026-11-05T10:00:00.000Z")))
	softDelete(t, ctx, u1.ID, "r1", "2026-11-06T10:00:00.000Z")
	if !get(t, ctx, u1.ID, "r1").Deleted {
		t.Fatal("not deleted")
	}

	res := upsert(t, ctx, u1.ID, mkTx("r1", updatedAt("2026-11-07T10:00:00.000Z"), func(in *transactions.Input) { in.Amount = 99000 }))
	if res != transactions.Applied {
		t.Fatalf("result = %q", res)
	}
	if tx := get(t, ctx, u1.ID, "r1"); tx.Deleted || tx.Amount != 99000 {
		t.Errorf("after = %+v", tx)
	}
}

func TestUpsertRejectsAnotherUsersCategory(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	sari, budi := client.Create(factories.User), client.Create(factories.User)
	sariCategory := client.Create(factories.Category, func(c *models.Category) { c.UserID = &sari.ID })
	global := client.Create(factories.Category)

	_, err := transactions.Upsert(ctx, budi.ID, mkTx("k1", func(in *transactions.Input) { in.KategoriID = &sariCategory.ID }))
	if !errors.Is(err, transactions.ErrInvalidCategory) || err.Error() != "invalid category" {
		t.Errorf("err = %v", err)
	}
	if res, err := transactions.Upsert(ctx, budi.ID, mkTx("k2", func(in *transactions.Input) { in.KategoriID = &global.ID })); err != nil || res != transactions.Applied {
		t.Errorf("global category: %q, %v", res, err)
	}
	if res, err := transactions.Upsert(ctx, sari.ID, mkTx("k3", func(in *transactions.Input) { in.KategoriID = &sariCategory.ID })); err != nil || res != transactions.Applied {
		t.Errorf("own category: %q, %v", res, err)
	}
}

func TestUpsertClaimsOwnPhotoRejectsOthers(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	budi, sari := client.Create(factories.User), client.Create(factories.User)
	photo := models.Photo{UserID: budi.ID, Filename: "a.jpg"}
	if err := model.Create(ctx, &photo); err != nil {
		t.Fatal(err)
	}

	_, err := transactions.Upsert(ctx, sari.ID, mkTx("p1", func(in *transactions.Input) { in.Photo = &photo.ID }))
	if !errors.Is(err, transactions.ErrInvalidPhoto) || err.Error() != "invalid photo" {
		t.Errorf("other user's photo: err = %v", err)
	}
	_, err = transactions.Upsert(ctx, budi.ID, mkTx("p2", func(in *transactions.Input) { in.Photo = ptr("unknown") }))
	if !errors.Is(err, transactions.ErrInvalidPhoto) {
		t.Errorf("unknown photo: err = %v", err)
	}
	if n, _ := model.Query[models.Transaction]().Count(ctx); n != 0 {
		t.Errorf("rejected upserts wrote %d rows", n)
	}

	if res, err := transactions.Upsert(ctx, budi.ID, mkTx("p3", func(in *transactions.Input) { in.Photo = &photo.ID })); err != nil || res != transactions.Applied {
		t.Fatalf("own photo: %q, %v", res, err)
	}
	if err := model.Refresh(ctx, &photo); err != nil || photo.Temp {
		t.Errorf("photo still temp: %+v, %v", photo, err)
	}
}

// A stale write changes nothing, so it does not claim its photo either: the
// photo stays temp and the sweep may still remove it.
func TestStaleUpsertLeavesItsPhotoTemp(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	budi := client.Create(factories.User)
	upsert(t, ctx, budi.ID, mkTx("p4", updatedAt("2026-11-05T12:00:00.000Z")))
	photo := models.Photo{UserID: budi.ID, Filename: "b.jpg", Temp: true}
	if err := model.Create(ctx, &photo); err != nil {
		t.Fatal(err)
	}

	res := upsert(t, ctx, budi.ID, mkTx("p4", updatedAt("2026-11-05T09:00:00.000Z"), func(in *transactions.Input) { in.Photo = &photo.ID }))
	if res != transactions.Stale {
		t.Fatalf("result = %q", res)
	}
	if err := model.Refresh(ctx, &photo); err != nil || !photo.Temp {
		t.Errorf("stale write claimed the photo: %+v, %v", photo, err)
	}
}

func TestUpsertIDOfAnotherUsersTransactionIsRejected(t *testing.T) {
	ctx, u1, u2 := setup(t)
	upsert(t, ctx, u1.ID, mkTx("shared"))

	_, err := transactions.Upsert(ctx, u2.ID, mkTx("shared", updatedAt("2026-12-01T00:00:00.000Z")))
	if !errors.Is(err, transactions.ErrIDTaken) {
		t.Errorf("err = %v", err)
	}
	if tx := get(t, ctx, u1.ID, "shared"); tx.UpdatedAt != "2026-11-05T10:00:00.000Z" {
		t.Errorf("owner's row changed: %+v", tx)
	}
}

// A retried push can insert the same new id twice at once: the loser's insert
// hits the unique key after its lookup found nothing. Simulated by a lookup
// that misses a row that is already there.
func TestUpsertRacedByOwnInsertComparesAgainstTheWinner(t *testing.T) {
	for name, tc := range map[string]struct {
		winner string
		want   transactions.Result
		amount int64
	}{
		"loser is newer": {"2026-11-05T09:00:00.000Z", transactions.Applied, 777},
		"loser is older": {"2026-11-05T11:00:00.000Z", transactions.Stale, 25000},
		"same stamp":     {"2026-11-05T10:00:00.000Z", transactions.Stale, 25000},
	} {
		t.Run(name, func(t *testing.T) {
			ctx, u1, _ := setup(t)
			upsert(t, ctx, u1.ID, mkTx("race", updatedAt(tc.winner)))

			transactions.MissNextLookup()
			res, err := transactions.Upsert(ctx, u1.ID, mkTx("race", func(in *transactions.Input) { in.Amount = 777 }))
			if err != nil || res != tc.want {
				t.Fatalf("result = %q, %v; want %q", res, err, tc.want)
			}
			if got := get(t, ctx, u1.ID, "race"); got.Amount != tc.amount {
				t.Errorf("amount = %d, want %d", got.Amount, tc.amount)
			}
		})
	}
}

func TestUpsertRacedByAnotherUsersInsertIsIDTaken(t *testing.T) {
	ctx, u1, u2 := setup(t)
	upsert(t, ctx, u2.ID, mkTx("race"))

	transactions.MissNextLookup()
	_, err := transactions.Upsert(ctx, u1.ID, mkTx("race", updatedAt("2026-11-06T10:00:00.000Z")))
	if !errors.Is(err, transactions.ErrIDTaken) {
		t.Errorf("err = %v", err)
	}
}

func TestTotalsByCategoryOfAMonth(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	budi, sari := client.Create(factories.User), client.Create(factories.User)
	food := client.Create(factories.Category, func(c *models.Category) { c.Nama, c.Arah = "Food", "out" })
	transport := client.Create(factories.Category, func(c *models.Category) { c.Nama, c.Arah = "Transport", "out" })
	salary := client.Create(factories.Category, func(c *models.Category) { c.Nama, c.Arah = "Salary", "in" })
	tx := func(id, arah string, amount int64, kategori *string, tanggal string) transactions.Input {
		return mkTx(id, func(in *transactions.Input) {
			in.Arah, in.Amount, in.KategoriID, in.Tanggal = arah, amount, kategori, tanggal
		})
	}
	upsert(t, ctx, budi.ID, tx("c1", "out", 25000, &food.ID, "2026-11-01"))
	upsert(t, ctx, budi.ID, tx("c2", "out", 15000, &food.ID, "2026-11-02"))
	upsert(t, ctx, budi.ID, tx("c3", "out", 48000, &transport.ID, "2026-11-03"))
	upsert(t, ctx, budi.ID, tx("c4", "out", 3000, nil, "2026-11-03"))
	upsert(t, ctx, budi.ID, tx("c5", "out", 2000, nil, "2026-11-04"))
	upsert(t, ctx, budi.ID, tx("c6", "in", 5000000, &salary.ID, "2026-11-01"))
	upsert(t, ctx, budi.ID, tx("c7", "out", 99000, &food.ID, "2026-10-31"))
	upsert(t, ctx, budi.ID, tx("c8", "out", 77000, &food.ID, "2026-11-05"))
	softDelete(t, ctx, budi.ID, "c8", "2026-11-06T00:00:00.000Z")
	upsert(t, ctx, sari.ID, tx("c9", "out", 1, &food.ID, "2026-11-05"))

	out, err := transactions.TotalsByCategory(ctx, budi.ID, "2026-11", "out")
	want := []transactions.CategoryTotal{{KategoriID: transport.ID, Nama: "Transport", Jumlah: 48000}, {KategoriID: food.ID, Nama: "Food", Jumlah: 40000}, {Nama: "Uncategorized", Jumlah: 5000}}
	if err != nil || !reflect.DeepEqual(out, want) {
		t.Errorf("out = %+v, %v; want %+v", out, err, want)
	}
	in, err := transactions.TotalsByCategory(ctx, budi.ID, "2026-11", "in")
	if err != nil || !reflect.DeepEqual(in, []transactions.CategoryTotal{{KategoriID: salary.ID, Nama: "Salary", Jumlah: 5000000}}) {
		t.Errorf("in = %+v, %v", in, err)
	}
	none, err := transactions.TotalsByCategory(ctx, budi.ID, "2026-12", "out")
	if err != nil || none == nil || len(none) != 0 {
		t.Errorf("empty month = %#v, %v; want an empty list", none, err)
	}
}

func TestStatementOrdersOldestFirstWithRunningBalance(t *testing.T) {
	ctx, budi, _ := setup(t)
	mk := func(id, arah, day string, amount int64) {
		upsert(t, ctx, budi.ID, mkTx(id, func(in *transactions.Input) { in.Arah, in.Tanggal, in.Amount = arah, day, amount }))
	}
	mk("s4", "in", "2026-12-15", 8500000)
	mk("s2", "out", "2026-12-05", 210000)
	mk("s1", "in", "2026-12-03", 750000)
	mk("s3", "out", "2026-12-14", 450000)

	page, err := transactions.Statement(ctx, budi.ID, "2026-12")
	if err != nil {
		t.Fatal(err)
	}
	var got []int64
	for _, e := range page.Entries {
		got = append(got, e.Balance)
	}
	if !slices.Equal(got, []int64{750000, 540000, 90000, 8590000}) {
		t.Fatalf("balances = %v", got)
	}
	if page.Out != 660000 || page.In != 9250000 || page.Net != 8590000 {
		t.Fatalf("totals = %+v", page)
	}
	if e := page.Entries[0]; e.ID != "s1" || e.Arah != "in" || e.Amount != 750000 || e.Pihak != "Warteg Bu Siti" || e.Dompet != "Tunai" {
		t.Fatalf("first entry = %+v", e)
	}
}

func TestStatementTiesOnTheSameDayFollowCreatedAt(t *testing.T) {
	ctx, budi, _ := setup(t)
	same := func(in *transactions.Input) { in.Tanggal = "2026-12-05" }
	upsert(t, ctx, budi.ID, mkTx("late", same, updatedAt("2026-12-05T10:00:00.200Z")))
	upsert(t, ctx, budi.ID, mkTx("early", same, updatedAt("2026-12-05T10:00:00.100Z")))

	page, err := transactions.Statement(ctx, budi.ID, "2026-12")
	if err != nil || len(page.Entries) != 2 || page.Entries[0].ID != "early" || page.Entries[1].ID != "late" {
		t.Fatalf("page = %+v, err = %v", page, err)
	}
}

func TestStatementSkipsDeletedAndOtherMonthsAndUsers(t *testing.T) {
	ctx, budi, sari := setup(t)
	upsert(t, ctx, budi.ID, mkTx("keep", func(in *transactions.Input) { in.Tanggal = "2026-12-02" }))
	upsert(t, ctx, budi.ID, mkTx("gone", func(in *transactions.Input) { in.Tanggal = "2026-12-03" }))
	softDelete(t, ctx, budi.ID, "gone", "2026-12-04T00:00:00.000Z")
	upsert(t, ctx, budi.ID, mkTx("nov", func(in *transactions.Input) { in.Tanggal = "2026-11-30" }))
	upsert(t, ctx, sari.ID, mkTx("other", func(in *transactions.Input) { in.Tanggal = "2026-12-02" }))

	page, err := transactions.Statement(ctx, budi.ID, "2026-12")
	if err != nil || len(page.Entries) != 1 || page.Entries[0].ID != "keep" {
		t.Fatalf("page = %+v, err = %v", page, err)
	}
}

func TestStatementTitleFallsBackToPartyThenCategoryThenUntitled(t *testing.T) {
	client := tests.New(t)
	ctx, budi := client.Context(), client.Create(factories.User)
	food := client.Create(factories.Category, func(c *models.Category) { c.Nama, c.Arah = "Food", "out" })
	upsert(t, ctx, budi.ID, mkTx("a", func(in *transactions.Input) {
		in.Tanggal, in.Title, in.Pihak, in.KategoriID = "2026-12-01", nil, nil, &food.ID
	}))
	upsert(t, ctx, budi.ID, mkTx("b", func(in *transactions.Input) { in.Tanggal, in.Title, in.Pihak = "2026-12-02", nil, nil }))
	upsert(t, ctx, budi.ID, mkTx("c", func(in *transactions.Input) { in.Tanggal, in.Title = "2026-12-03", ptr("Lunch") }))
	upsert(t, ctx, budi.ID, mkTx("d", func(in *transactions.Input) {
		in.Tanggal, in.Title, in.Pihak, in.KategoriID = "2026-12-04", nil, ptr("Warteg"), &food.ID
	}))

	page, err := transactions.Statement(ctx, budi.ID, "2026-12")
	if err != nil || len(page.Entries) != 4 {
		t.Fatalf("page = %+v, err = %v", page, err)
	}
	if page.Entries[0].Title != "Food" || page.Entries[1].Title != "Untitled" || page.Entries[2].Title != "Lunch" || page.Entries[3].Title != "Warteg" {
		t.Fatalf("titles = %+v", page.Entries)
	}
}

func TestStatementOfAnEmptyMonth(t *testing.T) {
	ctx, budi, _ := setup(t)
	page, err := transactions.Statement(ctx, budi.ID, "2026-12")
	if err != nil || page.Entries == nil || len(page.Entries) != 0 || page.Out != 0 || page.In != 0 || page.Net != 0 {
		t.Fatalf("page = %+v, err = %v", page, err)
	}
}
