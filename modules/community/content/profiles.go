package content

import (
	"context"
	"time"

	"github.com/google/uuid"

	"app/database/queries"
	"app/database/repository"
	"app/modules/community"
)

// Member is what anyone may know about a member.
type Member struct {
	Handle     string     `json:"handle"`
	Name       string     `json:"name"`
	Bio        string     `json:"bio,omitempty"`
	Reputation int64      `json:"reputation"`
	Badges     []string   `json:"badges"`
	Followers  int64      `json:"followers"`
	Following  int64      `json:"following"`
	Activities []Activity `json:"activities"`
}

// Activity is something a member did in public.
type Activity struct {
	Verb  string    `json:"verb"`
	Kind  string    `json:"kind"`
	ID    uuid.UUID `json:"id"`
	Title string    `json:"title,omitempty"`
	At    time.Time `json:"at"`
}

// Profile returns a member's public page.
func Profile(ctx context.Context, handle string) (Member, error) {
	q := repository.Queries(ctx)
	profile, err := q.GetProfileByHandle(ctx, handle)
	if err != nil {
		return Member{}, repository.Found(err, "community.profiles")
	}
	member := Member{Handle: profile.Handle, Name: profile.DisplayName, Bio: profile.Bio, Activities: []Activity{}}
	if member.Reputation, err = q.Reputation(ctx, profile.UserID); err != nil {
		return member, err
	}
	if member.Badges, err = q.ListBadges(ctx, profile.UserID); err != nil {
		return member, err
	}
	counts, err := q.FollowCounts(ctx, profile.UserID)
	if err != nil {
		return member, err
	}
	member.Followers, member.Following = counts.Followers, counts.Following
	rows, err := q.ListProfileActivities(ctx, profile.UserID)
	if err != nil {
		return member, err
	}
	for _, row := range rows {
		member.Activities = append(member.Activities,
			Activity{Verb: row.Verb, Kind: row.Kind, ID: row.PublicID, Title: row.Title, At: row.CreatedAt})
	}
	return member, nil
}

// EditProfile changes the viewer's own public name and introduction.
func EditProfile(ctx context.Context, viewer community.Viewer, name, bio string) error {
	if err := viewer.May(community.CreateContent); err != nil {
		return err
	}
	return repository.Queries(ctx).UpdateProfile(ctx,
		queries.UpdateProfileParams{UserID: viewer.ID, DisplayName: name, Bio: bio})
}

// Saved is one thing a member bookmarked: a word of the dictionary or a text.
type Saved struct {
	Entry int64      `json:"entry_id,omitempty"`
	ID    *uuid.UUID `json:"content_id,omitempty"`
	Kind  string     `json:"kind,omitempty"`
	Title string     `json:"title,omitempty"`
}

// Bookmarks lists what the viewer saved and can still read.
func Bookmarks(ctx context.Context, viewer community.Viewer) ([]Saved, error) {
	if !viewer.SignedIn() {
		return nil, community.ErrSignIn
	}
	rows, err := repository.Queries(ctx).ListBookmarks(ctx, viewer.ID)
	if err != nil {
		return nil, err
	}
	saved := make([]Saved, len(rows))
	for i, row := range rows {
		saved[i] = Saved{Entry: row.EntryID.Int64, Kind: row.Kind.String, Title: row.Title.String}
		if row.PublicID.Valid {
			id := row.PublicID.UUID
			saved[i].ID = &id
		}
	}
	return saved, nil
}

// Notice is one notification as its owner sees it.
type Notice struct {
	Kind  string     `json:"kind"`
	Actor string     `json:"actor,omitempty"`
	ID    *uuid.UUID `json:"content_id,omitempty"`
	Title string     `json:"title,omitempty"`
	Read  bool       `json:"read"`
	At    time.Time  `json:"at"`
}

// Notifications lists the viewer's notifications, about texts they can still read.
func Notifications(ctx context.Context, viewer community.Viewer) ([]Notice, int64, error) {
	if !viewer.SignedIn() {
		return nil, 0, community.ErrSignIn
	}
	q := repository.Queries(ctx)
	rows, err := q.ListNotifications(ctx, viewer.ID)
	if err != nil {
		return nil, 0, err
	}
	notices := make([]Notice, len(rows))
	for i, row := range rows {
		notices[i] = Notice{
			Kind: row.Kind, Actor: row.Actor.String, Title: row.Title.String, Read: row.ReadAt.Valid, At: row.CreatedAt,
		}
		if row.ContentID.Valid {
			id := row.ContentID.UUID
			notices[i].ID = &id
		}
	}
	unread, err := q.CountUnread(ctx, viewer.ID)
	return notices, unread, err
}

// ReadNotifications marks all the viewer's notifications read.
func ReadNotifications(ctx context.Context, viewer community.Viewer) error {
	if !viewer.SignedIn() {
		return community.ErrSignIn
	}
	return repository.Queries(ctx).MarkRead(ctx, viewer.ID)
}

// Group is a community or class as its visitors see it.
type Group struct {
	Slug        string        `json:"slug"`
	Name        string        `json:"name"`
	Description string        `json:"description"`
	Kind        string        `json:"kind"`
	Visibility  string        `json:"visibility"`
	Members     []GroupMember `json:"members,omitempty"`
}

// GroupMember is one person in a group.
type GroupMember struct {
	Handle string `json:"handle"`
	Name   string `json:"name"`
	Role   string `json:"role"`
	Status string `json:"status"`
}

// ShowGroup describes a group. Who is in a private group is for its members; who asked or was banned is for its owner.
func ShowGroup(ctx context.Context, viewer community.Viewer, slug string) (Group, error) {
	q := repository.Queries(ctx)
	row, err := q.GetGroup(ctx, slug)
	if err != nil {
		return Group{}, repository.Found(err, "community.groups")
	}
	group := Group{
		Slug: row.Slug, Name: row.Name, Description: row.Description, Kind: row.Kind, Visibility: row.Visibility,
	}
	standing, err := membership(ctx, row.ID, viewer.ID)
	if err != nil || (row.Visibility == Private && standing != "active") {
		return group, err
	}
	members, err := q.ListMembers(ctx, row.ID)
	if err != nil {
		return group, err
	}
	for _, m := range members {
		if m.Status == "active" || viewer.ID == row.OwnerID {
			group.Members = append(group.Members,
				GroupMember{Handle: m.Handle, Name: m.DisplayName, Role: m.Role, Status: m.Status})
		}
	}
	return group, nil
}
