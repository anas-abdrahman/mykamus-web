package models

import "time"

// RevisionStatus says how far a correction is on its way to visitors.
type RevisionStatus string

// The life of a correction.
const (
	Draft     RevisionStatus = "draft"
	Reviewed  RevisionStatus = "reviewed"
	Published RevisionStatus = "published"
)

// EntryRevision is one change to an entry: a draft on its way to visitors, or part of the history of what was
// published.
type EntryRevision struct {
	ID      int64          `json:"id"`
	EntryID int64          `json:"entry_id"`
	Content Content        `json:"content"`
	Note    *string        `json:"note"`
	Status  RevisionStatus `json:"status"`
	// Version counts up with every publication; apps ask for what came after the version they have. The copy kept of
	// how an entry was before its first change has none.
	Version     *int64    `json:"version"`
	AuthorID    int64     `json:"author_id"`
	ReviewerID  *int64    `json:"reviewer_id"`
	PublisherID *int64    `json:"publisher_id"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// Report is a visitor's note that something in an entry looks wrong. It holds nothing about the visitor.
type Report struct {
	ID        int64     `json:"id"`
	EntryID   int64     `json:"entry_id"`
	Message   string    `json:"message"`
	CreatedAt time.Time `json:"created_at"`
}
