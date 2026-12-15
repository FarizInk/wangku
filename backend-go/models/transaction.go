package models

type Transaction struct {
	ID         string  `json:"id"`
	UserID     string  `json:"user_id"`
	Arah       string  `json:"arah"`
	Tanggal    string  `json:"tanggal"`
	Amount     int64   `json:"amount"`
	Title      *string `json:"title"`
	KategoriID *string `json:"kategori_id"`
	Pihak      *string `json:"pihak"`
	Dompet     *string `json:"dompet"`
	Catatan    *string `json:"catatan"`
	Photo      *string `json:"photo"`
	Source     string  `json:"source"`
	Deleted    int64   `json:"deleted"`
	CreatedAt  string  `json:"created_at"`
	UpdatedAt  string  `json:"updated_at"`
}
