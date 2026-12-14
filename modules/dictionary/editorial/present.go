package editorial

import (
	"context"
	"errors"

	"go.laravel.com/db"

	"app/models"
	"app/modules/dictionary"
	"app/modules/linguistics/arabic/babguess"
	"app/modules/linguistics/arabic/sarf"
)

// Why a present cannot be chosen for an entry. The words are shown to the admin.
var (
	ErrHasPresent = errors.New("Entri ini sudah menulis fi'il mudari', atau bukan kata kerja thulathi.")
	ErrNotAllowed = errors.New("Mudari' ini tidak dibenarkan oleh kaedah sarf untuk kata kerja ini.")
	ErrHasDraft   = errors.New("Entri ini sudah ada draf. Buka entri untuk menyunting atau menerbitkannya dahulu.")
)

// ChoosePresent writes the present an admin chose into an entry that gives its past alone, as "past - present"
// (أَبَرَ becomes أَبَرَ - يَأْبُرُ), or whose present lacks the vowel of its bab, which it replaces (دَحَضَ - يَدْحضُ
// becomes دَحَضَ - يَدْحَضُ), so its bab is known and its tasrif can be shown. It goes through the usual steps:
// a draft with a note, published at once only when publish is set. The present must be one the rules of sarf allow,
// and an entry with a draft already is left for the admin to finish. It returns the new headword.
func ChoosePresent(ctx context.Context, admin models.User, entryID int64, presentVowel rune, publish bool) (string, error) {
	record, err := dictionary.Read(ctx, entryID)
	if err != nil {
		return "", err
	}
	content := record.Content()
	pastText, babUnknown := sarf.BabUnknown(content.Arabic)
	if !babUnknown {
		return "", ErrHasPresent
	}
	verb, err := sarf.ReadPast(pastText)
	if err != nil {
		return "", ErrHasPresent
	}
	chosen := ""
	for _, possible := range babguess.PossiblePresents(verb, pastText) {
		if possible.PresentVowel == presentVowel {
			chosen = possible.Present
		}
	}
	if chosen == "" {
		return "", ErrNotAllowed
	}
	if _, found, err := OpenRevisionOf(ctx, entryID); err != nil || found {
		if err != nil {
			return "", err
		}
		return "", ErrHasDraft
	}

	content.Arabic = pastText + " - " + chosen
	correction := Correction{Content: content, Note: "Bab dipilih di Semakan bab: " + chosen}
	if err := SaveDraft(ctx, admin, entryID, correction); err != nil {
		return "", err
	}
	if publish {
		revisionID, _, err := OpenRevisionOf(ctx, entryID)
		if err != nil {
			return "", err
		}
		if err := Publish(ctx, admin, revisionID); err != nil {
			return "", err
		}
	}
	return content.Arabic, nil
}

// OpenRevisionOf finds the draft of an entry that is not yet published, if there is one.
func OpenRevisionOf(ctx context.Context, entryID int64) (int64, bool, error) {
	found, err := db.Select[struct{ ID int64 }](ctx,
		"SELECT id FROM knowledge.revisions WHERE entry_id = ? AND status <> 'published'", entryID)
	if err != nil || len(found) == 0 {
		return 0, false, err
	}
	return found[0].ID, true, nil
}

// EntriesWithDrafts are the entries that have a draft not yet published.
func EntriesWithDrafts(ctx context.Context) (map[int64]bool, error) {
	found, err := db.Select[struct{ EntryID int64 }](ctx,
		"SELECT entry_id FROM knowledge.revisions WHERE status <> 'published'")
	if err != nil {
		return nil, err
	}
	withDrafts := map[int64]bool{}
	for _, row := range found {
		withDrafts[row.EntryID] = true
	}
	return withDrafts, nil
}
