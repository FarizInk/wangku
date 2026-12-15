package models

// Category is a row of categories. A nil UserID marks a global (admin)
// category.
type Category struct {
	ID        string  `json:"id"`
	UserID    *string `json:"user_id"`
	Arah      string  `json:"arah"`
	Nama      string  `json:"nama"`
	Icon      *string `json:"icon"`
	CreatedAt string  `json:"created_at"`
}
