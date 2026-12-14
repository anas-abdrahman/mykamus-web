package senses

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"

	"go.laravel.com/db"

	"app/models"
	"app/modules/community"
	"app/modules/dictionary"
	"app/modules/dictionary/editorial"
	"app/services"
)

// An admin reviews the words the rules grouped: two senses that say the same thing become one (Merge), senses that are
// rightly apart are kept (Keep), and an entry that is another word leaves the group (Separate). Each decision is a
// person's: the rules leave it alone when they run again, and it is written in the audit log. A merge changes what
// the dictionary says, so it is published as editions, the way any correction is, and the apps learn of it.

// Errors an admin is told of.
var (
	ErrNotInGroup  = errors.New("These entries are not senses of one word any more. Reload the page.")
	ErrMergeItself = errors.New("Choose another sense to merge into.")
)

// ReviewSense is one sense of a word waiting for review.
type ReviewSense struct {
	ID       int64  `json:"id"`
	Position int    `json:"position"`
	Arabic   string `json:"arabic"`
	Form     string `json:"form,omitempty"`
	Malay    string `json:"malay"`
	English  string `json:"english"`
	Phrases  int    `json:"phrases"`
	Slug     string `json:"slug"`
	HasDraft bool   `json:"has_draft,omitempty"`
}

// ReviewGroup is a word the rules grouped and no person has decided on.
type ReviewGroup struct {
	Main   int64         `json:"main"`
	Kind   string        `json:"kind"`
	Senses []ReviewSense `json:"senses"`
}

// KindOf says how the meanings of senses meet: Overlapping, Distinct or Mixed.
func KindOf(senses []Entry) string { return kindOf(senses, false) }

// Queue lists the words waiting for review, of every kind: the most used first (by the phrases built on them), so
// what readers meet most is reviewed first.
func Queue(ctx context.Context, words *dictionary.Dictionary) ([]ReviewGroup, error) {
	mains, err := db.Select[struct{ MainEntryID int64 }](ctx, `SELECT main_entry_id FROM lexicon.entries
WHERE main_entry_id IS NOT NULL AND NOT hidden
GROUP BY main_entry_id HAVING bool_or(grouping_origin = 'rule') AND count(*) > 1`)
	if err != nil {
		return nil, fmt.Errorf("read the groups waiting: %w", err)
	}
	withDrafts, err := editorial.EntriesWithDrafts(ctx)
	if err != nil {
		return nil, err
	}
	groups := make([]ReviewGroup, 0, len(mains))
	for _, row := range mains {
		senses := words.SensesOf(row.MainEntryID)
		if len(senses) < 2 {
			continue
		}
		group := ReviewGroup{Main: row.MainEntryID}
		compared := make([]Entry, len(senses))
		for index, sense := range senses {
			entry := words.Find(sense.ID)
			group.Senses = append(group.Senses, ReviewSense{
				ID: sense.ID, Position: sense.Position, Arabic: entry.Arabic, Form: sense.Form, Malay: sense.Malay,
				English: sense.English, Phrases: len(words.PhrasesOf(sense.ID)), Slug: sense.Slug,
				HasDraft: withDrafts[sense.ID],
			})
			compared[index] = Entry{ID: sense.ID, Malay: sense.Malay, English: sense.English}
		}
		group.Kind = KindOf(compared)
		groups = append(groups, group)
	}
	slices.SortStableFunc(groups, func(a, b ReviewGroup) int {
		return cmp.Or(cmp.Compare(phrasesOf(b), phrasesOf(a)), cmp.Compare(a.Main, b.Main))
	})
	return groups, nil
}

func phrasesOf(group ReviewGroup) int {
	total := 0
	for _, sense := range group.Senses {
		total += sense.Phrases
	}
	return total
}

// Keep records that the senses of a word are rightly apart: the group leaves the queue as it is.
func Keep(ctx context.Context, admin models.User, main int64) error {
	return db.Transaction(ctx, func(ctx context.Context) error {
		members, err := groupOfMain(ctx, main)
		if err != nil {
			return err
		}
		if len(members) < 2 {
			return ErrNotInGroup
		}
		if _, err := db.Exec(ctx, `UPDATE lexicon.entries SET grouping_origin = 'person', updated_at = now()
WHERE main_entry_id = ?`, main); err != nil {
			return err
		}
		return community.Audit(ctx, admin.ID, "senses.keep", "entry", main, map[string]any{"senses": members})
	})
}

