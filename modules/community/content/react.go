package content

import (
	"context"
	"database/sql"
	"errors"

	"github.com/google/uuid"
	"go.laravel.com/db"

	"app/database/queries"
	"app/database/repository"
	"app/modules/community"
	"app/modules/community/notify"
	"app/modules/community/reputation"
)

func isMissing(err error) bool { return errors.Is(err, sql.ErrNoRows) }

// act runs something a signed-in member does to a published text they can see.
func act(ctx context.Context, viewer community.Viewer, id uuid.UUID,
	do func(context.Context, queries.CommunityContent) error,
) error {
	if err := viewer.May(community.CreateContent); err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		row, err := Find(ctx, viewer, id)
		if err != nil {
			return err
		}
		if row.Status != Published {
			return community.ErrForbidden
		}
		if err := MayWriteIn(ctx, viewer, row); err != nil {
			return err
		}
		return do(ctx, row)
	})
}

// Vote sets the member's vote on someone else's question, answer or article: 1, -1, or 0 to take it back.
func Vote(ctx context.Context, viewer community.Viewer, id uuid.UUID, value int) error {
	return act(ctx, viewer, id, func(ctx context.Context, row queries.CommunityContent) error {
		if row.AuthorID == viewer.ID || row.Kind == Comment {
			return community.ErrForbidden
		}
		q := repository.Queries(ctx)
		if err := q.RemoveVoteReputation(ctx, queries.RemoveVoteReputationParams{
			ActorID: viewer.ID, ContentID: repository.ID(row.ID),
		}); err != nil {
			return err
		}
		if value == 0 {
			return q.DeleteVote(ctx, queries.DeleteVoteParams{ContentID: row.ID, UserID: viewer.ID})
		}
		if err := q.SetVote(ctx, queries.SetVoteParams{ContentID: row.ID, UserID: viewer.ID, Value: int16(value)}); err != nil {
			return err
		}
		kind := reputation.Upvoted
		if value < 0 {
			kind = reputation.Downvoted
		}
		return reputation.Add(ctx, reputation.Event{For: row.AuthorID, From: viewer.ID, ContentID: row.ID, Kind: kind})
	})
}

// Accept marks the answer that solved the asker's question.
func Accept(ctx context.Context, viewer community.Viewer, answer uuid.UUID) error {
	return act(ctx, viewer, answer, func(ctx context.Context, row queries.CommunityContent) error {
		if row.Kind != Answer {
			return community.Invalid{Field: "content", Message: "Only an answer can be accepted."}
		}
		q := repository.Queries(ctx)
		root, err := q.GetContentByID(ctx, row.RootID.Int64)
		if err != nil {
			return err
		}
		if root.AuthorID != viewer.ID {
			return community.ErrForbidden
		}
		question, err := q.GetForumQuestion(ctx, root.ID)
		if err != nil {
			return err
		}
		if previous := question.AcceptedAnswerID; previous.Valid {
			if err := q.RemoveReputation(ctx, queries.RemoveReputationParams{
				ActorID: viewer.ID, ContentID: previous, Kind: reputation.Accepted,
			}); err != nil {
				return err
			}
		}
		if err := q.AcceptAnswer(ctx, queries.AcceptAnswerParams{
			ContentID: root.ID, AcceptedAnswerID: repository.ID(row.ID),
		}); err != nil {
			return err
		}
		if err := community.Audit(ctx, viewer.ID, "answer.accept", "content", row.ID, nil); err != nil {
			return err
		}
		if row.AuthorID == viewer.ID {
			return nil
		}
		if err := reputation.Add(ctx, reputation.Event{
			For: row.AuthorID, From: viewer.ID, ContentID: row.ID, Kind: reputation.Accepted,
		}); err != nil {
			return err
		}
		if err := reputation.Badge(ctx, row.AuthorID, reputation.AcceptedAnswer); err != nil {
			return err
		}
		return notify.Send(ctx, notify.Note{To: row.AuthorID, From: viewer.ID, Kind: notify.Accepted, ContentID: row.ID})
	})
}

// Like likes a text, or stops liking it.
func Like(ctx context.Context, viewer community.Viewer, id uuid.UUID, on bool) error {
	return act(ctx, viewer, id, func(ctx context.Context, row queries.CommunityContent) error {
		q := repository.Queries(ctx)
		if on {
			return q.Like(ctx, queries.LikeParams{ContentID: row.ID, UserID: viewer.ID})
		}
		return q.Unlike(ctx, queries.UnlikeParams{ContentID: row.ID, UserID: viewer.ID})
	})
}

// Bookmark saves a text for later, or forgets it.
func Bookmark(ctx context.Context, viewer community.Viewer, id uuid.UUID, on bool) error {
	return act(ctx, viewer, id, func(ctx context.Context, row queries.CommunityContent) error {
		q := repository.Queries(ctx)
		if on {
			return q.BookmarkContent(ctx, queries.BookmarkContentParams{UserID: viewer.ID, ContentID: row.ID})
		}
		return q.UnbookmarkContent(ctx, queries.UnbookmarkContentParams{UserID: viewer.ID, ContentID: row.ID})
	})
}

// BookmarkWord saves a word of the dictionary, or forgets it.
func BookmarkWord(ctx context.Context, viewer community.Viewer, entryID int64, on bool) error {
	if !viewer.SignedIn() {
		return community.ErrSignIn
	}
	q := repository.Queries(ctx)
	if !on {
		return q.UnbookmarkEntry(ctx, queries.UnbookmarkEntryParams{UserID: viewer.ID, EntryID: entryID})
	}
	entry, err := q.GetEntry(ctx, entryID)
	if err != nil {
		return repository.Found(err, "lexicon.entries")
	}
	if entry.Hidden {
		return community.Missing("lexicon.entries")
	}
	return q.BookmarkEntry(ctx, queries.BookmarkEntryParams{UserID: viewer.ID, EntryID: entryID})
}

// Share counts that a text was passed on. Visitors may share too.
func Share(ctx context.Context, viewer community.Viewer, id uuid.UUID, channel string) error {
	row, err := Find(ctx, viewer, id)
	if err != nil {
		return err
	}
	if row.Status != Published || row.Visibility == Private {
		return community.ErrForbidden
	}
	return repository.Queries(ctx).AddShare(ctx, queries.AddShareParams{
		ContentID: row.ID, UserID: repository.ID(viewer.ID), Channel: channel,
	})
}
