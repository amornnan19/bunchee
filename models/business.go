package models

import (
	"time"

	"go.laravel.com/numeric"
)

type Business struct {
	ID            int64           `json:"id"`
	UserID        int64           `json:"user_id"`
	Name          string          `json:"name"`
	Address       string          `json:"address"`
	TaxID         *string         `json:"tax_id"`
	BranchCode    string          `json:"branch_code" db:",default"`
	Phone         *string         `json:"phone"`
	Email         *string         `json:"email"`
	VATRegistered bool            `json:"vat_registered" db:"vat_registered,default"`
	VATRate       numeric.Decimal `json:"vat_rate" db:"vat_rate,default"`
	CreatedAt     time.Time       `json:"created_at"`
	UpdatedAt     time.Time       `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}
