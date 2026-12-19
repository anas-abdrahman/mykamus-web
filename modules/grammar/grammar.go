// Package grammar keeps the sentences of nahwu: each Arabic sentence fully voweled with its translation, the i'rab of
// each of its words, and the teachers' reviews. The nahwu engine fills a draft of the i'rab; teachers correct it, and
// a sentence reaches learners only when models.ApprovalsToPublish teachers have approved it. The engine never
// publishes.
package grammar

import (
	"context"
	"errors"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/database/tables"
	"app/models"
	"app/modules/linguistics/arabic"
	"app/modules/linguistics/arabic/nahwu"
)

// ErrEmptySentence is a sentence without its Arabic or its Malay translation.
var ErrEmptySentence = errors.New("grammar: a sentence needs its Arabic and its Malay translation")

// NewSentence is what a teacher writes to add a sentence.
type NewSentence struct {
	Text          string
	TranslationMs string
	TranslationEn string
	Level         int
	Source        models.SentenceSource
}

// WordIrab is a teacher's i'rab of one part of a sentence.
type WordIrab struct {
	Position int
	WordType models.GrammarWordType
	Role     models.GrammarRole
	State    models.CaseState
	Sign     models.CaseSign
	SignKind models.SignKind
	IrabText string
}

// sentenceRow and wordRow are a sentence and a word as they are stored.
type sentenceRow struct {
	ID            int64
	Text          string
	TranslationMs string
	TranslationEn *string
	Level         int
	Source        string
	ReviewStatus  string
	CreatedAt     time.Time
}

type wordRow struct {
	ID       int64
	Position int
	Text     string
	EntryID  *int64
	WordType string
	Role     *string
	State    *string
	Sign     *string
	SignKind *string
	IrabText string
	Origin   string
}

func sentences() *db.Query {
	return db.Table(tables.Sentences).Select("id", "text", "translation_ms", "translation_en", "level", "source",
		"review_status", "created_at")
}

// Create keeps a sentence a teacher wrote, with the i'rab the nahwu engine suggests for each of its parts as a draft.
func Create(ctx context.Context, sentence NewSentence, author models.User, suggest *nahwu.Engine) (int64, error) {
	sentence.Text, sentence.TranslationMs = strings.TrimSpace(sentence.Text), strings.TrimSpace(sentence.TranslationMs)
	if sentence.Text == "" || sentence.TranslationMs == "" {
		return 0, ErrEmptySentence
	}
	suggested := suggest.Analyze(sentence.Text)
	return db.TransactionValue(ctx, func(ctx context.Context) (int64, error) {
		id, err := db.Table(tables.Sentences).InsertGetID(ctx, db.Values{
			"text": sentence.Text, "text_plain": plain(sentence.Text), "translation_ms": sentence.TranslationMs,
			"translation_en": nullable(strings.TrimSpace(sentence.TranslationEn)), "level": sentence.Level,
			"source": sentence.Source, "origin": models.OriginPerson, "created_by": author.ID,
		})
		if err != nil {
			return 0, err
		}
		rows := make([]db.Values, len(suggested.Readings))
		for index, reading := range suggested.Readings {
			rows[index] = db.Values{
				"sentence_id": id, "position": index + 1, "text": reading.Text,
				"word_type": reading.Features[nahwu.FeatureWordType],
				"role":      nullable(reading.Features[nahwu.FeatureRole]),
				"state":     nullable(reading.Features[nahwu.FeatureState]),
				"sign":      nullable(reading.Features[nahwu.FeatureSign]),
				"irab_text": reading.Features[nahwu.FeatureIrab], "origin": models.OriginRule,
			}
		}
		if len(rows) > 0 {
			if err := db.Table(tables.SentenceWords).Insert(ctx, rows...); err != nil {
				return 0, err
			}
		}
		return id, nil
	})
}

