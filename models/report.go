package models

import "time"

// Report is a visitor's note that something in an entry looks wrong. It holds nothing about the visitor.
type Report struct {
	ID        int64     `json:"id"`
	EntryID   int64     `json:"entry_id"`
	Message   string    `json:"message"`
	Resolved  bool      `json:"resolved"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
