package senses

import (
	"cmp"
	"context"
	"database/sql"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"

	"app/database/tables"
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
	Kind   Kind          `json:"kind"`
	Senses []ReviewSense `json:"senses"`
}

// Queue lists the words waiting for review, of every kind: the most used first (by the phrases built on them), so
// what readers meet most is reviewed first.
func Queue(ctx context.Context, words *dictionary.Dictionary) ([]ReviewGroup, error) {
	mains, err := dictionary.VisibleEntries().
		WhereNotNull("main_entry_id").
		GroupBy("main_entry_id").
		HavingRaw("bool_or(grouping_origin = ?) and count(*) > 1", models.OriginRule).
		Pluck[int64](ctx, "main_entry_id")
	if err != nil {
		return nil, fmt.Errorf("read the groups waiting: %w", err)
	}
	withDrafts, err := editorial.EntriesWithDrafts(ctx)
	if err != nil {
		return nil, err
	}
	groups := make([]ReviewGroup, 0, len(mains))
	for _, main := range mains {
		wordSenses := words.SensesOf(main)
		if len(wordSenses) < 2 {
			continue
		}
		group := ReviewGroup{Main: main}
		compared := make([]Entry, len(wordSenses))
		for index, sense := range wordSenses {
			entry := words.Find(sense.ID)
			group.Senses = append(group.Senses, ReviewSense{
				ID: sense.ID, Position: sense.Position, Arabic: entry.Arabic, Form: sense.Form, Malay: sense.Malay,
				English: sense.English, Phrases: len(words.PhrasesOf(sense.ID)), Slug: sense.Slug,
				HasDraft: withDrafts[sense.ID],
			})
			compared[index] = Entry{ID: sense.ID, Malay: sense.Malay, English: sense.English}
		}
		group.Kind = kindOf(compared)
		groups = append(groups, group)
	}
	slices.SortStableFunc(groups, func(first, second ReviewGroup) int {
		return cmp.Or(cmp.Compare(phrasesOf(second), phrasesOf(first)), cmp.Compare(first.Main, second.Main))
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
		_, err = dictionary.Entries().WhereEq("main_entry_id", main).
			Update(ctx, db.Values{"grouping_origin": models.OriginPerson, "updated_at": time.Now()})
		if err != nil {
			return err
		}
		return community.Audit(ctx, admin.ID, community.ActionSensesKeep, community.SubjectEntry, main, map[string]any{"senses": members})
	})
}

// Separate takes an entry out of the word it was grouped under: it is another word. The senses left are numbered
// again; a word left with one sense is no group.
func Separate(ctx context.Context, admin models.User, id int64) error {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		// The entry is held first, so that the word it belongs to cannot change while it is read.
		if err := dictionary.LockEntry(ctx, id); err != nil {
			return err
		}
		main, err := mainOf(ctx, id)
		if err != nil {
			return err
		}
		members, err := groupOfMain(ctx, main)
		if err != nil {
			return err
		}
		_, err = dictionary.Entries().WhereEq("id", id).Update(ctx, ungrouped(db.Values{}))
		if err != nil {
			return err
		}
		if err := renumber(ctx, slices.DeleteFunc(members, func(member int64) bool { return member == id })); err != nil {
			return err
		}
		return community.Audit(ctx, admin.ID, community.ActionSensesSeparate, community.SubjectEntry, id, map[string]any{"word": main})
	})
	if err != nil {
		return err
	}
	if err := services.From(ctx).Dictionary.Refresh(ctx); err != nil {
		return fmt.Errorf("saved, but: %w", err)
	}
	return nil
}

