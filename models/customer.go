package models

import "time"

type Customer struct {
	ID          int64     `json:"id"`
	UserID      int64     `json:"user_id"`
	Name        string    `json:"name"`
	Address     *string   `json:"address"`
	TaxID       *string   `json:"tax_id"`
	BranchCode  *string   `json:"branch_code"`
	ContactName *string   `json:"contact_name"`
	Email       *string   `json:"email"`
	Phone       *string   `json:"phone"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`

	User *User `json:"user,omitzero" model:"belongs_to"`
}
