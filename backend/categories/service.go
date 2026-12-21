// Package categories keeps transaction categories: global ones the admin
// manages (no owner) and each user's own.
package categories

import (
	"context"
	"errors"
	"fmt"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// Category is a category as the API returns it: the Bun backend's object.
// Mine marks the user's own categories.
type Category struct {
	ID   string  `json:"id"`
	Arah string  `json:"arah"`
	Nama string  `json:"nama"`
	Icon *string `json:"icon"`
	Mine bool    `json:"mine"`
}

func of(c models.Category, userID string) Category {
	return Category{ID: c.ID, Arah: c.Arah, Nama: c.Nama, Icon: c.Icon, Mine: c.UserID != nil && *c.UserID == userID}
}

func visibleTo(userID string) *model.Builder[models.Category] {
	return model.Query[models.Category]().WhereGroup(func(q *model.Builder[models.Category]) *model.Builder[models.Category] {
		return q.WhereNull("user_id").OrWhereEq("user_id", userID)
	})
}

// List returns the global categories and the user's own for one direction,
// by name; with a nil arah, incoming ones first, then outgoing.
func List(ctx context.Context, userID string, arah *string) ([]Category, error) {
	q := visibleTo(userID)
	if arah != nil {
		q = q.WhereEq("arah", *arah)
	}
	rows, err := q.OrderBy("arah").OrderBy("nama").Get(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]Category, len(rows))
	for i, row := range rows {
		out[i] = of(row, userID)
	}

	return out, nil
}

// HueCount is the number of category hue slots (design/02-tokens.md).
const HueCount = 7

// Hues gives each category the user sees its hue slot (0 to HueCount-1), by
// id: the category's place in its direction by age, so the first HueCount of
// a direction never share a colour, and a rename or a new category recolours
// no other.
func Hues(ctx context.Context, userID string) (map[string]int, error) {
	rows, err := visibleTo(userID).OrderBy("created_at").OrderBy("id").Get(ctx)
	if err != nil {
		return nil, err
	}
	hues := make(map[string]int, len(rows))
	place := map[string]int{}
	for _, row := range rows {
		hues[row.ID] = place[row.Arah] % HueCount
		place[row.Arah]++
	}

	return hues, nil
}

// CreateForUser adds a category of the user's own. A name the user already
// sees in that direction (global or own) is refused.
func CreateForUser(ctx context.Context, userID, arah, nama string) (Category, error) {
	taken, err := visibleTo(userID).WhereEq("arah", arah).WhereEq("nama", nama).Exists(ctx)
	if err != nil {
		return Category{}, err
	}
	if taken {
		return Category{}, alreadyExists(nama)
	}
	row := models.Category{UserID: &userID, Arah: arah, Nama: nama}
	if err := model.Create(ctx, &row); err != nil {
		return Category{}, err
	}

	return of(row, userID), nil
}

// RenameGlobal renames a global category; transactions follow it by id.
func RenameGlobal(ctx context.Context, id, nama string) error {
	row, err := model.Find[models.Category](ctx, id)
	if db.IsNotFound(err) || (err == nil && row.UserID != nil) {
		return ErrNotGlobal
	}
	if err != nil {
		return err
	}
	taken, err := model.Query[models.Category]().WhereNull("user_id").WhereEq("nama", nama).WhereNe("id", id).Exists(ctx)
	if err != nil {
		return err
	}
	if taken {
		return alreadyExists(nama)
	}

	return model.Update(ctx, &row, db.Values{"nama": nama})
}

// ErrExists is wrapped by the error for a name already in use.
var ErrExists = errors.New("already exists")

// ErrNotGlobal: the category to rename is unknown or someone's own.
var ErrNotGlobal = errors.New("only global categories can be renamed")

func alreadyExists(nama string) error {
	return fmt.Errorf(`category "%s" %w`, nama, ErrExists)
}

// CreateGlobal adds a category every user sees. As in Bun, a name the admin
// already sees in that direction (global or the admin's own) is refused.
func CreateGlobal(ctx context.Context, adminID, arah, nama string) error {
	taken, err := visibleTo(adminID).WhereEq("arah", arah).WhereEq("nama", nama).Exists(ctx)
	if err != nil {
		return err
	}
	if taken {
		return alreadyExists(nama)
	}

	return model.Create(ctx, &models.Category{Arah: arah, Nama: nama})
}
