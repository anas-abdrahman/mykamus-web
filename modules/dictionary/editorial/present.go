package editorial

import (
	"context"
	"errors"

	"app/models"
	"app/modules/dictionary"
	"app/modules/linguistics/arabic"
	"app/modules/linguistics/arabic/babguess"
	"app/modules/linguistics/arabic/sarf"
)

// Why a present cannot be chosen for an entry. The words are shown to the admin.
var (
	ErrHasPresent = errors.New("This entry already gives the fi'il mudari', or is not a thulathi verb.")
	ErrNotAllowed = errors.New("The rules of sarf do not allow this mudari' for this verb.")
	ErrHasDraft   = errors.New("This entry already has a draft. Open the entry to edit or publish it first.")
)

// babChosenNote is the note an admin reads on the draft that ChoosePresent writes.
const babChosenNote = "Bab chosen in Bab review: "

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

	content.Arabic = pastText + arabic.FormSeparator + chosen
	correction := Correction{Content: content, Note: babChosenNote + chosen}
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
	found, err := openRevisions().WhereEq("entry_id", entryID).Pluck[int64](ctx, "id")
	if err != nil || len(found) == 0 {
		return 0, false, err
	}
	return found[0], true, nil
}

// EntriesWithDrafts are the entries that have a draft not yet published.
func EntriesWithDrafts(ctx context.Context) (map[int64]bool, error) {
	found, err := openRevisions().Pluck[int64](ctx, "entry_id")
	if err != nil {
		return nil, err
	}
	withDrafts := map[int64]bool{}
	for _, entryID := range found {
		withDrafts[entryID] = true
	}
	return withDrafts, nil
}
