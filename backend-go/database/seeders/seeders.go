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
	"go.laravel.com/model"

	"app/models"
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
		if err := model.Create(ctx, &models.User{Username: "admin", Password: hash, Role: "admin", Active: true}); err != nil {
			return err
		}
		fmt.Fprintf(Out, "Admin created. username: admin  password: %s  (shown once)\n", password)
	}

	categories, err := db.SelectOne[int64](ctx, "SELECT COUNT(*) FROM categories")
	if err != nil {
		return err
	}
	if categories == 0 {
		for arah, names := range map[string][]string{
			"out": {"Food", "Transport", "Bills", "Shopping", "Entertainment", "Health", "Other"},
			"in":  {"Salary", "Freelance", "Gifts", "Other"},
		} {
			for _, nama := range names {
				if err := model.Create(ctx, &models.Category{Arah: arah, Nama: nama}); err != nil {
					return err
				}
			}
		}
	}

	return nil
}
