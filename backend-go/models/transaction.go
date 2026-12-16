package models

// Transaction is a money movement. ID is the client's UUID, and CreatedAt /
// UpdatedAt are the client's ISO-8601 strings: unlike every other model they
// are strings, stored and echoed byte-for-byte and compared as strings for
// last-write-wins sync, so the ORM never fills or reformats them.
type Transaction struct {
	ID         string  `json:"id"`
	UserID     string  `json:"user_id"`
	Arah       string  `json:"arah"`
	Tanggal    string  `json:"tanggal"`
	Amount     int64   `json:"amount"`
	Title      *string `json:"title"`
	Pihak      *string `json:"pihak"`
	Dompet     *string `json:"dompet"`
	Catatan    *string `json:"catatan"`
	KategoriID *string `json:"kategori_id"`
	Photo      *string `json:"photo"`
	Source     string  `json:"source"`
	Deleted    bool    `json:"deleted"`
	CreatedAt  string  `json:"created_at"`
	UpdatedAt  string  `json:"updated_at"`

	User  *User  `json:"user,omitzero" model:"belongs_to"`
	Items []Item `json:"items,omitzero" model:"has_many"`
}
