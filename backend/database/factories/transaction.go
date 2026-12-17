package factories

import (
	"go.laravel.com/factory"

	"app/clock"
	"app/models"
)

// Transaction makes a manual expense dated today, with a user of its own.
// Its timestamps are client-style ISO strings.
var Transaction = factory.New(func(fake *factory.Faker) models.Transaction {
	now := fake.Now().UTC()
	stamp := now.Format(clock.Layout)

	return models.Transaction{
		ID:        fake.UUID(),
		Arah:      "out",
		Tanggal:   now.Format("2006-01-02"),
		Amount:    int64(fake.Number(1_000, 500_000)),
		Source:    "manual",
		CreatedAt: stamp,
		UpdatedAt: stamp,
	}
}).For("user", User)
