package content

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	"app/database/queries"
	"app/database/repository"
	"app/modules/community"
	"app/modules/dictionary"
)

// Author is who wrote something, as others see it. It never holds an e-mail address.
type Author struct {
	Handle string `json:"handle"`
	Name   string `json:"name"`
}

// View is a piece of content as the API shows it.
type View struct {
	ID         uuid.UUID `json:"id"`
	Kind       string    `json:"kind"`
	Title      string    `json:"title,omitempty"`
	Body       string    `json:"body"`
	Language   string    `json:"language"`
	Topic      string    `json:"topic"`
	Visibility string    `json:"visibility"`
	Status     string    `json:"status"`
	Author     Author    `json:"author"`
	Score      int64     `json:"score"`
	Likes      int64     `json:"likes"`
	Answers    int64     `json:"answers"`
	Verified   bool      `json:"verified"`
	Edited     bool      `json:"edited"`
	// Source says that this is what a member wrote, not reference knowledge.
	Source      string     `json:"source"`
	CreatedAt   time.Time  `json:"created_at"`
	PublishedAt *time.Time `json:"published_at"`
}

// SourceCommunity marks everything members write.
const SourceCommunity = "community"

// Thread is a question or article with what was said under it.
type Thread struct {
	View
	ArticleKind    string        `json:"article_kind,omitempty"`
	Summary        string        `json:"summary,omitempty"`
	AcceptedAnswer *uuid.UUID    `json:"accepted_answer_id,omitempty"`
	Replies        []View        `json:"answers,omitempty"`
	Comments       []CommentView `json:"comments"`
}

// CommentView is a comment and what it replies to.
type CommentView struct {
	View
	On uuid.UUID `json:"on"`
}

// views turns rows into what the API shows, reading each author once.
func views(ctx context.Context, rows []queries.CommunityContent) ([]View, error) {
	q := repository.Queries(ctx)
	authors := map[int64]Author{}
	found := make([]View, 0, len(rows))
	for _, row := range rows {
		author, known := authors[row.AuthorID]
		if !known {
			profile, err := q.GetProfile(ctx, row.AuthorID)
			switch {
			case err == nil:
				author = Author{Handle: profile.Handle, Name: profile.DisplayName}
			case !isMissing(err):
				return nil, err
			}
			authors[row.AuthorID] = author
		}
		counts, err := q.ContentCounts(ctx, row.ID)
		if err != nil {
			return nil, err
		}
		view := View{
			ID: row.PublicID, Kind: row.Kind, Title: row.Title, Body: row.Body, Language: row.LanguageCode,
			Topic: row.Topic, Visibility: row.Visibility, Status: row.Status, Author: author,
			Score: counts.Score, Likes: counts.Likes, Answers: counts.Answers,
			Verified: counts.Verifications > 0, Edited: counts.Edits > 0,
			Source: SourceCommunity, CreatedAt: row.CreatedAt,
		}
		if row.PublishedAt.Valid {
			view.PublishedAt = &row.PublishedAt.Time
		}
		found = append(found, view)
	}
	return found, nil
}

// Listing says which part of a list is wanted.
type Listing struct {
	Kind, Search, Topic, Group string
	Mine                       bool
	Page                       int
}

// List returns questions or articles: the public ones, a group's, or the viewer's own.
func List(ctx context.Context, viewer community.Viewer, want Listing) ([]View, error) {
	q := repository.Queries(ctx)
	skip := community.Skip(want.Page)
	var rows []queries.CommunityContent
	var err error
	switch {
	case want.Mine:
		if !viewer.SignedIn() {
			return nil, community.ErrSignIn
		}
		rows, err = q.ListOwnContent(ctx, queries.ListOwnContentParams{
			AuthorID: viewer.ID, Kind: want.Kind, Most: community.PageSize, Skip: skip,
		})
	case want.Group != "":
		group, missing := q.GetGroup(ctx, want.Group)
		if missing != nil {
			return nil, repository.Found(missing, "community.groups")
		}
		rows, err = q.ListGroupContent(ctx, queries.ListGroupContentParams{
			GroupID: group.ID, Kind: want.Kind, Viewer: viewer.ID, Most: community.PageSize, Skip: skip,
		})
	default:
		rows, err = q.ListPublicContent(ctx, queries.ListPublicContentParams{
			Kind: want.Kind, Pattern: pattern(want.Search), Topic: want.Topic, Most: community.PageSize, Skip: skip,
		})
	}
	if err != nil {
		return nil, err
	}
	return views(ctx, rows)
}

