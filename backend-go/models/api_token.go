package models

import "time"

// APIToken is a bearer token of the Android client. Only the SHA-256 hex of
// the plain token is stored.
type APIToken struct {
	ID         string     `json:"id" db:",uuid"`
	UserID     string     `json:"user_id"`
	TokenHash  string     `json:"-"`
	LastUsedAt *time.Time `json:"last_used_at"`
	ExpiresAt  time.Time  `json:"expires_at"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}
