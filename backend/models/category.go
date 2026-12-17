package models

import "time"

// Category is a transaction category. A nil UserID marks a global (admin)
// category.
type Category struct {
	ID        string    `json:"id" db:",uuid"`
	UserID    *string   `json:"user_id"`
	Arah      string    `json:"arah"`
	Nama      string    `json:"nama"`
	Icon      *string   `json:"icon"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
