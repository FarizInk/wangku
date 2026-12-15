// Package fixtures builds SQLite files the way the Bun backend left them.
package fixtures

import (
	_ "embed"
	"path/filepath"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/db/sqlite"
)

// bunSchema is a verbatim copy of backend/src/db/schema.sql, the schema the
// production database was created with.
//
//go:embed bun-schema.sql
var bunSchema string

// samples are rows covering what the clients send: nulls, an amount above
// 2^31, a fractional quantity and a six-digit-fraction timestamp.
const samples = `
INSERT INTO users (id, username, password_hash, role, active, created_at, updated_at)
  VALUES ('sample-user', 'sample', '$argon2id$v=19$m=65536,t=2,p=1$c2FsdA$aGFzaA', 'user', 1, '2026-01-01T00:00:00.000Z', '2026-01-01T00:00:00.000Z');
INSERT INTO sessions (id, user_id, created_at, expires_at)
  VALUES ('sample-session', 'sample-user', '2026-01-01T00:00:00.000Z', '2099-01-01T00:00:00.000Z');
INSERT INTO categories (id, user_id, arah, nama, icon, created_at)
  VALUES ('sample-cat-global', NULL, 'out', 'Makan', NULL, '2026-01-01T00:00:00.000Z'),
         ('sample-cat-own', 'sample-user', 'in', 'Gaji', 'wallet', '2026-01-01T00:00:00.000Z');
INSERT INTO photos (id, user_id, filename, temp, created_at)
  VALUES ('sample-photo', 'sample-user', 'sample.jpg', 1, '2026-01-01T00:00:00.000Z');
INSERT INTO transactions (id, user_id, arah, tanggal, amount, title, kategori_id, pihak, dompet, catatan, photo, source, deleted, created_at, updated_at)
  VALUES ('sample-tx', 'sample-user', 'out', '2026-01-01', 3000000000, NULL, 'sample-cat-global', NULL, NULL, NULL, 'sample-photo', 'scan', 0, '2025-12-31T23:59:59.123456Z', '2026-01-01T00:00:00Z');
INSERT INTO items (id, transaction_id, nama, qty, unit_price, line_total, sort)
  VALUES ('sample-item', 'sample-tx', 'Kopi Susu Gula Aren — 2×', 1.5, 25000, NULL, 0);
INSERT INTO settings (key, value) VALUES ('sample-key', 'sample-value');
`

// BunDB creates a temp SQLite file holding only the Bun schema (what
// `bun run` leaves on a first boot) and returns its path.
func BunDB(t testing.TB) string {
	t.Helper()

	return create(t, bunSchema)
}

// BunDBWithSamples is BunDB plus one sample row (ids prefixed "sample-") in
// every table.
func BunDBWithSamples(t testing.TB) string {
	t.Helper()

	return create(t, bunSchema+samples)
}

func create(t testing.TB, sql string) string {
	t.Helper()

	path := filepath.Join(t.TempDir(), "wangku.sqlite")
	conn, err := db.Open(db.Config{URL: "sqlite://" + path}, sqlite.Driver)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := conn.Unprepared(t.Context(), sql); err != nil {
		t.Fatalf("fixtures: creating the Bun database: %v", err)
	}

	return path
}
