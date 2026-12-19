package claude

import (
	"context"
	"time"

	"go.laravel.com/db"

	"app/database/tables"
	"app/modules/dictionary"
)

// SavedSuggestion is what the AI answered when staff asked about a word.
type SavedSuggestion struct {
	// EntryID is zero for a word that is not in the dictionary yet.
	EntryID      int64
	Arabic       string
	Model        string
	Content      any
	InputTokens  int64
	OutputTokens int64
	RequestedBy  int64
}

func suggestions() *db.Query { return db.Table(tables.AssistantSuggestions) }

// SaveSuggestion keeps an answer of the AI. It is only shown; a person copies what is right into a draft.
func SaveSuggestion(ctx context.Context, suggestion SavedSuggestion) error {
	return suggestions().Insert(ctx, db.Values{
		"entry_id": dictionary.NullIfZero(suggestion.EntryID), "arabic": suggestion.Arabic, "model": suggestion.Model,
		"content": db.NewJSON(suggestion.Content), "input_tokens": suggestion.InputTokens,
		"output_tokens": suggestion.OutputTokens, "requested_by": dictionary.NullIfZero(suggestion.RequestedBy),
	})
}

// CountRecentSuggestions is how many answers the AI gave in the last day.
func CountRecentSuggestions(ctx context.Context) (int, error) {
	return suggestions().WhereGt("created_at", time.Now().Add(-24*time.Hour)).Count(ctx)
}