// Merge folds one sense into another of the same word: it says the same thing. The sense kept gets the other's
// meanings it lacked, its related forms, plurals and examples; the other is hidden, pointing at it, and what pointed
// at it (phrases, word lists, practice) points at the sense kept. Both changes are published as editions. All of it
// happens in one transaction under the publishing lock, so a failure leaves nothing half done and what is read is
// what is published.
func Merge(ctx context.Context, admin models.User, keep, other int64) error {
	if keep == other {
		return ErrMergeItself
	}
	err := db.Transaction(ctx, func(ctx context.Context) error {
		if err := editorial.LockPublishing(ctx); err != nil {
			return err
		}
		// Held in the order of the ids, so two merges of the same senses cannot wait for each other.
		for _, id := range slices.Sorted(slices.Values([]int64{keep, other})) {
			if err := dictionary.LockEntry(ctx, id); err != nil {
				return err
			}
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

		err = editorial.PublishAllIn(ctx, admin, map[int64]editorial.Correction{
			keep:  {Content: dictionary.Tidy(merged[0]), Note: fmt.Sprintf("Same meaning: #%d merged into this one", other)},
			other: {Content: merged[1], Note: fmt.Sprintf("Same meaning: merged into #%d", keep)},
		})
		if err != nil {
			return err
		}
		members, err := groupOfMain(ctx, mainOfKeep)
		if err != nil {
			return err
		}
		_, err = dictionary.Entries().WhereEq("id", other).Update(ctx, ungrouped(db.Values{"duplicate_of": keep}))
		if err != nil {
			return err
		}
		if err := pointAt(ctx, other, keep); err != nil {
			return err
		}
		if err := renumber(ctx, slices.DeleteFunc(members, func(member int64) bool { return member == other })); err != nil {
			return err
		}
		return community.Audit(ctx, admin.ID, community.ActionSensesMerge, community.SubjectEntry, keep, map[string]any{"merged": other})
	})
	if err != nil {
		return err
	}
	return editorial.Reload(ctx)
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

// ungrouped adds to the changes of an entry what takes it out of its group, as a person's decision.
func ungrouped(changes db.Values) db.Values {
	ungroup := db.Values{
		"main_entry_id": nil, "sense_position": nil, "grouping_origin": models.OriginPerson, "updated_at": time.Now(),
	}
	maps.Copy(ungroup, changes)
	return ungroup
}

// mainOf is the word an entry is a sense of.
func mainOf(ctx context.Context, id int64) (int64, error) {
	main, err := dictionary.VisibleEntries().WhereEq("id", id).Value[*int64](ctx, "main_entry_id")
	if errors.Is(err, sql.ErrNoRows) || err == nil && main == nil {
		return 0, ErrNotInGroup
	}
	if err != nil {
		return 0, err
	}
	return *main, nil
}

// groupOfMain are the senses of a word, in their order, held until the transaction ends.
func groupOfMain(ctx context.Context, main int64) ([]int64, error) {
	return dictionary.VisibleEntries().WhereEq("main_entry_id", main).
		OrderBy("sense_position").OrderBy("id").LockForUpdate().Pluck[int64](ctx, "id")
}

// renumber numbers the senses of a word again, the first as its main entry; one sense alone is no group.
func renumber(ctx context.Context, senseIDs []int64) error {
	if len(senseIDs) == 1 {
		_, err := dictionary.Entries().WhereEq("id", senseIDs[0]).Update(ctx, db.Values{"main_entry_id": nil, "sense_position": nil})
		return err
	}
	for index, id := range senseIDs {
		_, err := dictionary.Entries().WhereEq("id", id).Update(ctx, db.Values{"main_entry_id": senseIDs[0], "sense_position": index + 1})
		if err != nil {
			return err
		}
	}
	return nil
}

// reference is a table whose rows point at an entry.
type reference struct {
	table string
	// entryColumn holds the entry the row points at.
	entryColumn string
	// otherKeys are the columns that, with the entry, make a row its own.
	otherKeys []string
	// notTarget, when set, is a column that must not hold the entry a row is moved to: a phrase is not built on itself.
	notTarget string
}

// references are what points at an entry besides its own rows: the phrases built on it, word lists and practice.
var references = []reference{
	{table: tables.PhraseWords, entryColumn: "word_entry_id", otherKeys: []string{"phrase_entry_id"}, notTarget: "phrase_entry_id"},
	{table: tables.DeckEntries, entryColumn: "entry_id", otherKeys: []string{"deck_id"}},
	{table: tables.StudyRecords, entryColumn: "entry_id", otherKeys: []string{"user_id", "skill"}},
}

// pointAt moves what pointed at one entry to another. Where the other is there already, the old pointer goes.
func pointAt(ctx context.Context, from, to int64) error {
	for _, pointer := range references {
		if err := pointer.move(ctx, from, to); err != nil {
			return err
		}
		if _, err := db.Table(pointer.table).WhereEq(pointer.entryColumn, from).Delete(ctx); err != nil {
			return err
		}
	}
	return nil
}

// move points the rows of one entry at another, leaving those the other has a row like already.
func (pointer reference) move(ctx context.Context, from, to int64) error {
	// The table is named without its schema inside the subquery, which is how it names the row being updated.
	outer := pointer.table[strings.LastIndex(pointer.table, ".")+1:]
	alreadyThere := db.Table(pointer.table+" as kept").WhereEq("kept."+pointer.entryColumn, to)
	for _, column := range pointer.otherKeys {
		alreadyThere = alreadyThere.WhereColumn("kept."+column, "=", outer+"."+column)
	}
	moving := db.Table(pointer.table).WhereEq(pointer.entryColumn, from).WhereNotExists(alreadyThere)
	if pointer.notTarget != "" {
		moving = moving.WhereNe(pointer.notTarget, to)
	}
	_, err := moving.Update(ctx, db.Values{pointer.entryColumn: to})
	return err
}
