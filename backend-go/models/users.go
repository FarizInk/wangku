package models

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/model"
)

// Users finds accounts for authentication; only active users are found, so
// an inactive user can neither log in nor stay logged in.
type Users struct {
	auth.ModelUsers[User]
}

func (Users) Find(ctx context.Context, id string) (*User, error) {
	user, err := model.Query[User]().WhereEq("active", true).Find(ctx, id)

	return auth.Found(&user, err)
}

func (Users) FindForLogin(ctx context.Context, username string) (*User, error) {
	user, err := model.Query[User]().WhereEq("active", true).WhereEq("username", username).First(ctx)

	return auth.Found(&user, err)
}
