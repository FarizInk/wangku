package models

// Item is a line of a scanned receipt, a row of items.
type Item struct {
	ID            string  `json:"id"`
	TransactionID string  `json:"transaction_id"`
	Nama          string  `json:"nama"`
	Qty           float64 `json:"qty"`
	UnitPrice     int64   `json:"unit_price"`
	LineTotal     *int64  `json:"line_total"`
	Sort          int64   `json:"sort"`
}
