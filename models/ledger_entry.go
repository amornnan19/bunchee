package models

import (
	"encoding/json"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/numeric"
)

// LedgerEntry is an expense, or income other than a receipt. Amount is before VAT; Total is Amount plus VATAmount.
type LedgerEntry struct {
	ID                int64           `json:"id"`
	UserID            int64           `json:"user_id"`
	CategoryID        int64           `json:"category_id"`
	Kind              EntryKind       `json:"kind"`
	EntryDate         date.Date       `json:"entry_date"`
	Description       string          `json:"description"`
	Counterparty      *string         `json:"counterparty"`
	CounterpartyTaxID *string         `json:"counterparty_tax_id" db:"counterparty_tax_id"`
	Amount            numeric.Decimal `json:"amount"`
	VATAmount         numeric.Decimal `json:"vat_amount" db:"vat_amount"`
	WithholdingAmount numeric.Decimal `json:"withholding_amount" db:"withholding_amount"`
	Total             numeric.Decimal `json:"total"`
	AttachmentPath    *string         `json:"-" db:"attachment_path"`
	AttachmentName    *string         `json:"attachment_name" db:"attachment_name"`
	CreatedAt         time.Time       `json:"created_at"`
	UpdatedAt         time.Time       `json:"updated_at"`

	User     *User     `json:"user,omitzero" model:"belongs_to"`
	Category *Category `json:"category,omitzero" model:"belongs_to"`
}

// MarshalJSON adds has_attachment, so the stored path never reaches the client.
func (e LedgerEntry) MarshalJSON() ([]byte, error) {
	type plain LedgerEntry

	return json.Marshal(struct {
		plain
		HasAttachment bool `json:"has_attachment"`
	}{plain(e), e.AttachmentPath != nil})
}
