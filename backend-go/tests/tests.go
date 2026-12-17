package tests

import (
	"io"
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
	"app/database/seeders"
)

// Env is the environment every test client runs with.
var Env = map[string]string{
	"APP_ENV":           "testing",
	"APP_DEBUG":         "true",
	"BCRYPT_ROUNDS":     "4",
	"CACHE_STORE":       "memory",
	"FEATURE_STORE":     "memory",
	"MAIL_MAILER":       "log",
	"OTEL_SDK_DISABLED": "true",
	"QUEUE_CONNECTION":  "sync",
	"SESSION_DRIVER":    "memory",
	"SESSION_COOKIE":    "wangku_session",
	"WORKFLOW_STORE":    "memory",
}

// New returns a client whose database is built from the migrations, in memory,
// and rolled back when the test ends. Receipt photos go to a fake uploads
// disk, never DATA_DIR.
func New(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{laraveltest.Env(Env), laraveltest.RefreshDatabase, laraveltest.FakeDisk("uploads")}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}

// OnDatabase returns a client that uses the SQLite file at path as is: no
// migrations, no rollback.
func OnDatabase(t testing.TB, path string, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{laraveltest.Env(Env), laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite://" + path})}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}

// QuietSeeders silences the seeders' output (the admin password) for one
// test.
func QuietSeeders(t testing.TB) {
	prev := seeders.Out
	seeders.Out = io.Discard
	t.Cleanup(func() { seeders.Out = prev })
}
