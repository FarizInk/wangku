package tests

import (
	"testing"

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

// OnDatabase returns a client that uses the SQLite file at path as is: no
// migrations, no rollback. Use it with fixtures.BunDB to test against a
// database the Bun backend created.
func OnDatabase(t testing.TB, path string, with ...laraveltest.Option) *laraveltest.Client {
	with = append([]laraveltest.Option{laraveltest.Env(env), laraveltest.Env(map[string]string{"DATABASE_URL": "sqlite://" + path})}, with...)

	return laraveltest.New(t, bootstrap.Options(), with...)
}
