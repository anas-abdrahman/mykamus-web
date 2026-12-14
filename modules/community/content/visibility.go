package content

import (
	"context"

	"github.com/google/uuid"

	"app/database/queries"
	"app/database/repository"
	"app/modules/community"
)

// Status and visibility of a piece of content. Deleted is by its author, Removed is by a moderator.
const (
	Draft     = "draft"
	Published = "published"
	Deleted   = "deleted"
	Removed   = "removed"

	Public   = "public"
	Unlisted = "unlisted"
	Private  = "private"
)

const table = "community.contents"

// Find returns the content if the viewer may read it, and "not found" otherwise, so that what is private cannot be
// told apart from what does not exist. The rule itself is community.can_view in the database, which the lists use
// too.
func Find(ctx context.Context, viewer community.Viewer, id uuid.UUID) (queries.CommunityContent, error) {
	q := repository.Queries(ctx)
	row, err := q.GetContent(ctx, id)
	if err != nil {
		return row, repository.Found(err, table)
	}
	seen, err := canView(ctx, row.ID, viewer.ID)
	if err == nil && !seen {
		err = community.Missing(table)
	}
	return row, err
}

// Read is Find for looking only: a moderator may also read what has been reported or removed, to decide about it.
func Read(ctx context.Context, viewer community.Viewer, id uuid.UUID) (queries.CommunityContent, error) {
	q := repository.Queries(ctx)
	row, err := q.GetContent(ctx, id)
	if err != nil {
		return row, repository.Found(err, table)
	}
	seen, err := canView(ctx, row.ID, viewer.ID)
	if err == nil && !seen && viewer.Can(community.Moderate) && row.Status != Draft {
		seen, err = q.MayReview(ctx, row.ID)
	}
	if err == nil && !seen {
		err = community.Missing(table)
	}
	return row, err
}

func canView(ctx context.Context, contentID, viewerID int64) (bool, error) {
	return repository.Queries(ctx).CanView(ctx, queries.CanViewParams{ContentID: contentID, Viewer: viewerID})
}

// membership is the viewer's standing in a group: empty when they have none.
func membership(ctx context.Context, groupID, userID int64) (string, error) {
	if userID == 0 {
		return "", nil
	}
	member, err := repository.Queries(ctx).GetMember(ctx, queries.GetMemberParams{GroupID: groupID, UserID: userID})
	if isMissing(err) {
		return "", nil
	}
	return member.Status, err
}

// MayWriteIn keeps someone banned from a group out of its threads, even the ones anyone can read.
func MayWriteIn(ctx context.Context, viewer community.Viewer, row queries.CommunityContent) error {
	if !row.GroupID.Valid {
		return nil
	}
	status, err := membership(ctx, row.GroupID.Int64, viewer.ID)
	if err == nil && status == "banned" {
		err = community.ErrForbidden
	}
	return err
}
