package content

import (
	"context"

	"go.laravel.com/db"

	"app/database/queries"
	"app/database/repository"
	"app/modules/community"
	"app/modules/community/notify"
)

// NewGroup describes a community or class to start.
type NewGroup struct {
	Slug, Name, Description, Language, Kind, Visibility string
}

// StartGroup makes a group with its maker as owner.
func StartGroup(ctx context.Context, viewer community.Viewer, form NewGroup) error {
	if err := viewer.May(community.CreateGroup); err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		q := repository.Queries(ctx)
		if _, err := q.GetGroup(ctx, form.Slug); err == nil {
			return community.Invalid{Field: "slug", Message: "This address is taken."}
		} else if !isMissing(err) {
			return err
		}
		known, err := q.LanguageExists(ctx, form.Language)
		if err != nil {
			return err
		}
		if !known {
			return community.Invalid{Field: "language", Message: "This language is not known."}
		}
		group, err := q.CreateGroup(ctx, queries.CreateGroupParams{
			Slug: form.Slug, Name: form.Name, Description: form.Description, LanguageCode: form.Language,
			Kind: form.Kind, Visibility: form.Visibility, OwnerID: viewer.ID,
		})
		if err != nil {
			return err
		}
		if err := q.SetMember(ctx, queries.SetMemberParams{
			GroupID: group.ID, UserID: viewer.ID, Role: "owner", Status: "active",
		}); err != nil {
			return err
		}
		return community.Audit(ctx, viewer.ID, "group.create", "group", group.ID, nil)
	})
}

// Join makes the member part of a public group, or asks the owner of a private one.
func Join(ctx context.Context, viewer community.Viewer, slug string) (string, error) {
	if err := viewer.May(community.CreateContent); err != nil {
		return "", err
	}
	status := "active"
	err := db.Transaction(ctx, func(ctx context.Context) error {
		q := repository.Queries(ctx)
		group, err := q.GetGroup(ctx, slug)
		if err != nil {
			return repository.Found(err, "community.groups")
		}
		member, err := q.GetMember(ctx, queries.GetMemberParams{GroupID: group.ID, UserID: viewer.ID})
		switch {
		case err == nil && member.Status == "banned":
			return community.ErrForbidden
		case err == nil:
			status = member.Status
			return nil
		case !isMissing(err):
			return err
		}
		if group.Visibility == Private {
			status = "pending"
		}
		if err := q.SetMember(ctx, queries.SetMemberParams{
			GroupID: group.ID, UserID: viewer.ID, Role: "member", Status: status,
		}); err != nil {
			return err
		}
		if status != "active" {
			return nil
		}
		return q.AddCommunityActivity(ctx, queries.AddCommunityActivityParams{
			ActorID: viewer.ID, Verb: "joined", GroupID: repository.ID(group.ID),
		})
	})
	return status, err
}

// Leave ends a membership. The owner cannot leave their group without an owner.
func Leave(ctx context.Context, viewer community.Viewer, slug string) error {
	if !viewer.SignedIn() {
		return community.ErrSignIn
	}
	q := repository.Queries(ctx)
	group, err := q.GetGroup(ctx, slug)
	if err != nil {
		return repository.Found(err, "community.groups")
	}
	member, err := q.GetMember(ctx, queries.GetMemberParams{GroupID: group.ID, UserID: viewer.ID})
	switch {
	case isMissing(err) || err == nil && member.Status == "banned":
		return nil
	case err != nil:
		return err
	case member.Role == "owner":
		return community.ErrForbidden
	}
	return q.RemoveMember(ctx, queries.RemoveMemberParams{GroupID: group.ID, UserID: viewer.ID})
}

// Decide lets the owner accept someone who asked to join, or ban someone.
func Decide(ctx context.Context, viewer community.Viewer, slug, handle, status string) error {
	if err := viewer.May(community.CreateContent); err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		q := repository.Queries(ctx)
		group, err := q.GetGroup(ctx, slug)
		if err != nil {
			return repository.Found(err, "community.groups")
		}
		if group.OwnerID != viewer.ID {
			return community.ErrForbidden
		}
		profile, err := q.GetProfileByHandle(ctx, handle)
		if err != nil {
			return repository.Found(err, "community.profiles")
		}
		if _, err := q.GetMember(ctx, queries.GetMemberParams{GroupID: group.ID, UserID: profile.UserID}); err != nil {
			return repository.Found(err, "community.group_members")
		}
		if profile.UserID == viewer.ID {
			return community.ErrForbidden
		}
		if err := q.SetMember(ctx, queries.SetMemberParams{
			GroupID: group.ID, UserID: profile.UserID, Role: "member", Status: status,
		}); err != nil {
			return err
		}
		return community.Audit(ctx, viewer.ID, "group.member."+status, "group", group.ID,
			map[string]any{"user_id": profile.UserID})
	})
}

// FollowMember follows another member, or stops.
func FollowMember(ctx context.Context, viewer community.Viewer, handle string, on bool) error {
	if err := viewer.May(community.CreateContent); err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		q := repository.Queries(ctx)
		profile, err := q.GetProfileByHandle(ctx, handle)
		if err != nil {
			return repository.Found(err, "community.profiles")
		}
		if profile.UserID == viewer.ID {
			return community.ErrForbidden
		}
		if !on {
			return q.Unfollow(ctx, queries.UnfollowParams{FollowerID: viewer.ID, FolloweeID: profile.UserID})
		}
		added, err := q.Follow(ctx, queries.FollowParams{FollowerID: viewer.ID, FolloweeID: profile.UserID})
		if err != nil || added == 0 {
			return err
		}
		return notify.Send(ctx, notify.Note{To: profile.UserID, From: viewer.ID, Kind: notify.Follow})
	})
}