// Find is a sentence with its words and how many teachers approved it.
func Find(ctx context.Context, id int64) (models.Sentence, error) {
	row, err := sentences().WhereEq("id", id).First[sentenceRow](ctx)
	if err != nil {
		return models.Sentence{}, err
	}
	found, err := withApprovals(ctx, []sentenceRow{row})
	if err != nil {
		return models.Sentence{}, err
	}
	words, err := db.Table(tables.SentenceWords).Select("id", "position", "text", "entry_id", "word_type", "role",
		"state", "sign", "sign_kind", "irab_text", "origin").WhereEq("sentence_id", id).OrderBy("position").Get[wordRow](ctx)
	if err != nil {
		return models.Sentence{}, err
	}
	found[0].Words = make([]models.SentenceWord, len(words))
	for index, word := range words {
		found[0].Words[index] = word.toModel()
	}
	return found[0], nil
}

// Published is a sentence learners may read: one teachers approved. Any other is not found.
func Published(ctx context.Context, id int64) (models.Sentence, error) {
	sentence, err := Find(ctx, id)
	if err == nil && sentence.ReviewStatus != models.ReviewVerified {
		return models.Sentence{}, &db.NotFoundError{Table: tables.Sentences}
	}
	return sentence, err
}

// List is the sentences in a review status, at a level when level is not 0, the latest first.
func List(ctx context.Context, status models.ReviewStatus, level int, most int) ([]models.Sentence, error) {
	query := sentences().WhereEq("review_status", status)
	if level != 0 {
		query = query.WhereEq("level", level)
	}
	rows, err := query.OrderByDesc("id").Limit(most).Get[sentenceRow](ctx)
	if err != nil {
		return nil, err
	}
	return withApprovals(ctx, rows)
}

// Reviews are what teachers decided of a sentence, the earliest first.
func Reviews(ctx context.Context, id int64) ([]models.IrabReview, error) {
	return db.Table(tables.IrabReviews+" AS review").
		Join(tables.Users+" AS reviewer", "reviewer.id", "=", "review.reviewer_id").
		Select("review.reviewer_id", "reviewer.name AS reviewer_name", "review.decision", "review.note",
			"review.created_at").
		WhereEq("review.sentence_id", id).OrderBy("review.id").Get[models.IrabReview](ctx)
}

// SaveIrab keeps a teacher's i'rab of a sentence's words. A changed i'rab has not been reviewed, so the reviews are
// cleared and the sentence is unverified again.
func SaveIrab(ctx context.Context, id int64, words []WordIrab) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := sentences().WhereEq("id", id).LockForUpdate().Value[int64](ctx, "id"); err != nil {
			return err
		}
		for _, word := range words {
			if _, err := db.Table(tables.SentenceWords).WhereEq("sentence_id", id).WhereEq("position", word.Position).
				Update(ctx, db.Values{
					"word_type": word.WordType, "role": nullable(string(word.Role)),
					"state": nullable(string(word.State)), "sign": nullable(string(word.Sign)),
					"sign_kind": nullable(string(word.SignKind)), "irab_text": strings.TrimSpace(word.IrabText),
					"origin": models.OriginPerson,
				}); err != nil {
				return err
			}
		}
		if _, err := db.Table(tables.IrabReviews).WhereEq("sentence_id", id).Delete(ctx); err != nil {
			return err
		}
		return setStatus(ctx, id, models.ReviewUnverified, nil)
	})
}

// Review keeps what a teacher decided of a sentence's i'rab, replacing what they decided before. A rejection sends the
// sentence back; the approval that brings it to models.ApprovalsToPublish publishes it.
func Review(ctx context.Context, id int64, reviewer models.User, decision models.ReviewDecision, note string) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		if _, err := sentences().WhereEq("id", id).LockForUpdate().Value[int64](ctx, "id"); err != nil {
			return err
		}
		if _, err := db.Table(tables.IrabReviews).Upsert(ctx, []db.Values{{
			"sentence_id": id, "reviewer_id": reviewer.ID, "decision": decision, "note": strings.TrimSpace(note),
			"created_at": time.Now(),
		}}, []string{"sentence_id", "reviewer_id"}, []string{"decision", "note", "created_at"}); err != nil {
			return err
		}
		if decision == models.DecisionReject {
			return setStatus(ctx, id, models.ReviewRejected, &reviewer)
		}
		approvals, err := db.Table(tables.IrabReviews).WhereEq("sentence_id", id).
			WhereEq("decision", models.DecisionApprove).Count(ctx)
		if err != nil {
			return err
		}
		if approvals >= models.ApprovalsToPublish {
			return setStatus(ctx, id, models.ReviewVerified, &reviewer)
		}
		return setStatus(ctx, id, models.ReviewUnverified, nil)
	})
}

