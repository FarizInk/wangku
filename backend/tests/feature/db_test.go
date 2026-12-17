package feature_test

import (
	"fmt"
	"path/filepath"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/hash"
	"go.laravel.com/model"

	"app/database/factories"
	"app/database/migrations"
	"app/models"
	"app/tests"
)

var wangkuTables = []string{"users", "sessions", "api_tokens", "categories", "photos", "transactions", "items", "settings"}

// openFile opens the SQLite file at path the way the application does.
func openFile(t *testing.T, path string) *db.DB {
	t.Helper()
	conn, err := db.Open(db.Config{URL: "sqlite://" + path}, sqlite.Driver)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })

	return conn
}

func migrate(t *testing.T, conn *db.DB) int {
	t.Helper()
	ran, err := db.Migrator{DB: conn, Migrations: migrations.All}.Migrate(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	return ran
}

// dump returns every row of query, one line per row, columns joined by " | ".
func dump(t *testing.T, conn *db.DB, query string) string {
	t.Helper()
	rows, err := conn.Pool().QueryContext(t.Context(), query)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	cols, _ := rows.Columns()
	var out strings.Builder
	for rows.Next() {
		values := make([]any, len(cols))
		pointers := make([]any, len(cols))
		for i := range values {
			pointers[i] = &values[i]
		}
		if err := rows.Scan(pointers...); err != nil {
			t.Fatal(err)
		}
		for i, v := range values {
			if i > 0 {
				out.WriteString(" | ")
			}
			switch v := v.(type) {
			case nil:
				out.WriteString("NULL")
			case []byte:
				out.Write(v)
			default:
				fmt.Fprint(&out, v)
			}
		}
		out.WriteString("\n")
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}

	return out.String()
}

// indexColumns returns "<unique> <col,col>" for each index of table.
func indexColumns(t *testing.T, conn *db.DB, table string) []string {
	t.Helper()
	var out []string
	for _, line := range strings.Split(strings.TrimSpace(dump(t, conn, `SELECT name, "unique" FROM pragma_index_list('`+table+`')`)), "\n") {
		if line == "" {
			continue
		}
		name, unique, _ := strings.Cut(line, " | ")
		cols := strings.ReplaceAll(strings.TrimSpace(dump(t, conn, `SELECT name FROM pragma_index_info('`+name+`') ORDER BY seqno`)), "\n", ",")
		out = append(out, unique+" "+cols)
	}

	return out
}

func TestFreshMigrateCreatesWangkuTables(t *testing.T) {
	conn := openFile(t, filepath.Join(t.TempDir(), "fresh.sqlite"))
	migrate(t, conn)

	for _, table := range wangkuTables {
		if dump(t, conn, `SELECT name FROM sqlite_master WHERE type = 'table' AND name = '`+table+`'`) == "" {
			t.Errorf("table %s missing", table)
		}
	}

	indexes := map[string][]string{
		"users":        {"1 username"},
		"api_tokens":   {"1 token_hash"},
		"categories":   {"1 user_id,arah,nama"},
		"transactions": {"0 user_id,tanggal", "0 user_id,updated_at"},
	}
	for table, want := range indexes {
		got := indexColumns(t, conn, table)
		for _, w := range want {
			found := false
			for _, g := range got {
				found = found || g == w
			}
			if !found {
				t.Errorf("%s: no index %q in %v", table, w, got)
			}
		}
	}

	foreignKeys := map[string][]string{
		"api_tokens":   {"users | user_id | id | CASCADE"},
		"categories":   {"users | user_id | id | NO ACTION"},
		"photos":       {"users | user_id | id | NO ACTION"},
		"transactions": {"users | user_id | id | NO ACTION", "categories | kategori_id | id | NO ACTION", "photos | photo | id | NO ACTION"},
		"items":        {"transactions | transaction_id | id | CASCADE"},
	}
	for table, want := range foreignKeys {
		got := dump(t, conn, `SELECT "table", "from", "to", on_delete FROM pragma_foreign_key_list('`+table+`')`)
		for _, w := range want {
			if !strings.Contains(got, w+"\n") {
				t.Errorf("%s: no foreign key %q in\n%s", table, w, got)
			}
		}
	}

	// The framework's session table, with UUID user ids.
	if got := dump(t, conn, `SELECT name FROM pragma_table_info('sessions') ORDER BY cid`); got != "id\nuser_id\nip_address\nuser_agent\npayload\nlast_activity\n" {
		t.Errorf("sessions columns:\n%s", got)
	}
	if got := dump(t, conn, `SELECT type FROM pragma_table_info('sessions') WHERE name = 'user_id'`); strings.Contains(strings.ToLower(got), "int") {
		t.Errorf("sessions.user_id type = %q, want a UUID column", got)
	}

	if got := dump(t, conn, `SELECT name FROM pragma_table_info('transactions') ORDER BY cid`); got != "id\nuser_id\narah\ntanggal\namount\ntitle\npihak\ndompet\ncatatan\nkategori_id\nphoto\nsource\ndeleted\ncreated_at\nupdated_at\n" {
		t.Errorf("transactions columns:\n%s", got)
	}
}

func TestMigrateIsIdempotent(t *testing.T) {
	conn := openFile(t, filepath.Join(t.TempDir(), "twice.sqlite"))

	migrate(t, conn)
	if ran := migrate(t, conn); ran != 0 {
		t.Errorf("second migrate applied %d migrations, want 0", ran)
	}
}

func TestFreshDatabaseUsesWAL(t *testing.T) {
	conn := openFile(t, filepath.Join(t.TempDir(), "wal.sqlite"))
	migrate(t, conn)

	if got := dump(t, conn, "PRAGMA journal_mode"); got != "wal\n" {
		t.Errorf("journal_mode = %q, want wal", got)
	}
}

func TestMigrateTestClientHasAllTables(t *testing.T) {
	ctx := tests.New(t).Context()

	for _, table := range wangkuTables {
		if _, err := db.SelectOne[int64](ctx, "SELECT COUNT(*) FROM "+table); err != nil {
			t.Errorf("table %s: %v", table, err)
		}
	}
}

func TestTransactionTimestampsStoredVerbatim(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()
	user := client.Create(factories.User)

	for id, stamps := range map[string][2]string{
		"tx-seconds": {"2026-01-01T00:00:00Z", "2026-01-01T00:00:00Z"},
		"tx-micros":  {"2025-12-31T23:59:59.123456Z", "2026-01-01T00:00:00.123456Z"},
	} {
		tx := models.Transaction{
			ID: id, UserID: user.ID, Arah: "out", Tanggal: "2026-01-01", Amount: 25000, Source: "manual",
			CreatedAt: stamps[0], UpdatedAt: stamps[1],
		}
		if err := model.Create(ctx, &tx); err != nil {
			t.Fatal(err)
		}
		read, err := model.Find[models.Transaction](ctx, id)
		if err != nil {
			t.Fatal(err)
		}
		if read.CreatedAt != stamps[0] || read.UpdatedAt != stamps[1] {
			t.Errorf("%s read back %q / %q, want %q / %q", id, read.CreatedAt, read.UpdatedAt, stamps[0], stamps[1])
		}
		raw, err := db.SelectOne[string](ctx, "SELECT created_at || '|' || updated_at FROM transactions WHERE id = ?", id)
		if err != nil || raw != stamps[0]+"|"+stamps[1] {
			t.Errorf("%s stored %q, %v", id, raw, err)
		}
	}
}

func TestBigAmountColumn(t *testing.T) {
	client := tests.New(t)
	tx := client.Create(factories.Transaction, func(tx *models.Transaction) { tx.Amount = 3_000_000_000 })

	read, err := model.Find[models.Transaction](client.Context(), tx.ID)
	if err != nil || read.Amount != 3_000_000_000 {
		t.Errorf("amount = %d, %v", read.Amount, err)
	}
	item := models.Item{TransactionID: tx.ID, Nama: "Kopi", Qty: 1.5, UnitPrice: 3_000_000_000}
	if err := model.Create(client.Context(), &item); err != nil {
		t.Fatal(err)
	}
	readItem, err := model.Find[models.Item](client.Context(), item.ID)
	if err != nil || readItem.UnitPrice != 3_000_000_000 || readItem.Qty != 1.5 || readItem.LineTotal != nil {
		t.Errorf("item = %+v, %v", readItem, err)
	}
}

func TestFactoriesCreateValidRows(t *testing.T) {
	client := tests.New(t)
	ctx := client.Context()

	user := client.Create(factories.User)
	if len(user.ID) != 36 || user.Username == "" || user.Role != "user" || !user.IsActive() || user.CreatedAt.IsZero() {
		t.Errorf("user = %+v", user)
	}
	if !hash.Check("password", user.Password) {
		t.Error(`user password is not "password"`)
	}
	if admin := client.Create(factories.Admin); admin.Role != "admin" || !admin.IsActive() {
		t.Errorf("admin = %+v", admin)
	}

	category := client.Create(factories.Category)
	if len(category.ID) != 36 || category.UserID != nil || (category.Arah != "in" && category.Arah != "out") || category.Nama == "" {
		t.Errorf("category = %+v", category)
	}

	tx := client.Create(factories.Transaction)
	if tx.ID == "" || tx.UserID == "" || tx.Deleted || tx.Source != "manual" || tx.Amount <= 0 || len(tx.Tanggal) != 10 {
		t.Errorf("transaction = %+v", tx)
	}
	if !strings.HasSuffix(tx.CreatedAt, "Z") || tx.UpdatedAt != tx.CreatedAt {
		t.Errorf("transaction timestamps %q / %q", tx.CreatedAt, tx.UpdatedAt)
	}
	if _, err := model.Find[models.User](ctx, tx.UserID); err != nil {
		t.Errorf("transaction's user: %v", err)
	}

	// Server-created rows get their defaults from the database.
	photo := models.Photo{UserID: user.ID, Filename: "a.jpg"}
	if err := model.Create(ctx, &photo); err != nil {
		t.Fatal(err)
	}
	if len(photo.ID) != 36 || !photo.Temp {
		t.Errorf("photo = %+v", photo)
	}
	setting := models.Setting{ID: "k", Value: "v"}
	if err := model.Create(ctx, &setting); err != nil {
		t.Fatal(err)
	}
	if got, err := model.Find[models.Setting](ctx, "k"); err != nil || got.Value != "v" {
		t.Errorf("setting = %+v, %v", got, err)
	}
}
