// Package knowledge is what the platform vouches for, and how something gets there: a qualified person verifies it,
// sources are cited, and an editor accepts a proposal. Nothing a member or an AI writes is reference knowledge
// until then.
package knowledge

import (
	"context"
	"database/sql"
	"slices"
	"time"

	"github.com/google/uuid"
	"go.laravel.com/db"

	"app/database/queries"
	"app/database/repository"
	"app/models"
	"app/modules/community"
	"app/modules/community/content"
	"app/modules/community/notify"
	"app/modules/community/reputation"
)

// mayVouch checks that the viewer is qualified in the field. Editors and admins are, in every field.
func mayVouch(ctx context.Context, viewer community.Viewer, topic string) error {
	if err := viewer.May(community.Verify); err != nil {
		return err
	}
	if viewer.Can(community.Review) {
		return nil
	}
	fields, err := repository.Queries(ctx).ListExpertise(ctx, viewer.ID)
	if err != nil {
		return err
	}
	if !slices.Contains(fields, topic) && !slices.Contains(fields, "general") {
		return community.ErrForbidden
	}
	return nil
}

// Verify vouches for someone else's answer or article as it now reads.
func Verify(ctx context.Context, viewer community.Viewer, id uuid.UUID, note string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		row, err := content.Find(ctx, viewer, id)
		if err != nil {
			return err
		}
		if err := mayVouch(ctx, viewer, row.Topic); err != nil {
			return err
		}
		if err := content.MayWriteIn(ctx, viewer, row); err != nil {
			return err
		}
		if row.AuthorID == viewer.ID || row.Status != content.Published || row.Visibility == content.Private ||
			(row.Kind != content.Answer && row.Kind != content.Article) {
			return community.ErrForbidden
		}
		added, err := repository.Queries(ctx).AddVerification(ctx, queries.AddVerificationParams{
			ContentID: row.ID, VerifiedBy: viewer.ID, Note: note,
		})
		if err != nil || added == 0 {
			return err
		}
		if err := community.Audit(ctx, viewer.ID, "content.verify", "content", row.ID, nil); err != nil {
			return err
		}
		if err := reputation.Add(ctx, reputation.Event{
			For: row.AuthorID, From: viewer.ID, ContentID: row.ID, Kind: reputation.Verified,
		}); err != nil {
			return err
		}
		if err := reputation.Badge(ctx, row.AuthorID, reputation.VerifiedContributor); err != nil {
			return err
		}
		return notify.Send(ctx, notify.Note{To: row.AuthorID, From: viewer.ID, Kind: notify.Verified, ContentID: row.ID})
	})
}

// Unverify withdraws the viewer's own verification.
func Unverify(ctx context.Context, viewer community.Viewer, id uuid.UUID) error {
	if err := viewer.May(community.Verify); err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		row, err := content.Find(ctx, viewer, id)
		if err != nil {
			return err
		}
		removed, err := repository.Queries(ctx).RevokeVerification(ctx, queries.RevokeVerificationParams{
			ContentID: row.ID, VerifiedBy: viewer.ID,
		})
		if err != nil || removed == 0 {
			return err
		}
		return community.Audit(ctx, viewer.ID, "content.unverify", "content", row.ID, nil)
	})
}

// Source is a book, article, site or person something was taken from.
type Source struct {
	Kind, Title, Author, URL, Locator, Quote string
}

// Citation is a source as cited by one text.
type Citation struct {
	Kind    string `json:"kind"`
	Title   string `json:"title"`
	Author  string `json:"author,omitempty"`
	URL     string `json:"url,omitempty"`
	Locator string `json:"locator,omitempty"`
	Quote   string `json:"quote,omitempty"`
}

func createSource(ctx context.Context, source Source) (int64, error) {
	return repository.Queries(ctx).CreateSource(ctx, queries.CreateSourceParams{
		Kind: source.Kind, Title: source.Title, Author: source.Author, Url: repository.Text(source.URL),
	})
}

