package models

import "go.laravel.com/numeric"

type DocumentItem struct {
	ID          int64           `json:"id"`
	DocumentID  int64           `json:"document_id"`
	Position    int             `json:"position"`
	Description string          `json:"description"`
	Quantity    numeric.Decimal `json:"quantity"`
	Unit        *string         `json:"unit"`
	UnitPrice   numeric.Decimal `json:"unit_price" db:"unit_price"`
	Amount      numeric.Decimal `json:"amount"`

	Document *Document `json:"document,omitzero" model:"belongs_to"`
}
