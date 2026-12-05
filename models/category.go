package models

import "time"

type EntryKind string

const (
	KindExpense EntryKind = "expense"
	KindIncome  EntryKind = "income"
)

type Category struct {
	ID        int64     `json:"id"`
	UserID    int64     `json:"user_id"`
	Kind      EntryKind `json:"kind"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	User    *User         `json:"user,omitzero" model:"belongs_to"`
	Entries []LedgerEntry `json:"-" model:"has_many"`

	EntriesCount *int `json:"entries_count,omitzero" model:"count"`
}
