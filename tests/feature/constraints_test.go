package feature_test

import (
	"context"
	"maps"
	"strings"
	"testing"

	"go.laravel.com/db"

	"app/database/tables"
	"app/models"
)

// The database itself refuses a row that breaks one of these rules, whatever code writes it.
func TestTheDatabaseRefusesBrokenRows(t *testing.T) {
	client := open(t)
	owner := newAccount(client, models.Learner)
	entry := db.Table(tables.Entries).WhereEq("id", 1)

	for constraint, write := range map[string]func(context.Context) error{
		"entries_duplicate_of_check": func(ctx context.Context) error {
			_, err := entry.Update(ctx, db.Values{"duplicate_of": 1})
			return err
		},
		"entries_sense_check": func(ctx context.Context) error {
			_, err := entry.Update(ctx, db.Values{"main_entry_id": 2, "sense_position": nil})
			return err
		},
		"entries_main_entry_check": func(ctx context.Context) error {
			_, err := entry.Update(ctx, db.Values{"main_entry_id": 1, "sense_position": 2})
			return err
		},
		"entries_transitivity_check": func(ctx context.Context) error {
			_, err := entry.Update(ctx, db.Values{"transitivity": "sometimes"})
			return err
		},
		"users_email_check": func(ctx context.Context) error {
			return db.Table(tables.Users).Insert(ctx, db.Values{
				"name": "Mixed Case", "email": "Mixed@Example.com", "password": "unusable",
			})
		},
		"audit_log_details_check": func(ctx context.Context) error {
			return db.Table(tables.AuditLog).Insert(ctx, db.Values{
				"actor_id": owner.ID, "action": "test", "subject_type": "test", "subject_id": 1,
				"details": db.NewJSON([]int{1}),
			})
		},
		"decks_title_check": func(ctx context.Context) error {
			return db.Table(tables.Decks).Insert(ctx, db.Values{"owner_id": owner.ID, "title": ""})
		},
		"study_records_due_day_check": func(ctx context.Context) error {
			return db.Table(tables.StudyRecords).Insert(ctx, studyRecord(owner, db.Values{"due_day": -1}))
		},
		"study_records_counted_day_check": func(ctx context.Context) error {
			return db.Table(tables.StudyRecords).Insert(ctx, studyRecord(owner, db.Values{"counted_day": models.NeverCounted - 1}))
		},
		"sentences_level_check": func(ctx context.Context) error {
			return db.Table(tables.Sentences).Insert(ctx, sentence(owner, db.Values{"level": models.LastGrammarLevel + 1}))
		},
		"sentences_source_check": func(ctx context.Context) error {
			return db.Table(tables.Sentences).Insert(ctx, sentence(owner, db.Values{"source": "rumour"}))
		},
		"sentence_words_role_check": func(ctx context.Context) error {
			id, err := db.Table(tables.Sentences).InsertGetID(ctx, sentence(owner, nil))
			if err != nil {
				return err
			}
			return db.Table(tables.SentenceWords).Insert(ctx, db.Values{
				"sentence_id": id, "position": 1, "text": "زَيْدٌ", "word_type": models.WordIsm, "role": "hero",
				"origin": models.OriginPerson,
			})
		},
		"reports_resolved_check": func(ctx context.Context) error {
			return db.Table(tables.Reports).Insert(ctx, db.Values{
				"entry_id": 1, "message": "Wrong meaning", "resolved_by": owner.ID,
			})
		},
	} {
		err := db.Transaction(client.Context(), write)
		if err == nil || !strings.Contains(err.Error(), constraint) {
			t.Errorf("%s: got %v, want the row refused", constraint, err)
		}
	}
}

// studyRecord is a valid study record of the first entry, with the given columns changed.
func studyRecord(owner models.User, changes db.Values) db.Values {
	record := db.Values{
		"user_id": owner.ID, "entry_id": 1, "skill": models.SkillMeaning,
		"box": 0, "due_day": 0, "recalls": 0, "counted_day": models.NeverCounted,
	}
	maps.Copy(record, changes)
	return record
}

// sentence is a valid sentence of nahwu, with the given columns changed.
func sentence(author models.User, changes db.Values) db.Values {
	row := db.Values{
		"text": "زَيْدٌ قَائِمٌ", "text_plain": "زيد قائم", "translation_ms": "Zaid berdiri",
		"level": models.FirstGrammarLevel, "source": models.SourceTeacher, "origin": models.OriginPerson,
		"created_by": author.ID,
	}
	maps.Copy(row, changes)
	return row
}