// setStatus sets a sentence's review status, with who decided it when it is decided.
func setStatus(ctx context.Context, id int64, status models.ReviewStatus, decider *models.User) error {
	values := db.Values{"review_status": status, "verified_by": nil, "verified_at": nil, "updated_at": time.Now()}
	if decider != nil {
		values["verified_by"], values["verified_at"] = decider.ID, time.Now()
	}
	_, err := db.Table(tables.Sentences).WhereEq("id", id).Update(ctx, values)
	return err
}

// withApprovals gives each stored sentence how many teachers approved it.
func withApprovals(ctx context.Context, rows []sentenceRow) ([]models.Sentence, error) {
	found := make([]models.Sentence, len(rows))
	ids := make([]int64, len(rows))
	for index, row := range rows {
		found[index], ids[index] = row.toModel(), row.ID
	}
	if len(ids) == 0 {
		return found, nil
	}
	type approvalCount struct {
		SentenceID int64
		Approvals  int
	}
	counts, err := db.Table(tables.IrabReviews).Select("sentence_id").SelectRaw("count(*) AS approvals").
		WhereIn("sentence_id", ids).WhereEq("decision", models.DecisionApprove).GroupBy("sentence_id").
		Get[approvalCount](ctx)
	if err != nil {
		return nil, err
	}
	bySentence := map[int64]int{}
	for _, count := range counts {
		bySentence[count.SentenceID] = count.Approvals
	}
	for index := range found {
		found[index].Approvals = bySentence[found[index].ID]
	}
	return found, nil
}

func (row sentenceRow) toModel() models.Sentence {
	return models.Sentence{ID: row.ID, Text: row.Text, TranslationMs: row.TranslationMs,
		TranslationEn: valueOf(row.TranslationEn), Level: row.Level, Source: models.SentenceSource(row.Source),
		ReviewStatus: models.ReviewStatus(row.ReviewStatus), Words: []models.SentenceWord{}, CreatedAt: row.CreatedAt}
}

func (row wordRow) toModel() models.SentenceWord {
	return models.SentenceWord{ID: row.ID, Position: row.Position, Text: row.Text, EntryID: row.EntryID,
		WordType: models.GrammarWordType(row.WordType), Role: models.GrammarRole(valueOf(row.Role)),
		State: models.CaseState(valueOf(row.State)), Sign: models.CaseSign(valueOf(row.Sign)),
		SignKind: models.SignKind(valueOf(row.SignKind)), IrabText: row.IrabText, Origin: models.Origin(row.Origin)}
}

// plain is a sentence without its marks, for search.
func plain(text string) string {
	return strings.Map(func(character rune) rune {
		if arabic.IsIgnorable(character) {
			return -1
		}
		return character
	}, text)
}

// nullable stores an empty value as NULL.
func nullable(value string) any {
	if value == "" {
		return nil
	}
	return value
}

// valueOf is a stored value, or empty for NULL.
func valueOf(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}

// Explanations are the Malay notes the engine gives of each part of a sentence, mistakes included, keyed by position,
// for the teacher who checks its i'rab.
func Explanations(suggest *nahwu.Engine, text string) map[int][]string {
	result := suggest.Analyze(text)
	notes := map[int][]string{}
	for index, reading := range result.Readings {
		for _, finding := range result.Findings {
			if finding.Span == reading.Span {
				notes[index+1] = append(notes[index+1], finding.Explanation)
			}
		}
	}
	return notes
}
