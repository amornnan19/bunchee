package models

import (
	"context"
	"time"

	"go.laravel.com/auth"
)

type User struct {
	ID              int64      `json:"id"`
	Name            string     `json:"name"`
	Email           string     `json:"email"`
	EmailVerifiedAt *time.Time `json:"email_verified_at"`
	Password        string     `json:"-"`
	RememberToken   *string    `json:"-"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`

	Business   *Business  `json:"business,omitzero" model:"has_one"`
	Customers  []Customer `json:"customers,omitzero" model:"has_many"`
	Documents  []Document `json:"documents,omitzero" model:"has_many"`
	Categories []Category `json:"categories,omitzero" model:"has_many"`

	LedgerEntries []LedgerEntry `json:"ledger_entries,omitzero" model:"has_many"`
}

func CurrentUser(ctx context.Context) *User {
	return auth.User[User](ctx)
}
