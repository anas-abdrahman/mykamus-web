package commands

import (
	"context"
	"flag"
	"os"
	"path/filepath"
	"strconv"

	"go.laravel.com/console"
	"go.laravel.com/db"

	"app/modules/dictionary/senses"
)

// SensesFolder is where the measure of the groups is written, for the owner and reviewers to look at.
const SensesFolder = "storage/app/private/senses"

// GroupSenses finds the words the dictionary wrote as several entries, one a sense, and says how their meanings meet.
// It only reads, unless --write is given: then each sense is numbered under its word's main entry, and each copy is
// hidden, pointing at the entry kept.
type GroupSenses struct {
	write bool
}

// Flags declares --write.
func (command *GroupSenses) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&command.write, "write", false, "save the groups to the database")
}

// Name is what you type to run the command.
func (*GroupSenses) Name() string { return "dictionary:senses" }

// Description is shown by the list command.
func (*GroupSenses) Description() string {
	return "Group the entries that are senses of one word; --write saves them and hides the copies"
}

type senseEntryRow struct {
	ID         int64
	Headword   string
	EntryKind  string
	Malay      string
	English    string
	Revisions  int
	Referenced bool
	Decided    bool
}

// Run reads every visible entry, and the copies the rules hid before, then groups them.
func (command *GroupSenses) Run(ctx context.Context, terminal *console.Console) error {
	rows, err := db.Select[senseEntryRow](ctx, `SELECT e.id, f.text AS headword, e.entry_kind,
	coalesce((SELECT string_agg(t.text, '; ' ORDER BY t.position) FROM translation.translations t
		WHERE t.entry_id = e.id AND t.language_code = 'ms'), '') AS malay,
	coalesce((SELECT string_agg(t.text, '; ' ORDER BY t.position) FROM translation.translations t
		WHERE t.entry_id = e.id AND t.language_code = 'en'), '') AS english,
	(SELECT count(*) FROM knowledge.revisions r WHERE r.entry_id = e.id) AS revisions,
	EXISTS (SELECT 1 FROM learning.deck_entries x WHERE x.entry_id = e.id)
		OR EXISTS (SELECT 1 FROM social.bookmarks x WHERE x.entry_id = e.id)
		OR EXISTS (SELECT 1 FROM progress.study_records x WHERE x.entry_id = e.id)
		OR EXISTS (SELECT 1 FROM progress.review_states x WHERE x.entry_id = e.id)
		OR EXISTS (SELECT 1 FROM community.corrections x WHERE x.entry_id = e.id)
		OR EXISTS (SELECT 1 FROM community.locked_entries x WHERE x.entry_id = e.id)
		OR EXISTS (SELECT 1 FROM lexicon.phrase_words x WHERE x.origin = 'person'
			AND (x.word_entry_id = e.id OR x.phrase_entry_id = e.id)) AS referenced,
	e.grouping_origin = 'person' AS decided
FROM lexicon.entries e
JOIN lexicon.forms f ON f.entry_id = e.id AND f.kind = 'headword'
WHERE NOT e.hidden OR e.duplicate_of IS NOT NULL AND e.grouping_origin = 'rule'
ORDER BY e.id`)
	if err != nil {
		return err
	}
	entries := make([]senses.Entry, len(rows))
	byID := map[int64]senseEntryRow{}
	decided := map[int64]bool{}
	for index, row := range rows {
		entries[index] = senses.Entry{ID: row.ID, Headword: row.Headword, Phrase: row.EntryKind == "phrase",
			Malay: row.Malay, English: row.English, Revisions: row.Revisions, Referenced: row.Referenced}
		byID[row.ID] = row
		decided[row.ID] = row.Decided
	}
	groups := senses.Groups(entries)

	perKind, inKind, sensesCount, copies := map[string]int{}, map[string]int{}, 0, 0
	csvRows := [][]string{}
	for _, group := range groups {
		perKind[group.Kind]++
		inKind[group.Kind] += len(group.Senses) + len(group.Copies)
		sensesCount += len(group.Senses)
		copies += len(group.Copies)
		for index, id := range group.Senses {
			row := byID[id]
			csvRows = append(csvRows, []string{strconv.FormatInt(group.Main, 10), group.Kind, strconv.Itoa(index + 1),
				strconv.FormatInt(id, 10), row.Headword, row.Malay, row.English, ""})
		}
		for id, keeper := range group.Copies {
			row := byID[id]
			csvRows = append(csvRows, []string{strconv.FormatInt(group.Main, 10), group.Kind, "",
				strconv.FormatInt(id, 10), row.Headword, row.Malay, row.English, strconv.FormatInt(keeper, 10)})
		}
	}
	if err := os.MkdirAll(SensesFolder, 0o755); err != nil {
		return err
	}
	groupsFile := filepath.Join(SensesFolder, "kumpulan-makna.csv")
	if err := writeRows(groupsFile, []string{"entri utama", "jenis", "makna ke", "id", "perkataan", "melayu",
		"english", "salinan kepada"}, csvRows); err != nil {
		return err
	}

	terminal.Infof("Entries read: %d.", len(rows))
	terminal.Infof("Words written as more entries than one: %d, in %d senses and %d copies.", len(groups),
		sensesCount, copies)
	for _, kind := range []string{senses.Copied, senses.Overlapping, senses.Distinct, senses.Mixed} {
		terminal.Infof("  %s: %d groups, %d entries", kind, perKind[kind], inKind[kind])
	}
	terminal.Infof("Cards after grouping: %d (from %d).", len(rows)-copies-sensesCount+len(groups), len(rows))
	if !command.write {
		terminal.Successf("Wrote %s. Nothing was written to the database (give --write to save).", groupsFile)
		return nil
	}
	saved, err := senses.Save(ctx, groups, decided)
	if err != nil {
		return err
	}
	terminal.Successf("Saved %d words: %d senses numbered, %d copies hidden. Wrote %s.", saved.Groups, saved.Senses,
		saved.Copies, groupsFile)
	return nil
}
