package factories

import (
	"go.laravel.com/factory"

	"app/models"
)

// User makes an active user (the column default) whose password is "password".
var User = factory.New(func(fake *factory.Faker) models.User {
	return models.User{
		Username: fake.Unique().UserName(),
		Password: fake.Password(),
		Role:     "user",
	}
})

// Admin makes an active admin whose password is "password".
var Admin = User.State(func(_ *factory.Faker, user *models.User) {
	user.Role = "admin"
})

// Inactive makes a deactivated user.
func Inactive(_ *factory.Faker, user *models.User) {
	inactive := false
	user.Active = &inactive
}
