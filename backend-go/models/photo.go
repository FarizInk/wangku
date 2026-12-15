package models

// Photo is a receipt photo kept under DATA_DIR/uploads, a row of photos. Temp
// is 1 until a transaction claims the photo.
type Photo struct {
	ID        string `json:"id"`
	UserID    string `json:"user_id"`
	Filename  string `json:"filename"`
	Temp      int64  `json:"temp"`
	CreatedAt string `json:"created_at"`
}
