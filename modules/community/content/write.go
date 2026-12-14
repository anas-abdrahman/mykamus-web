// Package content is what members write, and what others do with it.
package content

import (
	"context"

	"github.com/google/uuid"
	"go.laravel.com/db"

	"app/database/queries"
	"app/database/repository"
	"app/modules/community"
	"app/modules/community/notify"
	"app/modules/community/reputation"
)

// Kinds of content.
const (
	Question = "question"
	Answer   = "answer"
	Comment  = "comment"
	Article  = "article"
)

// Post is a new question or article.
type Post struct {
	Title, Body, Language, Topic, Visibility string
	// Group is the slug of the group it is posted in, when it is.
	Group string
	// TranslationOf links a text to the one it translates.
	TranslationOf *uuid.UUID
	Draft         bool
	// ArticleKind and Summary belong to articles.
	ArticleKind, Summary string
}

// Ask publishes a question, or keeps it as a draft.
func Ask(ctx context.Context, viewer community.Viewer, post Post) (uuid.UUID, error) {
	return create(ctx, viewer, Question, post)
}

// Write publishes an article, note, tutorial or teaching material, or keeps it as a draft.
func Write(ctx context.Context, viewer community.Viewer, post Post) (uuid.UUID, error) {
	return create(ctx, viewer, Article, post)
}

func create(ctx context.Context, viewer community.Viewer, kind string, post Post) (uuid.UUID, error) {
	var id uuid.UUID
	if err := viewer.May(community.CreateContent); err != nil {
		return id, err
	}
	err := db.Transaction(ctx, func(ctx context.Context) error {
		params := queries.CreateContentParams{
			Kind: kind, AuthorID: viewer.ID, LanguageCode: post.Language, Topic: post.Topic,
			Title: post.Title, Body: post.Body, Visibility: post.Visibility, Status: Published,
		}
		if post.Draft {
			params.Status = Draft
		}
		if err := place(ctx, viewer, post, &params); err != nil {
			return err
		}
		q := repository.Queries(ctx)
		row, err := q.CreateContent(ctx, params)
		if err != nil {
			return err
		}
		id = row.PublicID
		if kind == Question {
			err = q.CreateForumQuestion(ctx, row.ID)
		} else {
			err = q.CreateArticle(ctx, queries.CreateArticleParams{ContentID: row.ID, Kind: post.ArticleKind, Summary: post.Summary})
		}
		if err != nil || post.Draft {
			return err
		}
		return announce(ctx, row.ID)
	})
	return id, err
}

// place puts the post in its group and links it to what it translates.
func place(ctx context.Context, viewer community.Viewer, post Post, params *queries.CreateContentParams) error {
	q := repository.Queries(ctx)
	known, err := q.LanguageExists(ctx, post.Language)
	if err != nil {
		return err
	}
	if !known {
		return community.Invalid{Field: "language", Message: "This language is not known."}
	}
	if post.Group != "" {
		group, err := q.GetGroup(ctx, post.Group)
		if err != nil {
			return repository.Found(err, "community.groups")
		}
		standing, err := membership(ctx, group.ID, viewer.ID)
		if err != nil {
			return err
		}
		if standing != "active" {
			return community.ErrForbidden
		}
		params.GroupID = repository.ID(group.ID)
		// What is said in a private group stays in it.
		if group.Visibility == Private {
			params.Visibility = Private
		}
	}
	if post.TranslationOf != nil {
		original, err := Find(ctx, viewer, *post.TranslationOf)
		if err != nil {
			return err
		}
		params.TranslationOf = repository.ID(original.ID)
	}
	return nil
}

// announce does what follows the first publication of a text: the record, the badge and the mentions.
func announce(ctx context.Context, contentID int64) error {
	q := repository.Queries(ctx)
	row, err := q.GetContentByID(ctx, contentID)
	if err != nil {
		return err
	}
	verb := map[string]string{Question: "asked", Answer: "answered", Comment: "commented", Article: "published"}[row.Kind]
	if err := q.AddCommunityActivity(ctx, queries.AddCommunityActivityParams{
		ActorID: row.AuthorID, Verb: verb, ContentID: repository.ID(row.ID), GroupID: row.GroupID,
	}); err != nil {
		return err
	}
	switch row.Kind {
	case Question:
		err = reputation.Badge(ctx, row.AuthorID, reputation.FirstQuestion)
	case Answer:
		err = reputation.Badge(ctx, row.AuthorID, reputation.FirstAnswer)
	}
	if err != nil {
		return err
	}
	return mention(ctx, row)
}

// mention tells the members named in a text, if they may see it.
func mention(ctx context.Context, row queries.CommunityContent) error {
	for _, handle := range notify.Mentions(row.Title + " " + row.Body) {
		profile, err := repository.Queries(ctx).GetProfileByHandle(ctx, handle)
		if err != nil {
			if isMissing(err) {
				continue
			}
			return err
		}
		seen, err := canView(ctx, row.ID, profile.UserID)
		if err != nil {
			return err
		}
		if !seen {
			continue
		}
		if err := notify.Send(ctx, notify.Note{
			To: profile.UserID, From: row.AuthorID, Kind: notify.Mention, ContentID: row.ID,
		}); err != nil {
			return err
		}
	}
	return nil
}