// Cite adds a source to a question, answer or article, by its author or by someone who may vouch for it.
func Cite(ctx context.Context, viewer community.Viewer, id uuid.UUID, source Source) error {
	if err := viewer.May(community.CreateContent); err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		row, err := content.Find(ctx, viewer, id)
		if err != nil {
			return err
		}
		if row.Status == content.Deleted || row.Status == content.Removed || row.Kind == content.Comment {
			return community.ErrForbidden
		}
		if err := content.MayWriteIn(ctx, viewer, row); err != nil {
			return err
		}
		if row.AuthorID != viewer.ID {
			if err := mayVouch(ctx, viewer, row.Topic); err != nil {
				return err
			}
		}
		sourceID, err := createSource(ctx, source)
		if err != nil {
			return err
		}
		if err := repository.Queries(ctx).CiteContent(ctx, queries.CiteContentParams{
			SourceID: sourceID, ContentID: row.ID, Locator: source.Locator, Quote: source.Quote, AddedBy: viewer.ID,
		}); err != nil {
			return err
		}
		return community.Audit(ctx, viewer.ID, "content.cite", "content", row.ID, nil)
	})
}

// Citations lists the sources of a text the viewer can read.
func Citations(ctx context.Context, viewer community.Viewer, id uuid.UUID) ([]Citation, error) {
	row, err := content.Read(ctx, viewer, id)
	if err != nil {
		return nil, err
	}
	rows, err := repository.Queries(ctx).ListContentCitations(ctx, row.ID)
	if err != nil {
		return nil, err
	}
	found := make([]Citation, len(rows))
	for i, c := range rows {
		found[i] = Citation{Kind: c.Kind, Title: c.Title, Author: c.Author, URL: c.Url.String, Locator: c.Locator, Quote: c.Quote}
	}
	return found, nil
}

// CiteArticle adds a source to a reference article; editors only.
func CiteArticle(ctx context.Context, viewer community.Viewer, id uuid.UUID, source Source) error {
	if err := viewer.May(community.Review); err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		q := repository.Queries(ctx)
		row, err := q.GetKnowledgeArticle(ctx, id)
		if err != nil {
			return repository.Found(err, "knowledge.articles")
		}
		sourceID, err := createSource(ctx, source)
		if err != nil {
			return err
		}
		if err := q.CiteArticle(ctx, queries.CiteArticleParams{
			SourceID: sourceID, ArticleID: row.ID, Locator: source.Locator, Quote: source.Quote, AddedBy: viewer.ID,
		}); err != nil {
			return err
		}
		return community.Audit(ctx, viewer.ID, "article.cite", "article", row.ID, nil)
	})
}

// Proposal is a member's offer to improve the reference knowledge.
type Proposal struct {
	ID       uuid.UUID  `json:"id"`
	Kind     string     `json:"kind"`
	Entry    int64      `json:"entry_id,omitempty"`
	Content  *uuid.UUID `json:"content_id,omitempty"`
	Language string     `json:"language"`
	Body     string     `json:"body"`
	Status   string     `json:"status"`
	Created  time.Time  `json:"created_at"`
}

// NewProposal is what a member puts forward. It points at a dictionary entry, a community text, or neither.
type NewProposal struct {
	Kind, Language, Body string
	Entry                int64
	Content              *uuid.UUID
}