// Separate takes an entry out of the word it was grouped under: it is another word. The senses left are numbered
// again; a word left with one sense is no group.
func Separate(ctx context.Context, admin models.User, id int64) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		main, err := mainOf(ctx, id)
		if err != nil {
			return err
		}
		members, err := groupOfMain(ctx, main)
		if err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `UPDATE lexicon.entries SET main_entry_id = NULL, sense_position = NULL,
grouping_origin = 'person', updated_at = now() WHERE id = ?`, id); err != nil {
			return err
		}
		if err := renumber(ctx, slices.DeleteFunc(members, func(member int64) bool { return member == id })); err != nil {
			return err
		}
		return community.Audit(ctx, admin.ID, "senses.separate", "entry", id, map[string]any{"word": main})
	})
	if err != nil {
		return err
	}
	return services.From(ctx).Dictionary.Refresh(ctx)
}

// Merge folds one sense into another of the same word: it says the same thing. The sense kept gets the other's
// meanings it lacked, its related forms, plurals and examples; the other is hidden, pointing at it, and what pointed
// at it (phrases, word lists, practice) points at the sense kept. Both changes are published as editions.
func Merge(ctx context.Context, admin models.User, keep, other int64) error {
	if keep == other {
		return ErrMergeItself
	}
	mainOfKeep, err := mainOf(ctx, keep)
	if err != nil {
		return err
	}
	if mainOfOther, err := mainOf(ctx, other); err != nil || mainOfOther != mainOfKeep {
		return ErrNotInGroup
	}
	for _, id := range []int64{keep, other} {
		if _, open, err := editorial.OpenRevisionOf(ctx, id); err != nil {
			return err
		} else if open {
			return editorial.ErrHasDraft
		}
	}
	kept, err := dictionary.Read(ctx, keep)
	if err != nil {
		return err
	}
	folded, err := dictionary.Read(ctx, other)
	if err != nil {
		return err
	}
	merged := editorial.Merge([]models.Content{kept.Content(), folded.Content()})
	merged[0].Malay = MergeMeanings(merged[0].Malay, merged[1].Malay)
	merged[0].English = MergeMeanings(merged[0].English, merged[1].English)

	if err := editorial.PublishAll(ctx, admin, map[int64]editorial.Correction{
		keep:  {Content: dictionary.Tidy(merged[0]), Note: fmt.Sprintf("Same meaning: #%d merged into this one", other)},
		other: {Content: merged[1], Note: fmt.Sprintf("Same meaning: merged into #%d", keep)},
	}); err != nil {
		return err
	}
	err = db.Transaction(ctx, func(ctx context.Context) error {
		members, err := groupOfMain(ctx, mainOfKeep)
		if err != nil {
			return err
		}
		if _, err := db.Exec(ctx, `UPDATE lexicon.entries SET duplicate_of = ?, main_entry_id = NULL,
sense_position = NULL, grouping_origin = 'person', updated_at = now() WHERE id = ?`, keep, other); err != nil {
			return err
		}
		if err := pointAt(ctx, other, keep); err != nil {
			return err
		}
		if err := renumber(ctx, slices.DeleteFunc(members, func(member int64) bool { return member == other })); err != nil {
			return err
		}
		return community.Audit(ctx, admin.ID, "senses.merge", "entry", keep, map[string]any{"merged": other})
	})
	if err != nil {
		return err
	}
	return services.From(ctx).Dictionary.Refresh(ctx)
}

