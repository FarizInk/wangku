package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// Category makes a global category (no owner).
var Category = factory.New(func(fake *factory.Faker) models.Category {
	return models.Category{
		Arah: fake.Pick("in", "out"),
		Nama: fake.Unique().Word(),
	}
})
