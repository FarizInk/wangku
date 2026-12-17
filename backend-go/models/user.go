package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

// User is a Wangku account. Role is "admin" or "user"; an inactive user
// cannot sign in. Active is a pointer so nil takes the column's default
// (true) while an explicit false is still written.
type User struct {
	ID            string    `json:"id" db:",uuid"`
	Username      string    `json:"username"`
	Password      string    `json:"-"`
	RememberToken *string   `json:"-"`
	Role          string    `json:"role"`
	Active        *bool     `json:"active" db:",default"`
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

// IsActive reports whether the user may sign in.
func (u User) IsActive() bool { return u.Active != nil && *u.Active }

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}

// Administer allows the admin panel: accounts, global categories, AI
// settings and the APK.
func Administer() auth.Ability[User] {
	return func(_ context.Context, user *User) error {
		return auth.Allow(user.Role == "admin")
	}
}
