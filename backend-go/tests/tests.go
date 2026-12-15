package tests

import (
	_ "embed"
	"path/filepath"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

// env is the environment every test client runs with.
var env = map[string]string{
	"APP_ENV":           "testing",
	"APP_DEBUG":         "true",
	"CACHE_STORE":       "memory",
	"FEATURE_STORE":     "memory",
	"MAIL_MAILER":       "log",
	"OTEL_SDK_DISABLED": "true",
	"QUEUE_CONNECTION":  "sync",
	"SESSION_DRIVER":    "cookie",
	"SESSION_COOKIE":    "wangku_web",
	"WORKFLOW_STORE":    "memory",
}

// New returns a client whose database is built from the migrations, in memory,
// and rolled back when the test ends.
func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{laraveltest.Env(env), laraveltest.RefreshDatabase}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}

// OnDatabase returns a client that uses the SQLite file at databaseURL as is:
// no migrations, no rollback. Use it with BunDatabase to test against a
// database the Bun backend created.
func OnDatabase(t testing.TB, databaseURL string, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{laraveltest.Env(env), laraveltest.Env(map[string]string{"DATABASE_URL": databaseURL})}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}

// bunSchema is a verbatim copy of backend/src/db/schema.sql, the schema the
// production database was created with.
//
//go:embed fixtures/bun-schema.sql
var bunSchema string

// BunDatabase creates a fresh SQLite file in a temp directory from the Bun
// schema and returns its sqlite: URL.
func BunDatabase(t testing.TB) string {
	t.Helper()

	url := "sqlite://" + filepath.Join(t.TempDir(), "wangku.sqlite")
	conn, err := db.Open(db.Config{URL: url}, sqlite.Driver)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := conn.Unprepared(t.Context(), bunSchema); err != nil {
		t.Fatalf("tests: creating the Bun schema: %v", err)
	}

	return url
}