// Propose puts something before the editors. It changes nothing by itself.
func Propose(ctx context.Context, viewer community.Viewer, form NewProposal) (uuid.UUID, error) {
	var id uuid.UUID
	if err := viewer.May(community.CreateContent); err != nil {
		return id, err
	}
	q := repository.Queries(ctx)
	params := queries.CreateProposalParams{
		Kind: form.Kind, ProposedBy: viewer.ID, LanguageCode: form.Language, Body: form.Body,
	}
	known, err := q.LanguageExists(ctx, form.Language)
	if err != nil {
		return id, err
	}
	if !known {
		return id, community.Invalid{Field: "language", Message: "This language is not known."}
	}
	if form.Entry != 0 {
		entry, err := q.GetEntry(ctx, form.Entry)
		if err != nil {
			return id, repository.Found(err, "lexicon.entries")
		}
		if entry.Hidden {
			return id, community.Missing("lexicon.entries")
		}
		params.EntryID = repository.ID(form.Entry)
	}
	if form.Content != nil {
		row, err := content.Find(ctx, viewer, *form.Content)
		if err != nil {
			return id, err
		}
		if row.Status != content.Published || row.Visibility != content.Public {
			return id, community.Invalid{Field: "content_id", Message: "Only public texts can be proposed."}
		}
		params.ContentID = repository.ID(row.ID)
	}
	if form.Kind == "article" && !params.ContentID.Valid {
		return id, community.Invalid{Field: "content_id", Message: "Say which text should become an article."}
	}
	created, err := q.CreateProposal(ctx, params)
	return created.PublicID, err
}

// Pending lists what waits for an editor.
func Pending(ctx context.Context, viewer community.Viewer) ([]Proposal, error) {
	if err := viewer.May(community.Review); err != nil {
		return nil, err
	}
	q := repository.Queries(ctx)
	rows, err := q.ListPendingProposals(ctx)
	if err != nil {
		return nil, err
	}
	found := make([]Proposal, len(rows))
	for i, row := range rows {
		found[i] = Proposal{
			ID: row.PublicID, Kind: row.Kind, Entry: row.EntryID.Int64, Language: row.LanguageCode,
			Body: row.Body, Status: row.Status, Created: row.CreatedAt,
		}
		if row.ContentID.Valid {
			text, err := q.GetContentByID(ctx, row.ContentID.Int64)
			if err != nil {
				return nil, err
			}
			found[i].Content = &text.PublicID
		}
	}
	return found, nil
}

// Decide accepts or rejects a proposal. Nobody decides their own. An accepted "article" becomes reference
// knowledge: a copy of the text and its sources.
func Decide(ctx context.Context, viewer community.Viewer, id uuid.UUID, accept bool, note string) error {
	if err := viewer.May(community.Review); err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		q := repository.Queries(ctx)
		proposal, err := q.LockProposal(ctx, id)
		if err != nil {
			return repository.Found(err, "knowledge.proposals")
		}
		if proposal.Status != "pending" || proposal.ProposedBy == viewer.ID {
			return community.ErrForbidden
		}
		status := "rejected"
		if accept {
			status = "accepted"
		}
		if err := q.DecideProposal(ctx, queries.DecideProposalParams{
			ID: proposal.ID, Status: status, ReviewedBy: repository.ID(viewer.ID), ReviewNote: note,
		}); err != nil {
			return err
		}
		if accept && proposal.Kind == "article" {
			if err := publishArticle(ctx, viewer, proposal); err != nil {
				return err
			}
		}
		if err := community.Audit(ctx, viewer.ID, "proposal."+status, "proposal", proposal.ID, nil); err != nil {
			return err
		}
		if accept {
			if err := reputation.Add(ctx, reputation.Event{
				For: proposal.ProposedBy, From: viewer.ID, ProposalID: proposal.ID, Kind: reputation.ProposalAccepted,
			}); err != nil {
				return err
			}
		}
		return notify.Send(ctx, notify.Note{To: proposal.ProposedBy, From: viewer.ID, Kind: notify.ProposalReviewed})
	})
}