// pattern folds a search the way stored text is folded, and takes LIKE's wildcards literally.
func pattern(search string) string {
	if search == "" {
		return ""
	}
	if dictionary.ChosenLanguage(search, "") == dictionary.Arabic {
		return escapeLike(dictionary.NormalizeArabic(search))
	}
	return escapeLike(dictionary.NormalizeLatin(search))
}

// Show returns one question or article with its replies, as far as the viewer may read them.
func Show(ctx context.Context, viewer community.Viewer, kind string, id uuid.UUID) (Thread, error) {
	var thread Thread
	row, err := Read(ctx, viewer, id)
	if err != nil {
		return thread, err
	}
	if row.Kind != kind {
		return thread, community.Missing(table)
	}
	found, err := views(ctx, []queries.CommunityContent{row})
	if err != nil {
		return thread, err
	}
	thread.View = found[0]

	q := repository.Queries(ctx)
	if kind == Article {
		article, err := q.GetArticle(ctx, row.ID)
		if err != nil {
			return thread, err
		}
		thread.ArticleKind, thread.Summary = article.Kind, article.Summary
	} else if err := answers(ctx, viewer, row.ID, &thread); err != nil {
		return thread, err
	}
	if err := comments(ctx, viewer, row, &thread); err != nil {
		return thread, err
	}
	if row.Status == Published && row.Visibility != Private {
		err = q.CountView(ctx, row.ID)
	}
	return thread, err
}

func answers(ctx context.Context, viewer community.Viewer, questionID int64, thread *Thread) error {
	q := repository.Queries(ctx)
	rows, err := q.ListAnswers(ctx, queries.ListAnswersParams{RootID: questionID, Viewer: viewer.ID})
	if err != nil {
		return err
	}
	if thread.Replies, err = views(ctx, rows); err != nil {
		return err
	}
	question, err := q.GetForumQuestion(ctx, questionID)
	if err != nil {
		return err
	}
	for i, row := range rows {
		if question.AcceptedAnswerID.Valid && row.ID == question.AcceptedAnswerID.Int64 {
			thread.AcceptedAnswer = &thread.Replies[i].ID
		}
	}
	return nil
}

func comments(ctx context.Context, viewer community.Viewer, root queries.CommunityContent, thread *Thread) error {
	q := repository.Queries(ctx)
	rows, err := q.ListComments(ctx, queries.ListCommentsParams{RootID: root.ID, Viewer: viewer.ID})
	if err != nil {
		return err
	}
	// What each comment replies to is the root, an answer or an earlier comment, all of which are listed here.
	shown := map[int64]uuid.UUID{root.ID: root.PublicID}
	texts := make([]queries.CommunityContent, len(rows))
	for i, row := range rows {
		texts[i] = row.CommunityContent
		shown[row.CommunityContent.ID] = row.CommunityContent.PublicID
	}
	answers, err := q.ListAnswers(ctx, queries.ListAnswersParams{RootID: root.ID, Viewer: viewer.ID})
	if err != nil {
		return err
	}
	for _, answer := range answers {
		shown[answer.ID] = answer.PublicID
	}
	found, err := views(ctx, texts)
	if err != nil {
		return err
	}
	thread.Comments = []CommentView{}
	for i, view := range found {
		// A reply to something the viewer cannot see is left out with it.
		if on, ok := shown[rows[i].OnID]; ok {
			thread.Comments = append(thread.Comments, CommentView{View: view, On: on})
		}
	}
	return nil
}

func escapeLike(value string) string {
	return strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(value)
}
