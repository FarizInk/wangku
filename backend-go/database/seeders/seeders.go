package seeders

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"os"

	laravel "go.laravel.com"
	"go.laravel.com/db"

	"app/clock"
	"app/passwords"
)

var All = []laravel.Seeder{
	{Name: "bootstrap", Run: Bootstrap},
}

// Out is where the generated admin password is printed (once).
var Out io.Writer = os.Stdout

// Bootstrap mirrors Bun's seed: an admin with a random 8-character password
// when there are no users, and the default global categories when there are
// none. Safe to run repeatedly.
func Bootstrap(ctx context.Context) error {
	users, err := db.SelectOne[int64](ctx, "SELECT COUNT(*) FROM users")
	if err != nil {
		return err
	}
	if users == 0 {
		raw := make([]byte, 4)
		if _, err := rand.Read(raw); err != nil {
			return err
		}
		password := hex.EncodeToString(raw)
		hash, err := passwords.Hash(password)
		if err != nil {
			return err
		}
		now := clock.ISO(ctx)
		if _, err := db.Exec(ctx, `INSERT INTO users (id, username, password_hash, role, active, created_at, updated_at)
			VALUES (?, 'admin', ?, 'admin', 1, ?, ?)`, newID(), hash, now, now); err != nil {
			return err
		}
		fmt.Fprintf(Out, "Admin created. username: admin  password: %s  (shown once)\n", password)
	}

	categories, err := db.SelectOne[int64](ctx, "SELECT COUNT(*) FROM categories")
	if err != nil {
		return err
	}
	if categories == 0 {
		now := clock.ISO(ctx)
		for arah, names := range map[string][]string{
			"out": {"Food", "Transport", "Bills", "Shopping", "Entertainment", "Health", "Other"},
			"in":  {"Salary", "Freelance", "Gifts", "Other"},
		} {
			for _, nama := range names {
				if _, err := db.Exec(ctx, "INSERT INTO categories (id, user_id, arah, nama, icon, created_at) VALUES (?, NULL, ?, ?, NULL, ?)",
					newID(), arah, nama, now); err != nil {
					return err
				}
			}
		}
	}

	return nil
}

// newID returns a random UUIDv4 string.
func newID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	b[6] = b[6]&0x0f | 0x40
	b[8] = b[8]&0x3f | 0x80

	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:])
}
