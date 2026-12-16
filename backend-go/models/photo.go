package models

import "time"

// Photo is a receipt photo kept under DATA_DIR/uploads. Temp stays true until
// a transaction claims the photo.
type Photo struct {
	ID        string    `json:"id" db:",uuid"`
	UserID    string    `json:"user_id"`
	Filename  string    `json:"filename"`
	Temp      bool      `json:"temp" db:",default"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