func publishArticle(ctx context.Context, viewer community.Viewer, proposal queries.KnowledgeProposal) error {
	q := repository.Queries(ctx)
	text, err := q.GetContentByID(ctx, proposal.ContentID.Int64)
	if err != nil {
		return err
	}
	// It may have been withdrawn since it was proposed; and an editor does not publish their own words.
	if text.Status != content.Published || text.Visibility != content.Public || text.AuthorID == viewer.ID {
		return community.ErrForbidden
	}
	article, err := q.PublishKnowledgeArticle(ctx, queries.PublishKnowledgeArticleParams{
		ContentID: text.ID, Publisher: viewer.ID, ProposalID: proposal.ID,
	})
	if err != nil {
		return err
	}
	return q.CopyCitations(ctx, queries.CopyCitationsParams{ContentID: text.ID, ArticleID: article.ID})
}

// Article is reference knowledge as the API shows it.
type Article struct {
	ID        uuid.UUID  `json:"id"`
	Version   int32      `json:"version"`
	Language  string     `json:"language"`
	Topic     string     `json:"topic"`
	Title     string     `json:"title"`
	Body      string     `json:"body"`
	Status    string     `json:"status"`
	Source    string     `json:"source"`
	Citations []Citation `json:"citations,omitempty"`
	Published time.Time  `json:"published_at"`
}

func article(row queries.KnowledgeArticle) Article {
	return Article{
		ID: row.PublicID, Version: row.Version, Language: row.LanguageCode, Topic: row.Topic, Title: row.Title,
		Body: row.Body, Status: row.Status, Source: "reference", Published: row.CreatedAt,
	}
}

// Articles lists the reference articles, newest first.
func Articles(ctx context.Context, page int) ([]Article, error) {
	rows, err := repository.Queries(ctx).ListKnowledgeArticles(ctx, queries.ListKnowledgeArticlesParams{
		Most: community.PageSize, Skip: community.Skip(page),
	})
	if err != nil {
		return nil, err
	}
	found := make([]Article, len(rows))
	for i, row := range rows {
		found[i] = article(queries.KnowledgeArticle(row))
	}
	return found, nil
}

// ReadArticle returns one reference article with its sources. A withdrawn one is only there for editors.
func ReadArticle(ctx context.Context, viewer community.Viewer, id uuid.UUID) (Article, error) {
	q := repository.Queries(ctx)
	row, err := q.GetKnowledgeArticle(ctx, id)
	if err != nil {
		return Article{}, repository.Found(err, "knowledge.articles")
	}
	if row.Status != "published" && !viewer.Can(community.Review) {
		return Article{}, community.Missing("knowledge.articles")
	}
	found := article(row)
	rows, err := q.ListArticleCitations(ctx, row.ID)
	if err != nil {
		return Article{}, err
	}
	for _, c := range rows {
		found.Citations = append(found.Citations,
			Citation{Kind: c.Kind, Title: c.Title, Author: c.Author, URL: c.Url.String, Locator: c.Locator, Quote: c.Quote})
	}
	return found, nil
}

// Withdraw takes a reference article back, every version of it.
func Withdraw(ctx context.Context, viewer community.Viewer, id uuid.UUID, reason string) error {
	if err := viewer.May(community.Review); err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		q := repository.Queries(ctx)
		row, err := q.GetKnowledgeArticle(ctx, id)
		if err != nil {
			return repository.Found(err, "knowledge.articles")
		}
		if _, err := q.WithdrawKnowledgeArticle(ctx, queries.WithdrawKnowledgeArticleParams{
			ContentID: row.ContentID, WithdrawnBy: viewer.ID, Reason: reason,
		}); err != nil {
			return err
		}
		return community.Audit(ctx, viewer.ID, "article.withdraw", "article", row.ID, map[string]any{"reason": reason})
	})
}

// review is how one kind of linguistic data is marked, and the field one must know to mark it.
type review struct {
	topic string
	mark  func(context.Context, *queries.Queries, int64, string, sql.NullInt64, int64) (int64, error)
}

