// Package reputation keeps the record of what members contributed: points, and the badges they earn.
package reputation

import (
	"context"

	"app/database/queries"
	"app/database/repository"
	"app/modules/community/notify"
)

// Kinds of event.
const (
	Upvoted          = "upvoted"
	Downvoted        = "downvoted"
	Accepted         = "accepted"
	Verified         = "verified"
	ProposalAccepted = "proposal_accepted"
)

var points = map[string]int16{Upvoted: 10, Downvoted: -2, Accepted: 15, Verified: 25, ProposalAccepted: 20}

// Badges, as progress.achievements lists them.
const (
	FirstQuestion       = "first_question"
	FirstAnswer         = "first_answer"
	AcceptedAnswer      = "accepted_answer"
	VerifiedContributor = "verified_contributor"
)

// Event is something one member did that reflects on another.
type Event struct {
	For, From, ContentID, ProposalID int64
	Kind                             string
}

// Add records an event once. Nobody earns points from their own acts.
func Add(ctx context.Context, event Event) error {
	if event.For == event.From {
		return nil
	}
	_, err := repository.Queries(ctx).AddReputation(ctx, queries.AddReputationParams{
		UserID: event.For, Kind: event.Kind, Points: points[event.Kind], ActorID: event.From,
		ContentID: repository.ID(event.ContentID), ProposalID: repository.ID(event.ProposalID),
	})
	return err
}

// Badge gives a badge the first time it is earned, and says so.
func Badge(ctx context.Context, userID int64, code string) error {
	added, err := repository.Queries(ctx).AwardBadge(ctx, queries.AwardBadgeParams{UserID: userID, Code: code})
	if err != nil || added == 0 {
		return err
	}
	return notify.Send(ctx, notify.Note{To: userID, Kind: notify.Achievement})
}
