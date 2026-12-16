package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// User makes an active user whose password is "password".
var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Username: fake.Unique().UserName(),
		Password: fake.Password(),
		Role:     "user",
		Active:   true,
	}
})

// Admin makes an active admin whose password is "password".
var Admin = User.State(func(_ *factory.Faker, user *models.User) {
	user.Role = "admin"
})

// Inactive makes a deactivated user.
func Inactive(_ *factory.Faker, user *models.User) {
	user.Active = false
}