var reviews = map[string]review{
	"root": {"morphology", func(ctx context.Context, q *queries.Queries, id int64, status string, source sql.NullInt64, by int64) (int64, error) {
		return q.ReviewRoot(ctx, queries.ReviewRootParams{ID: id, Status: status, SourceID: source, Reviewer: by})
	}},
	"pattern": {"morphology", func(ctx context.Context, q *queries.Queries, id int64, status string, source sql.NullInt64, by int64) (int64, error) {
		return q.ReviewPattern(ctx, queries.ReviewPatternParams{ID: id, Status: status, SourceID: source, Reviewer: by})
	}},
	"entry_morphology": {"morphology", func(ctx context.Context, q *queries.Queries, id int64, status string, source sql.NullInt64, by int64) (int64, error) {
		return q.ReviewEntryMorphology(ctx, queries.ReviewEntryMorphologyParams{ID: id, Status: status, SourceID: source, Reviewer: by})
	}},
	"conjugation": {"morphology", func(ctx context.Context, q *queries.Queries, id int64, status string, source sql.NullInt64, by int64) (int64, error) {
		return q.ReviewConjugation(ctx, queries.ReviewConjugationParams{ID: id, Status: status, SourceID: source, Reviewer: by})
	}},
	"rule": {"grammar", func(ctx context.Context, q *queries.Queries, id int64, status string, source sql.NullInt64, by int64) (int64, error) {
		return q.ReviewRule(ctx, queries.ReviewRuleParams{ID: id, Status: status, SourceID: source, Reviewer: by})
	}},
	"analysis": {"grammar", func(ctx context.Context, q *queries.Queries, id int64, status string, source sql.NullInt64, by int64) (int64, error) {
		return q.ReviewAnalysis(ctx, queries.ReviewAnalysisParams{ID: id, Status: status, SourceID: source, Reviewer: by})
	}},
	"relation": {"lexicon", func(ctx context.Context, q *queries.Queries, id int64, status string, source sql.NullInt64, by int64) (int64, error) {
		return q.ReviewRelation(ctx, queries.ReviewRelationParams{ID: id, Status: status, SourceID: source, Reviewer: by})
	}},
	"example": {"lexicon", func(ctx context.Context, q *queries.Queries, id int64, status string, source sql.NullInt64, by int64) (int64, error) {
		return q.ReviewExample(ctx, queries.ReviewExampleParams{ID: id, Status: status, SourceID: source, Reviewer: by})
	}},
}

// mayDecideRelation keeps what the public dictionary shows in an admin's hands: a verified relation is shown there, so
// only an account of the admin kind may verify or reject one. Grants of permission groups do not count.
func mayDecideRelation(ctx context.Context, viewerID int64) error {
	accounts, err := db.Select[struct{ Role models.Role }](ctx, "SELECT role FROM identity.users WHERE id = ?", viewerID)
	if err != nil {
		return err
	}
	if len(accounts) == 1 && (models.User{Role: accounts[0].Role}).CanEdit() {
		return nil
	}
	return community.ErrForbidden
}

// ReviewData marks a root, pattern, conjugation, rule, analysis, relation or example as verified or rejected,
// optionally with the source it was checked against. Relations also answer to mayDecideRelation.
func ReviewData(ctx context.Context, viewer community.Viewer, kind string, id int64, status string, source *Source) error {
	chosen, ok := reviews[kind]
	if !ok {
		return community.Missing("knowledge")
	}
	if err := mayVouch(ctx, viewer, chosen.topic); err != nil {
		return err
	}
	return db.Transaction(ctx, func(ctx context.Context) error {
		if kind == "relation" {
			if err := mayDecideRelation(ctx, viewer.ID); err != nil {
				return err
			}
		}
		var sourceID sql.NullInt64
		if source != nil {
			created, err := createSource(ctx, *source)
			if err != nil {
				return err
			}
			sourceID = repository.ID(created)
		}
		changed, err := chosen.mark(ctx, repository.Queries(ctx), id, status, sourceID, viewer.ID)
		if err != nil {
			return err
		}
		if changed == 0 {
			return community.Missing(kind)
		}
		return community.Audit(ctx, viewer.ID, "data."+status, kind, id, nil)
	})
}
