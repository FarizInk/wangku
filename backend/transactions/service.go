// Package transactions keeps users' money movements: last-write-wins upserts
// and soft deletes for the offline-first Android client, and the month lists
// and totals the API and web pages show.
package transactions

import (
	"context"
	"errors"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Item is a receipt line, as clients send it and as the API returns it.
type Item struct {
	Nama      string  `json:"nama"`
	Qty       float64 `json:"qty"`
	UnitPrice int64   `json:"unit_price"`
	LineTotal *int64  `json:"line_total"`
}

// Input is a client's transaction. ID and UpdatedAt come from the client.
type Input struct {
	ID         string
	Arah       string
	Tanggal    string
	Amount     int64
	Title      *string
	KategoriID *string
	Pihak      *string
	Dompet     *string
	Catatan    *string
	Photo      *string
	Source     string
	Items      []Item
	UpdatedAt  string
}

// JSON is a transaction as the API returns it: the Bun backend's object,
// key for key and in the same order.
type JSON struct {
	ID         string  `json:"id"`
	Arah       string  `json:"arah"`
	Tanggal    string  `json:"tanggal"`
	Amount     int64   `json:"amount"`
	Title      *string `json:"title"`
	KategoriID *string `json:"kategori_id"`
	Pihak      *string `json:"pihak"`
	Dompet     *string `json:"dompet"`
	Catatan    *string `json:"catatan"`
	Photo      *string `json:"photo"`
	Source     string  `json:"source"`
	Deleted    bool    `json:"deleted"`
	CreatedAt  string  `json:"created_at"`
	UpdatedAt  string  `json:"updated_at"`
	Items      []Item  `json:"items"`
}

// Summary is a month's totals.
type Summary struct {
	Keluar int64 `json:"keluar"`
	Masuk  int64 `json:"masuk"`
}

// Result says whether a write won last-write-wins.
type Result string

const (
	Applied Result = "applied"
	Stale   Result = "stale"
)

// RejectedError is a write refused because of what the client sent.
type RejectedError struct{ msg string }

func (e *RejectedError) Error() string { return e.msg }

var (
	ErrInvalidPhoto    = &RejectedError{"invalid photo"}
	ErrInvalidCategory = &RejectedError{"invalid category"}
	// ErrIDTaken: the id belongs to another user's transaction. The message
	// is the SQLite error Bun passed through.
	ErrIDTaken = &RejectedError{"UNIQUE constraint failed: transactions.id"}
)

func owned(userID string) *model.Builder[models.Transaction] {
	return model.Query[models.Transaction]().WhereEq("user_id", userID)
}

// Upsert stores in for the user unless the stored row is as new or newer
// (stored updated_at >= in.UpdatedAt, compared as strings: the server wins
// a tie). A winning write revives a deleted row, so an edit newer than a
// delete isn't lost, and replaces the items. A photo must be the user's own
// and is claimed by a write that applies; a category must be global or the
// user's own.
//
// Two requests inserting the same new id for the same user (the APK retrying
// a push) race: the loser's insert hits the unique key. Its transaction is
// rolled back and run once more, now finding the winner's row to compare
// against; only an id that is still taken then belongs to someone else.
func Upsert(ctx context.Context, userID string, in Input) (Result, error) {
	result, err := upsert(ctx, userID, in)
	if errors.Is(err, errInsertRaced) {
		result, err = upsert(ctx, userID, in)
	}
	if errors.Is(err, errInsertRaced) {
		return "", ErrIDTaken
	}

	return result, err
}

// errInsertRaced: the insert hit the id's unique key, so a row appeared
// since it was looked up.
var errInsertRaced = errors.New("transactions: insert raced")

// findStored looks up the user's row; a variable so tests can make it miss a
// row that appears between the lookup and the insert.
var findStored = func(ctx context.Context, userID, id string) (models.Transaction, error) {
	return owned(userID).WhereEq("id", id).First(ctx)
}

func upsert(ctx context.Context, userID string, in Input) (Result, error) {
	return db.TransactionValue(ctx, func(ctx context.Context) (Result, error) {
		ownPhoto := func() *model.Builder[models.Photo] {
			return model.Query[models.Photo]().WhereEq("id", *in.Photo).WhereEq("user_id", userID)
		}
		if in.Photo != nil {
			owned, err := ownPhoto().Exists(ctx)
			if err != nil {
				return "", err
			}
			if !owned {
				return "", ErrInvalidPhoto
			}
		}
		if in.KategoriID != nil {
			ok, err := model.Query[models.Category]().WhereEq("id", *in.KategoriID).
				WhereGroup(func(q *model.Builder[models.Category]) *model.Builder[models.Category] {
					return q.WhereNull("user_id").OrWhereEq("user_id", userID)
				}).Exists(ctx)
			if err != nil {
				return "", err
			}
			if !ok {
				return "", ErrInvalidCategory
			}
		}

		stored, err := findStored(ctx, userID, in.ID)
		switch {
		case db.IsNotFound(err):
			err = insert(ctx, userID, in)
		case err != nil:
			return "", err
		case stored.UpdatedAt >= in.UpdatedAt:
			return Stale, nil
		default:
			err = update(ctx, userID, in)
		}
		if err != nil {
			return "", err
		}
		// Claimed only by a write that applies: a stale one leaves it temp.
		if in.Photo != nil {
			if _, err := ownPhoto().Update(ctx, db.Values{"temp": false}); err != nil {
				return "", err
			}
		}

		return Applied, replaceItems(ctx, in)
	})
}

func insert(ctx context.Context, userID string, in Input) error {
	err := model.Create(ctx, &models.Transaction{
		ID: in.ID, UserID: userID, Arah: in.Arah, Tanggal: in.Tanggal, Amount: in.Amount,
		Title: in.Title, KategoriID: in.KategoriID, Pihak: in.Pihak, Dompet: in.Dompet, Catatan: in.Catatan,
		Photo: in.Photo, Source: in.Source, CreatedAt: in.UpdatedAt, UpdatedAt: in.UpdatedAt,
	})
	if db.IsUniqueViolation(err) {
		return errInsertRaced
	}

	return err
}

func update(ctx context.Context, userID string, in Input) error {
	_, err := owned(userID).WhereEq("id", in.ID).Update(ctx, db.Values{
		"arah": in.Arah, "tanggal": in.Tanggal, "amount": in.Amount, "title": in.Title,
		"kategori_id": in.KategoriID, "pihak": in.Pihak, "dompet": in.Dompet, "catatan": in.Catatan,
		"photo": in.Photo, "source": in.Source, "deleted": false, "updated_at": in.UpdatedAt,
	})

	return err
}

func replaceItems(ctx context.Context, in Input) error {
	if _, err := model.Query[models.Item]().WhereEq("transaction_id", in.ID).Delete(ctx); err != nil {
		return err
	}
	if len(in.Items) == 0 {
		return nil
	}
	rows := make([]models.Item, len(in.Items))
	for i, it := range in.Items {
		rows[i] = models.Item{TransactionID: in.ID, Nama: it.Nama, Qty: it.Qty, UnitPrice: it.UnitPrice, LineTotal: it.LineTotal, Sort: int64(i)}
	}

	return model.CreateMany(ctx, rows)
}

// SoftDelete marks the user's transaction deleted, keeping it as a tombstone
// for sync. An older updatedAt, or another user's or an unknown id, is stale.
func SoftDelete(ctx context.Context, userID, id, updatedAt string) (Result, error) {
	n, err := owned(userID).WhereEq("id", id).WhereLt("updated_at", updatedAt).
		Update(ctx, db.Values{"deleted": true, "updated_at": updatedAt})
	if err != nil || n == 0 {
		return Stale, err
	}

	return Applied, nil
}

// Get returns the user's transaction, deleted or not; nil when there is none.
func Get(ctx context.Context, userID, id string) (*JSON, error) {
	txs, err := list(ctx, owned(userID).WhereEq("id", id))
	if err != nil || len(txs) == 0 {
		return nil, err
	}

	return &txs[0], nil
}

func inMonth(userID, month string) *model.Builder[models.Transaction] {
	return owned(userID).WhereEq("deleted", false).Where("tanggal", "like", month+"%")
}

// ListByMonth returns the user's live transactions of month (YYYY-MM),
// newest first.
func ListByMonth(ctx context.Context, userID, month string) ([]JSON, error) {
	return list(ctx, inMonth(userID, month).OrderByDesc("tanggal").OrderByDesc("created_at"))
}

// MonthSummary totals the user's live spending and income of month.
func MonthSummary(ctx context.Context, userID, month string) (Summary, error) {
	keluar, err := inMonth(userID, month).WhereEq("arah", "out").Sum[int64](ctx, "amount")
	if err != nil {
		return Summary{}, err
	}
	masuk, err := inMonth(userID, month).WhereEq("arah", "in").Sum[int64](ctx, "amount")

	return Summary{Keluar: keluar, Masuk: masuk}, err
}

// StatementEntry is one line of a month statement, with the balance after it.
type StatementEntry struct {
	ID, Tanggal, Title, Pihak, Dompet, Arah string
	// KategoriID and Kategori are empty for a line without a category.
	KategoriID, Kategori string
	Amount, Balance      int64
}

// StatementPage is a month statement, oldest first, with the month's totals.
type StatementPage struct {
	Entries      []StatementEntry
	Out, In, Net int64
}

// Statement lists the user's live transactions of month (YYYY-MM) oldest
// first, each with the running balance (income adds, spending subtracts)
// starting from zero at the month's first line. A line without a title takes
// its party, else its category's name, else "Untitled".
func Statement(ctx context.Context, userID, month string) (StatementPage, error) {
	rows, err := inMonth(userID, month).OrderBy("tanggal").OrderBy("created_at").Get(ctx)
	if err != nil {
		return StatementPage{}, err
	}

	var ids []string
	for _, row := range rows {
		if row.KategoriID != nil {
			ids = append(ids, *row.KategoriID)
		}
	}
	names := map[string]string{}
	if len(ids) > 0 {
		cats, err := model.Query[models.Category]().WhereIn("id", ids).Get(ctx)
		if err != nil {
			return StatementPage{}, err
		}
		for _, c := range cats {
			names[c.ID] = c.Nama
		}
	}

	str := func(s *string) string {
		if s == nil {
			return ""
		}

		return *s
	}
	page := StatementPage{Entries: make([]StatementEntry, 0, len(rows))}
	for _, row := range rows {
		kategoriID := str(row.KategoriID)
		title := str(row.Title)
		if title == "" {
			title = str(row.Pihak)
		}
		if title == "" {
			title = names[kategoriID]
		}
		if title == "" {
			title = "Untitled"
		}
		if row.Arah == "in" {
			page.In += row.Amount
			page.Net += row.Amount
		} else {
			page.Out += row.Amount
			page.Net -= row.Amount
		}
		page.Entries = append(page.Entries, StatementEntry{
			ID: row.ID, Tanggal: row.Tanggal, Title: title, Pihak: str(row.Pihak), Dompet: str(row.Dompet),
			Arah: row.Arah, KategoriID: kategoriID, Kategori: names[kategoriID], Amount: row.Amount, Balance: page.Net,
		})
	}

	return page, nil
}

// CategoryTotal is what a month moved through one category; transactions
// without one total as "Uncategorized", with an empty KategoriID.
type CategoryTotal struct {
	KategoriID string
	Nama       string
	Jumlah     int64
}

// TotalsByCategory sums the user's live transactions of month in direction
// arah per category name, largest first.
func TotalsByCategory(ctx context.Context, userID, month, arah string) ([]CategoryTotal, error) {
	totals, err := db.Table("transactions as t").
		SelectRaw("coalesce(min(k.id), '') as kategori_id").
		SelectRaw("coalesce(k.nama, 'Uncategorized') as nama").
		SelectRaw("sum(t.amount) as jumlah").
		LeftJoin("categories as k", "k.id", "=", "t.kategori_id").
		WhereEq("t.user_id", userID).
		WhereEq("t.deleted", false).
		WhereEq("t.arah", arah).
		Where("t.tanggal", "like", month+"%").
		GroupBy("k.nama").
		OrderByDesc("jumlah").
		OrderBy("nama").
		Get[CategoryTotal](ctx)
	if totals == nil {
		totals = []CategoryTotal{}
	}

	return totals, err
}

// ListDompet returns the wallets the user's live transactions name, sorted.
func ListDompet(ctx context.Context, userID string) ([]string, error) {
	dompet, err := owned(userID).WhereEq("deleted", false).WhereNotNull("dompet").Distinct().OrderBy("dompet").
		Pluck[string](ctx, "dompet")
	if dompet == nil {
		dompet = []string{}
	}

	return dompet, err
}

// ChangedSince returns the user's transactions, tombstones included, whose
// updated_at sorts after since, oldest change first; at most limit of them
// when limit > 0.
func ChangedSince(ctx context.Context, userID, since string, limit int) ([]JSON, error) {
	q := owned(userID).WhereGt("updated_at", since).OrderBy("updated_at")
	if limit > 0 {
		q = q.Limit(limit)
	}

	return list(ctx, q)
}

func list(ctx context.Context, q *model.Builder[models.Transaction]) ([]JSON, error) {
	rows, err := q.WithQuery("items", func(q *model.Builder[models.Item]) *model.Builder[models.Item] {
		return q.OrderBy("sort")
	}).Get(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]JSON, len(rows))
	for i, row := range rows {
		items := make([]Item, len(row.Items))
		for j, it := range row.Items {
			items[j] = Item{Nama: it.Nama, Qty: it.Qty, UnitPrice: it.UnitPrice, LineTotal: it.LineTotal}
		}
		out[i] = JSON{
			ID: row.ID, Arah: row.Arah, Tanggal: row.Tanggal, Amount: row.Amount, Title: row.Title,
			KategoriID: row.KategoriID, Pihak: row.Pihak, Dompet: row.Dompet, Catatan: row.Catatan, Photo: row.Photo,
			Source: row.Source, Deleted: row.Deleted, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt, Items: items,
		}
	}

	return out, nil
}
