package models

import (
	"context"

	"go.laravel.com/auth"
)

// User is a row of Wangku's users table. Timestamps are strings so the ORM
// never fills or reformats them.
type User struct {
	ID           string `json:"id"`
	Username     string `json:"username"`
	PasswordHash string `json:"-"`
	Role         string `json:"role"`
	Active       int64  `json:"active"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}

func (u User) AuthIdentifier() string { return u.ID }

func (u User) AuthPassword() string { return u.PasswordHash }

// AuthRememberToken is empty: Wangku has no remember-me tokens.
func (u User) AuthRememberToken() string { return "" }

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
