package feature_test

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/model"

	"app/database/migrations"
	"app/models"
	"app/tests"
	"app/tests/fixtures"
)

var wangkuTables = []string{"users", "sessions", "categories", "transactions", "items", "photos", "settings"}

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

// dump returns every row of query, one line per row.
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
		for _, v := range values {
			out.WriteString(strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(toString(v), "\n", " "), "  ", " ")) + " | ")
		}
		out.WriteString("\n")
	}
	if err := rows.Err(); err != nil {
		t.Fatal(err)
	}

	return out.String()
}

func toString(v any) string {
	switch v := v.(type) {
	case nil:
		return "NULL"
	case []byte:
		return string(v)
	default:
		return fmt.Sprint(v)
	}
}

func tableInfo(t *testing.T, conn *db.DB, table string) string {
	return dump(t, conn, `SELECT cid, name, type, "notnull", dflt_value, pk FROM pragma_table_info('`+table+`')`)
}

func TestMigrateFreshDBMatchesBunSchema(t *testing.T) {
	bun := openFile(t, fixtures.BunDB(t))
	fresh := openFile(t, filepath.Join(t.TempDir(), "fresh.sqlite"))

	if ran := migrate(t, fresh); ran != 1 {
		t.Errorf("migrations applied = %d, want 1", ran)
	}

	for _, table := range wangkuTables {
		want, got := tableInfo(t, bun, table), tableInfo(t, fresh, table)
		if want == "" {
			t.Fatalf("Bun schema has no table %s", table)
		}
		if got != want {
			t.Errorf("table_info(%s) differs\nbun:\n%s\nmigrated:\n%s", table, want, got)
		}
	}
	const schemaQuery = `SELECT type, name, tbl_name FROM sqlite_master WHERE name NOT LIKE 'sqlite_%' AND name NOT IN ('migrations', 'sqlite_sequence') ORDER BY name`
	if want, got := dump(t, bun, schemaQuery), dump(t, fresh, schemaQuery); got != want {
		t.Errorf("sqlite_master differs\nbun:\n%s\nmigrated:\n%s", want, got)
	}
	// Foreign keys and indexes too.
	for _, table := range wangkuTables {
		for _, q := range []string{
			`SELECT "table", "from", "to", on_delete FROM pragma_foreign_key_list('` + table + `') ORDER BY id`,
			`SELECT name, "unique" FROM pragma_index_list('` + table + `') ORDER BY name`,
		} {
			if want, got := dump(t, bun, q), dump(t, fresh, q); got != want {
				t.Errorf("%s differs\nbun:\n%s\nmigrated:\n%s", q, want, got)
			}
		}
	}
}

func TestMigrateKeepsExistingBunDatabase(t *testing.T) {
	path := fixtures.BunDBWithSamples(t)
	conn := openFile(t, path)
	const rowsQuery = `SELECT * FROM %s ORDER BY 1`
	before := map[string]string{}
	for _, table := range wangkuTables {
		before[table] = dump(t, conn, strings.Replace(rowsQuery, "%s", table, 1)) + tableInfo(t, conn, table)
	}
	const schemaQuery = `SELECT type, name, sql FROM sqlite_master WHERE name NOT IN ('migrations', 'sqlite_sequence') ORDER BY name`
	schemaBefore := dump(t, conn, schemaQuery)
	if before["transactions"] == "" || !strings.Contains(before["transactions"], "3000000000") {
		t.Fatalf("sample rows missing: %q", before["transactions"])
	}

	migrate(t, conn)
	if ran := migrate(t, conn); ran != 0 {
		t.Errorf("second migrate applied %d migrations, want 0", ran)
	}

	for _, table := range wangkuTables {
		if after := dump(t, conn, strings.Replace(rowsQuery, "%s", table, 1)) + tableInfo(t, conn, table); after != before[table] {
			t.Errorf("table %s changed\nbefore:\n%s\nafter:\n%s", table, before[table], after)
		}
	}
	// Only the framework's migrations bookkeeping (excluded above) is added.
	if got := dump(t, conn, schemaQuery); got != schemaBefore {
		t.Errorf("schema changed\nbefore:\n%s\nafter:\n%s", schemaBefore, got)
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

	if got := dump(t, conn, "PRAGMA journal_mode"); got != "wal | \n" {
		t.Errorf("journal_mode = %q, want wal", got)
	}
}

func TestMigrateTestClientHasAllTables(t *testing.T) {
	ctx := tests.New(t).Context()

	for _, table := range wangkuTables {
		if _, err := db.SelectOne[struct{ N int64 }](ctx, "SELECT COUNT(*) AS n FROM "+table); err != nil {
			t.Errorf("table %s: %v", table, err)
		}
	}
}

func TestModelsMapToTheirTables(t *testing.T) {
	client := tests.OnDatabase(t, fixtures.BunDBWithSamples(t))
	ctx := client.Context()

	user, err := model.Find[models.User](ctx, "sample-user")
	if err != nil || user.Username != "sample" || user.Role != "user" || user.Active != 1 {
		t.Errorf("user = %+v, err %v", user, err)
	}
	if _, err := model.Find[models.Session](ctx, "sample-session"); err != nil {
		t.Errorf("session: %v", err)
	}
	global, err := model.Find[models.Category](ctx, "sample-cat-global")
	if err != nil || global.UserID != nil || global.Icon != nil || global.Arah != "out" {
		t.Errorf("global category = %+v, err %v", global, err)
	}
	own, err := model.Find[models.Category](ctx, "sample-cat-own")
	if err != nil || own.UserID == nil || *own.UserID != "sample-user" || own.Icon == nil {
		t.Errorf("own category = %+v, err %v", own, err)
	}
	tx, err := model.Find[models.Transaction](ctx, "sample-tx")
	if err != nil || tx.Amount != 3000000000 || tx.Title != nil || tx.Deleted != 0 {
		t.Errorf("transaction = %+v, err %v", tx, err)
	}
	item, err := model.Find[models.Item](ctx, "sample-item")
	if err != nil || item.Qty != 1.5 || item.LineTotal != nil || item.TransactionID != "sample-tx" {
		t.Errorf("item = %+v, err %v", item, err)
	}
	photo, err := model.Find[models.Photo](ctx, "sample-photo")
	if err != nil || photo.Temp != 1 || photo.Filename != "sample.jpg" {
		t.Errorf("photo = %+v, err %v", photo, err)
	}
	setting, err := model.Find[models.Setting](ctx, "sample-key")
	if err != nil || setting.ID != "sample-key" || setting.Value != "sample-value" {
		t.Errorf("setting = %+v, err %v", setting, err)
	}
}

func TestVendoredBunSchemaMatchesBackend(t *testing.T) {
	backend, err := os.ReadFile("../../../backend/src/db/schema.sql")
	if os.IsNotExist(err) {
		t.Skip("backend/src/db/schema.sql is absent (the Bun backend was removed at cutover); nothing to compare")
	}
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"../fixtures/bun-schema.sql", "../../database/migrations/0001_wangku_schema.sql"} {
		got, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, backend) {
			t.Errorf("%s differs from backend/src/db/schema.sql; re-copy it", path)
		}
	}
}
