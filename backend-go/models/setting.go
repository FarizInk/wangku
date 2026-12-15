package models

// Setting is a row of settings. The ORM insists the primary key field is
// named ID, so ID maps to the table's key column; JSON still says "key".
type Setting struct {
	ID    string `json:"key" db:"key"`
	Value string `json:"value"`
}

func (Setting) TableName() string { return "settings" }
