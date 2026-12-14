package progress

import (
	"context"
	"strconv"
	"strings"

	"go.laravel.com/db"
)

// The two things a word is studied for, as the browser names them.
const (
	SkillMeaning  = "meaning"
	SkillSpelling = "spelling"
)

// The highest box of the browser's spaced repetition, and the most records one learner may keep here.
const (
	highestBox     = 5
	MostStudyWords = 20000
)

// StudyRecord is what a learner knows of one word for one skill, as their browser keeps it.
type StudyRecord struct {
	EntryID int64  `json:"entry_id"`
	Skill   string `json:"skill"`
	Box     int    `json:"box"`
	Due     int    `json:"due"`
	Recalls int    `json:"recalls"`
	Counted int    `json:"counted"`
	// AnsweredAt is when the word was last answered, in milliseconds; 0 when the browser did not note it.
	AnsweredAt int64 `json:"at"`
}

// Valid says whether a record could have come from the browser's study.
func (record StudyRecord) Valid() bool {
	return record.EntryID > 0 && (record.Skill == SkillMeaning || record.Skill == SkillSpelling) &&
		record.Box >= 0 && record.Box <= highestBox && record.Recalls >= 0 && record.AnsweredAt >= 0
}

// StudyKey is how the browser names a record: the entry and the skill, as "12:meaning".
func StudyKey(entryID int64, skill string) string {
	return strconv.FormatInt(entryID, 10) + ":" + skill
}

// ParseStudyKey reads a key of the browser's records.
func ParseStudyKey(key string) (entryID int64, skill string, ok bool) {
	number, skill, found := strings.Cut(key, ":")
	entryID, err := strconv.ParseInt(number, 10, 64)
	return entryID, skill, found && err == nil
}

// SyncStudy keeps a learner's records: each one sent replaces the kept one only if it was answered later, and a word
// the dictionary no longer has is left out. It returns everything kept, for the browser to take as its own.
func SyncStudy(ctx context.Context, userID int64, sent []StudyRecord) ([]StudyRecord, error) {
	err := db.Transaction(ctx, func(ctx context.Context) error {
		for _, record := range sent {
			if !record.Valid() {
				continue
			}
			if _, err := db.Exec(ctx, `INSERT INTO progress.study_records
    (user_id, entry_id, skill, box, due_day, recalls, counted_day, answered_at)
SELECT ?, id, ?, ?, ?, ?, ?, ? FROM lexicon.entries WHERE id = ?
ON CONFLICT (user_id, entry_id, skill) DO UPDATE SET box = excluded.box, due_day = excluded.due_day,
    recalls = excluded.recalls, counted_day = excluded.counted_day, answered_at = excluded.answered_at
WHERE excluded.answered_at > progress.study_records.answered_at`,
				userID, record.Skill, record.Box, record.Due, record.Recalls, record.Counted, record.AnsweredAt,
				record.EntryID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return StudyRecordsOf(ctx, userID)
}

// StudyRecordsOf lists what a learner has kept here.
func StudyRecordsOf(ctx context.Context, userID int64) ([]StudyRecord, error) {
	return db.Select[StudyRecord](ctx, `SELECT entry_id, skill, box, due_day AS due, recalls, counted_day AS counted,
    answered_at FROM progress.study_records WHERE user_id = ? ORDER BY entry_id, skill`, userID)
}
