package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

// User is a Wangku account. Role is "admin" or "user"; an inactive user
// cannot sign in.
type User struct {
	ID            string    `json:"id" db:",uuid"`
	Username      string    `json:"username"`
	Password      string    `json:"-"`
	RememberToken *string   `json:"-"`
	Role          string    `json:"role"`
	Active        bool      `json:"active"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

func (u User) AuthIdentifier() string { return u.ID }

func (u User) AuthPassword() string { return u.Password }

func (u User) AuthRememberToken() string {
	if u.RememberToken == nil {
		return ""
	}

	return *u.RememberToken
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