// MergeMeanings adds to a meaning list the meanings of another it lacks, as a sense of their own after it, in any case:
// "Kebuntuan" and "Kebuntuan; Kepadatan, Kemacetan" make "Kebuntuan; Kepadatan, Kemacetan".
func MergeMeanings(first, second string) string {
	known := map[string]bool{}
	for _, meaning := range strings.FieldsFunc(first, isMeaningBreak) {
		known[strings.ToLower(strings.TrimSpace(meaning))] = true
	}
	added := []string{}
	for _, group := range strings.Split(second, ";") {
		fresh := []string{}
		for _, meaning := range strings.Split(group, ",") {
			meaning = strings.TrimSpace(meaning)
			if key := strings.ToLower(meaning); meaning != "" && !known[key] {
				known[key] = true
				fresh = append(fresh, meaning)
			}
		}
		if len(fresh) > 0 {
			added = append(added, strings.Join(fresh, ", "))
		}
	}
	if strings.TrimSpace(first) == "" {
		return strings.Join(added, "; ")
	}
	if len(added) == 0 {
		return first
	}
	return strings.TrimSpace(first) + "; " + strings.Join(added, "; ")
}

func isMeaningBreak(character rune) bool { return character == ',' || character == ';' }

// mainOf is the word an entry is a sense of.
func mainOf(ctx context.Context, id int64) (int64, error) {
	rows, err := db.Select[struct{ MainEntryID sql.NullInt64 }](ctx,
		"SELECT main_entry_id FROM lexicon.entries WHERE id = ? AND NOT hidden", id)
	if err != nil {
		return 0, err
	}
	if len(rows) == 0 || !rows[0].MainEntryID.Valid {
		return 0, ErrNotInGroup
	}
	return rows[0].MainEntryID.Int64, nil
}

// groupOfMain are the senses of a word, in their order.
func groupOfMain(ctx context.Context, main int64) ([]int64, error) {
	rows, err := db.Select[struct{ ID int64 }](ctx, `SELECT id FROM lexicon.entries
WHERE main_entry_id = ? AND NOT hidden ORDER BY sense_position, id FOR UPDATE`, main)
	if err != nil {
		return nil, err
	}
	ids := make([]int64, len(rows))
	for index, row := range rows {
		ids[index] = row.ID
	}
	return ids, nil
}

// renumber numbers the senses of a word again, the first as its main entry; one sense alone is no group.
func renumber(ctx context.Context, senses []int64) error {
	if len(senses) == 1 {
		_, err := db.Exec(ctx, `UPDATE lexicon.entries SET main_entry_id = NULL, sense_position = NULL
WHERE id = ?`, senses[0])
		return err
	}
	for index, id := range senses {
		if _, err := db.Exec(ctx, `UPDATE lexicon.entries SET main_entry_id = ?, sense_position = ? WHERE id = ?`,
			senses[0], index+1, id); err != nil {
			return err
		}
	}
	return nil
}

// pointAt moves what pointed at one entry to another: the phrases built on it, word lists and practice. Where the
// other is there already, the old pointer goes.
func pointAt(ctx context.Context, from, to int64) error {
	for _, statement := range []string{
		`INSERT INTO lexicon.phrase_words (phrase_entry_id, word_entry_id, position, origin, review_status, basis)
SELECT phrase_entry_id, ?, position, origin, review_status, basis FROM lexicon.phrase_words
WHERE word_entry_id = ? AND phrase_entry_id <> ? ON CONFLICT DO NOTHING`,
		`INSERT INTO learning.deck_entries (deck_id, entry_id, position)
SELECT deck_id, ?, position FROM learning.deck_entries WHERE entry_id = ? AND 0 <> ? ON CONFLICT DO NOTHING`,
		`INSERT INTO progress.study_records (user_id, entry_id, skill, box, due_day, recalls, counted_day, answered_at)
SELECT user_id, ?, skill, box, due_day, recalls, counted_day, answered_at FROM progress.study_records
WHERE entry_id = ? AND 0 <> ? ON CONFLICT DO NOTHING`,
	} {
		if _, err := db.Exec(ctx, statement, to, from, to); err != nil {
			return err
		}
	}
	for _, statement := range []string{
		"DELETE FROM lexicon.phrase_words WHERE word_entry_id = ?",
		"DELETE FROM learning.deck_entries WHERE entry_id = ?",
		"DELETE FROM progress.study_records WHERE entry_id = ?",
	} {
		if _, err := db.Exec(ctx, statement, from); err != nil {
			return err
		}
	}
	return nil
}
