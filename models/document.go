package models

import (
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/numeric"
)

type DocumentType string

const (
	Quotation DocumentType = "quotation"
	Invoice   DocumentType = "invoice"
	Receipt   DocumentType = "receipt"
)

type DocumentStatus string

const (
	StatusOpen   DocumentStatus = "open"
	StatusClosed DocumentStatus = "closed"
	StatusVoid   DocumentStatus = "void"
)

// Party is the seller or buyer as it was when the document was created; it is never re-derived from the live
// business or customer.
type Party struct {
	Name       string `json:"name"`
	Address    string `json:"address"`
	TaxID      string `json:"tax_id"`
	BranchCode string `json:"branch_code"`
	Phone      string `json:"phone"`
	Email      string `json:"email"`
}

type Document struct {
	ID               int64           `json:"id"`
	UserID           int64           `json:"user_id"`
	CustomerID       int64           `json:"customer_id"`
	SourceDocumentID *int64          `json:"source_document_id" db:"source_document_id"`
	Type             DocumentType    `json:"type"`
	Status           DocumentStatus  `json:"status" db:",default"`
	Number           string          `json:"number"`
	IssueDate        date.Date       `json:"issue_date"`
	DueDate          *date.Date      `json:"due_date"`
	Language         string          `json:"language" db:",default"`
	VATRegistered    bool            `json:"vat_registered" db:"vat_registered"`
	VATRate          numeric.Decimal `json:"vat_rate" db:"vat_rate"`
	Subtotal         numeric.Decimal `json:"subtotal"`
	VATAmount        numeric.Decimal `json:"vat_amount" db:"vat_amount"`
	Total            numeric.Decimal `json:"total"`
	Seller           db.JSON[Party]  `json:"seller"`
	Buyer            db.JSON[Party]  `json:"buyer"`
	Notes            *string         `json:"notes"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`

	User     *User          `json:"user,omitzero" model:"belongs_to"`
	Customer *Customer      `json:"customer,omitzero" model:"belongs_to"`
	Source   *Document      `json:"source,omitzero" model:"belongs_to,foreign_key=source_document_id"`
	Items    []DocumentItem `json:"items,omitzero" model:"has_many"`
}
