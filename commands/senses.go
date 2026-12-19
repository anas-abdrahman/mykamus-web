package commands

import (
	"context"
	"flag"
	"os"
	"path/filepath"
	"strconv"

	"go.laravel.com/console"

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

// Run reads every visible entry, and the copies the rules hid before, then groups them.
func (command *GroupSenses) Run(ctx context.Context, terminal *console.Console) error {
	rows, err := senses.ReadRows(ctx)
	if err != nil {
		return err
	}
	entries, decided := senses.Entries(rows)
	byID := map[int64]senses.Row{}
	for _, row := range rows {
		byID[row.ID] = row
	}
	groups := senses.Groups(entries)

	perKind, inKind, sensesCount, copies := map[senses.Kind]int{}, map[senses.Kind]int{}, 0, 0
	csvRows := [][]string{}
	for _, group := range groups {
		perKind[group.Kind]++
		inKind[group.Kind] += len(group.Senses) + len(group.Copies)
		sensesCount += len(group.Senses)
		copies += len(group.Copies)
		for index, id := range group.Senses {
			row := byID[id]
			csvRows = append(csvRows, []string{strconv.FormatInt(group.Main, 10), string(group.Kind), strconv.Itoa(index + 1),
				strconv.FormatInt(id, 10), row.Headword, row.Malay, row.English, ""})
		}
		for id, keeper := range group.Copies {
			row := byID[id]
			csvRows = append(csvRows, []string{strconv.FormatInt(group.Main, 10), string(group.Kind), "",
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
	for _, kind := range []senses.Kind{senses.Copied, senses.Overlapping, senses.Distinct, senses.Mixed} {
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