// Reply answers a question, or comments on anything.
func Reply(ctx context.Context, viewer community.Viewer, to uuid.UUID, kind, body, language string) (uuid.UUID, error) {
	var id uuid.UUID
	if err := viewer.May(community.CreateContent); err != nil {
		return id, err
	}
	err := db.Transaction(ctx, func(ctx context.Context) error {
		target, err := Find(ctx, viewer, to)
		if err != nil {
			return err
		}
		if target.Status != Published {
			return community.ErrForbidden
		}
		if err := MayWriteIn(ctx, viewer, target); err != nil {
			return err
		}
		if kind == Answer && target.Kind != Question {
			return community.Invalid{Field: "content", Message: "Only questions take answers."}
		}
		root := target.ID
		if target.RootID.Valid {
			root = target.RootID.Int64
			thread, err := repository.Queries(ctx).GetContentByID(ctx, root)
			if err != nil {
				return err
			}
			if thread.Status != Published {
				return community.ErrForbidden
			}
		}
		if language == "" {
			language = target.LanguageCode
		}
		params := queries.CreateContentParams{
			Kind: kind, AuthorID: viewer.ID, RootID: repository.ID(root), GroupID: target.GroupID,
			LanguageCode: language, Topic: target.Topic, Body: body, Visibility: Public, Status: Published,
		}
		if err := place(ctx, viewer, Post{Language: language}, &params); err != nil {
			return err
		}
		q := repository.Queries(ctx)
		row, err := q.CreateContent(ctx, params)
		if err != nil {
			return err
		}
		id = row.PublicID
		note := notify.Note{To: target.AuthorID, From: viewer.ID, Kind: notify.Answer, ContentID: row.ID}
		if kind == Comment {
			note.Kind = notify.Comment
			if err := q.CreateComment(ctx, queries.CreateCommentParams{ContentID: row.ID, OnID: target.ID}); err != nil {
				return err
			}
		}
		if err := notify.Send(ctx, note); err != nil {
			return err
		}
		return announce(ctx, row.ID)
	})
	return id, err
}

// Change is new text for something already written.
type Change struct {
	Title, Body, Visibility, Topic, Summary string
}

// Edit rewrites the author's own text. The earlier text is kept, and any verification of it no longer applies.
func Edit(ctx context.Context, viewer community.Viewer, id uuid.UUID, change Change) error {
	return own(ctx, viewer, id, func(ctx context.Context, row queries.CommunityContent) error {
		if err := MayWriteIn(ctx, viewer, row); err != nil {
			return err
		}
		q := repository.Queries(ctx)
		if change.Title != row.Title || change.Body != row.Body {
			if err := q.SaveContentRevision(ctx, queries.SaveContentRevisionParams{
				ContentID: row.ID, Title: row.Title, Body: row.Body, EditedBy: viewer.ID,
			}); err != nil {
				return err
			}
			if err := q.RevokeAllVerifications(ctx, row.ID); err != nil {
				return err
			}
		}
		visibility := change.Visibility
		if row.GroupID.Valid {
			group, err := q.GetGroupByID(ctx, row.GroupID.Int64)
			if err != nil {
				return err
			}
			if group.Visibility == Private {
				visibility = Private
			}
		}
		if row.Kind == Article {
			if err := q.UpdateArticle(ctx, queries.UpdateArticleParams{ContentID: row.ID, Summary: change.Summary}); err != nil {
				return err
			}
		}
		if err := q.UpdateContent(ctx, queries.UpdateContentParams{
			ID: row.ID, Title: change.Title, Body: change.Body, Visibility: visibility, Topic: change.Topic,
		}); err != nil {
			return err
		}
		return community.Audit(ctx, viewer.ID, "content.edit", "content", row.ID, nil)
	})
}

// Publish puts a draft in front of others.
func Publish(ctx context.Context, viewer community.Viewer, id uuid.UUID) error {
	return own(ctx, viewer, id, func(ctx context.Context, row queries.CommunityContent) error {
		if row.Status != Draft {
			return nil
		}
		if err := MayWriteIn(ctx, viewer, row); err != nil {
			return err
		}
		if err := repository.Queries(ctx).SetContentStatus(ctx,
			queries.SetContentStatusParams{ID: row.ID, Status: Published}); err != nil {
			return err
		}
		if err := community.Audit(ctx, viewer.ID, "content.publish", "content", row.ID, nil); err != nil {
			return err
		}
		return announce(ctx, row.ID)
	})
}

// Delete takes the author's own text away from others. It stays in the database for the record.
func Delete(ctx context.Context, viewer community.Viewer, id uuid.UUID) error {
	return own(ctx, viewer, id, func(ctx context.Context, row queries.CommunityContent) error {
		if err := repository.Queries(ctx).SetContentStatus(ctx,
			queries.SetContentStatusParams{ID: row.ID, Status: Deleted}); err != nil {
			return err
		}
		return community.Audit(ctx, viewer.ID, "content.delete", "content", row.ID, nil)
	})
}

// own runs a change on content only its author may make. A deleted or removed text is closed to its author.
func own(ctx context.Context, viewer community.Viewer, id uuid.UUID,
	change func(context.Context, queries.CommunityContent) error,
) error {
	if err := viewer.May(community.CreateContent); err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		row, err := Find(ctx, viewer, id)
		if err != nil {
			return err
		}
		if row.AuthorID != viewer.ID || row.Status == Deleted || row.Status == Removed {
			return community.ErrForbidden
		}
		return change(ctx, row)
	})
}
