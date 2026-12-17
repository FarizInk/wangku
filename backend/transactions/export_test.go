package transactions

import (
	"context"
	"database/sql"

	"app/models"
)

// MissNextLookup makes the next lookup of a stored transaction find nothing
// even when the row exists, as if another request inserted it just after.
func MissNextLookup() {
	real := findStored
	findStored = func(ctx context.Context, userID, id string) (models.Transaction, error) {
		findStored = real

		return models.Transaction{}, sql.ErrNoRows
	}
}
