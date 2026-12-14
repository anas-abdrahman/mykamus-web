// Package notify tells members about what concerns them.
package notify

import (
	"context"
	"regexp"

	"app/database/queries"
	"app/database/repository"
)

// Kinds of notification, as notifications.notifications allows them.
const (
	Answer           = "answer"
	Comment          = "comment"
	Mention          = "mention"
	Follow           = "follow"
	Accepted         = "accepted"
	Verified         = "verified"
	ProposalReviewed = "proposal_reviewed"
	Achievement      = "achievement"
)

// Note is one notification. Zero ids mean there is nothing of that sort to point at.
type Note struct {
	To, From, ContentID int64
	Kind                string
}

// Send records a notification. Nobody is told about their own act.
func Send(ctx context.Context, note Note) error {
	if note.To == 0 || note.To == note.From {
		return nil
	}
	return repository.Queries(ctx).Notify(ctx, queries.NotifyParams{
		UserID: note.To, Kind: note.Kind, ActorID: repository.ID(note.From),
		ContentID: repository.ID(note.ContentID),
	})
}

var mentioned = regexp.MustCompile(`(?:^|[^a-z0-9_@])@([a-z0-9_]{3,30})`)

// mostMentions keeps one text from calling a crowd.
const mostMentions = 10

// Mentions returns the handles named with @ in a text, each once.
func Mentions(text string) []string {
	var handles []string
	seen := map[string]bool{}
	for _, found := range mentioned.FindAllStringSubmatch(text, -1) {
		if handle := found[1]; !seen[handle] && len(handles) < mostMentions {
			seen[handle] = true
			handles = append(handles, handle)
		}
	}
	return handles
}
