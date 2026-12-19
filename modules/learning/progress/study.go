package progress

import (
	"context"
	"slices"
	"strconv"
	"strings"

	"go.laravel.com/db"

	"app/database/tables"
	"app/models"
	"app/modules/dictionary"
)

// The highest box of the browser's spaced repetition, and the most records one learner may keep here.
const (
	highestBox     = 5
	MostStudyWords = 20000
)

// StudyRecord is what a learner knows of one word for one skill, as their browser keeps it.
type StudyRecord struct {
	EntryID int64        `json:"entry_id"`
	Skill   models.Skill `json:"skill"`
	Box     int          `json:"box"`
	Due     int          `json:"due"`
	Recalls int          `json:"recalls"`
	Counted int          `json:"counted"`
	// AnsweredAt is when the word was last answered, in milliseconds; 0 when the browser did not note it.
	AnsweredAt int64 `json:"at"`
}

// Valid says whether a record could have come from the browser's study.
func (record StudyRecord) Valid() bool {
	return record.EntryID > 0 && slices.Contains(models.Skills(), record.Skill) &&
		record.Box >= 0 && record.Box <= highestBox && record.Due >= 0 && record.Counted >= models.NeverCounted &&
		record.Recalls >= 0 && record.AnsweredAt >= 0
}

// StudyKey is how the browser names a record: the entry and the skill, as "12:meaning".
func StudyKey(entryID int64, skill models.Skill) string {
	return strconv.FormatInt(entryID, 10) + ":" + string(skill)
}

// ParseStudyKey reads a key of the browser's records.
func ParseStudyKey(key string) (entryID int64, skill models.Skill, ok bool) {
	number, name, found := strings.Cut(key, ":")
	entryID, err := strconv.ParseInt(number, 10, 64)
	return entryID, models.Skill(name), found && err == nil
}

// SyncStudy keeps a learner's records: each one sent replaces the kept one only if it was answered later, and a word
// the dictionary no longer has is left out. It returns everything kept, for the browser to take as its own.
func SyncStudy(ctx context.Context, userID int64, sent []StudyRecord) ([]StudyRecord, error) {
	valid := slices.DeleteFunc(slices.Clone(sent), func(record StudyRecord) bool { return !record.Valid() })
	err := db.Transaction(ctx, func(ctx context.Context) error {
		known, err := knownEntries(ctx, valid)
		if err != nil {
			return err
		}
		for _, record := range valid {
			if known[record.EntryID] {
				if err := keep(ctx, userID, record); err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return StudyRecordsOf(ctx, userID)
}

// knownEntries are the entries of the records that the dictionary still has.
func knownEntries(ctx context.Context, records []StudyRecord) (map[int64]bool, error) {
	ids := make([]int64, len(records))
	for index, record := range records {
		ids[index] = record.EntryID
	}
	known := map[int64]bool{}
	for chunk := range slices.Chunk(ids, dictionary.RowsPerStatement) {
		found, err := dictionary.Entries().WhereIn("id", chunk).Pluck[int64](ctx, "id")
		if err != nil {
			return nil, err
		}
		for _, id := range found {
			known[id] = true
		}
	}
	return known, nil
}

// keep writes a record over the kept one when it was answered later, and as a new one when none is kept.
func keep(ctx context.Context, userID int64, record StudyRecord) error {
	records := db.Table(tables.StudyRecords)
	updated, err := records.
		WhereEq("user_id", userID).WhereEq("entry_id", record.EntryID).WhereEq("skill", record.Skill).
		WhereLt("answered_at", record.AnsweredAt).
		Update(ctx, db.Values{
			"box": record.Box, "due_day": record.Due, "recalls": record.Recalls, "counted_day": record.Counted,
			"answered_at": record.AnsweredAt,
		})
	if err != nil || updated > 0 {
		return err
	}
	// A record kept already, and not older, stays as it is.
	_, err = records.InsertOrIgnore(ctx, db.Values{
		"user_id": userID, "entry_id": record.EntryID, "skill": record.Skill, "box": record.Box, "due_day": record.Due,
		"recalls": record.Recalls, "counted_day": record.Counted, "answered_at": record.AnsweredAt,
	})
	return err
}

// StudyRecordsOf lists what a learner has kept here.
func StudyRecordsOf(ctx context.Context, userID int64) ([]StudyRecord, error) {
	return db.Table(tables.StudyRecords).
		Select("entry_id", "skill", "box", "due_day as due", "recalls", "counted_day as counted", "answered_at").
		WhereEq("user_id", userID).
		OrderBy("entry_id").OrderBy("skill").
		Get[StudyRecord](ctx)
}
