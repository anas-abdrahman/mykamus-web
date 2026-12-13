// Package models holds the application's models.
package models

import "time"

// Entry is one word of the dictionary. Ids are those of the shipped dictionary, so bookmarks in the apps keep
// pointing at their words.
type Entry struct {
	ID     int64  `json:"id"`
	Arabic string `json:"arabic"`
	// ArabicSearch is the spelling without diacritics that came with the shipped dictionary, used to find a word.
	ArabicSearch string    `json:"arabic_search"`
	Form         string    `json:"form"`
	Malay        string    `json:"malay"`
	English      string    `json:"english"`
	Hidden       bool      `json:"hidden"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
