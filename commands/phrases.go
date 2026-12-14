package commands

import (
	"context"
	"encoding/csv"
	"flag"
	"math/rand/v2"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"go.laravel.com/console"
	"go.laravel.com/db"

	"app/modules/dictionary/phrases"
)

// PhrasesFolder is where the measure of phrases is written, for the owner to look at. Nothing here reaches visitors.
const PhrasesFolder = "storage/app/private/phrases"

// MeasurePhrases tells the dictionary's words from its phrases and finds the words each phrase is built on, then says
// how it went. It only reads the dictionary, unless --write is given: then it saves each entry's kind and the links of
// the phrases, leaving alone what a person decided.
type MeasurePhrases struct {
	write bool
}

// Flags declares --write.
func (command *MeasurePhrases) Flags(flags *flag.FlagSet) {
	flags.BoolVar(&command.write, "write", false, "save the kinds and the links to the database")
}

// Name is what you type to run the command.
func (*MeasurePhrases) Name() string { return "dictionary:phrases" }

// Description is shown by the list command.
func (*MeasurePhrases) Description() string {
	return "Measure how the dictionary's phrases link to their words; --write saves the kinds and links"
}

type headwordRow struct {
	ID       int64
	Headword string
	Malay    string
	Meaning  string
}

// Run reads every headword and writes what it found as CSV files.
func (command *MeasurePhrases) Run(ctx context.Context, terminal *console.Console) error {
	rows, err := db.Select[headwordRow](ctx, `SELECT f.entry_id AS id, f.text AS headword,
	coalesce((SELECT t.text FROM translation.translations t
		WHERE t.entry_id = f.entry_id AND t.language_code = 'ms' ORDER BY t.position LIMIT 1), '') AS malay,
	coalesce((SELECT string_agg(t.text, '; ' ORDER BY t.language_code, t.position) FROM translation.translations t
		WHERE t.entry_id = f.entry_id), '') AS meaning
FROM lexicon.forms f
JOIN lexicon.entries e ON e.id = f.entry_id AND NOT e.hidden
WHERE f.kind = 'headword'
ORDER BY f.entry_id`)
	if err != nil {
		return err
	}
	entries := make([]phrases.Entry, len(rows))
	headwords := map[int64]string{}
	for index, row := range rows {
		entries[index] = phrases.Entry{ID: row.ID, Headword: row.Headword, Meaning: row.Meaning}
		headwords[row.ID] = row.Headword
	}
	linker := phrases.NewLinker(entries)

	words, phraseCount, linked, linkCount := 0, 0, 0, 0
	perWord, perBasis := map[int64]int{}, map[string]int{}
	malayOf := map[int64]string{}
	for _, row := range rows {
		malayOf[row.ID] = row.Malay
	}
	linkedRows, unlinkedRows, unsureRows := [][]string{}, [][]string{}, [][]string{}
	for index, row := range rows {
		if linker.Kind(row.Headword) == phrases.Word {
			words++
			continue
		}
		phraseCount++
		links := linker.Links(entries[index])
		shown := []string{}
		for _, link := range links {
			perBasis[link.Basis]++
			if link.Basis == phrases.BySpelling {
				unsureRows = append(unsureRows, []string{strconv.FormatInt(row.ID, 10), row.Headword, row.Malay,
					strconv.FormatInt(link.WordID, 10), headwords[link.WordID], malayOf[link.WordID]})
				continue
			}
			perWord[link.WordID]++
			shown = append(shown, headwords[link.WordID]+" ("+malayOf[link.WordID]+", "+link.Basis+")")
		}
		if len(shown) == 0 {
			unlinkedRows = append(unlinkedRows, []string{strconv.FormatInt(row.ID, 10), row.Headword, row.Malay})
			continue
		}
		linked++
		linkCount += len(shown)
		linkedRows = append(linkedRows, []string{strconv.FormatInt(row.ID, 10), row.Headword, row.Malay,
			strings.Join(shown, " | ")})
	}

	if err := os.MkdirAll(PhrasesFolder, 0o755); err != nil {
		return err
	}
	linkedFile, unlinkedFile := filepath.Join(PhrasesFolder, "frasa-berpaut.csv"), filepath.Join(PhrasesFolder, "frasa-tanpa-paut.csv")
	if err := writeRows(linkedFile, []string{"id", "frasa", "makna", "perkataan asal"}, linkedRows); err != nil {
		return err
	}
	if err := writeRows(unlinkedFile, []string{"id", "frasa", "makna"}, unlinkedRows); err != nil {
		return err
	}
	unsureFile := filepath.Join(PhrasesFolder, "frasa-tidak-pasti.csv")
	if err := writeRows(unsureFile, []string{"id", "frasa", "makna", "id perkataan", "perkataan", "makna perkataan"},
		unsureRows); err != nil {
		return err
	}

	terminal.Infof("Entries: %d words and %d phrases.", words, phraseCount)
	terminal.Infof("Phrases linked to at least one word: %d (%.0f%%), %d links in all, %.1f a phrase.",
		linked, percent(linked, phraseCount), linkCount, float64(linkCount)/float64(max(linked, 1)))
	terminal.Infof("Words with phrases: %d.", len(perWord))
	terminal.Infof("Links by meaning: %d; the only entry so spelt: %d; by spelling alone, not shown: %d.",
		perBasis[phrases.ByMeaning], perBasis[phrases.OnlyEntry], perBasis[phrases.BySpelling])
	// The same headword written as more entries than one, each with a sense of its own.
	same := map[string]int{}
	for _, row := range rows {
		same[strings.TrimSpace(row.Headword)]++
	}
	repeated, inRepeated := 0, 0
	for _, number := range same {
		if number > 1 {
			repeated++
			inRepeated += number
		}
	}
	terminal.Infof("Headwords written as more entries than one: %d, in %d entries.", repeated, inRepeated)
	type count struct {
		id    int64
		count int
	}
	most := []count{}
	for id, number := range perWord {
		most = append(most, count{id, number})
	}
	sort.Slice(most, func(first, second int) bool { return most[first].count > most[second].count })
	for _, one := range most[:min(12, len(most))] {
		terminal.Infof("  %d phrases: %s", one.count, headwords[one.id])
	}
	random := rand.New(rand.NewPCG(1, 2))
	random.Shuffle(len(linkedRows), func(i, j int) { linkedRows[i], linkedRows[j] = linkedRows[j], linkedRows[i] })
	terminal.Info("Linked, at random:")
	for _, row := range linkedRows[:min(15, len(linkedRows))] {
		terminal.Infof("  %s  →  %s", row[1], row[3])
	}
	random.Shuffle(len(unlinkedRows), func(i, j int) { unlinkedRows[i], unlinkedRows[j] = unlinkedRows[j], unlinkedRows[i] })
	terminal.Info("Not linked, at random:")
	for _, row := range unlinkedRows[:min(10, len(unlinkedRows))] {
		terminal.Infof("  %s  (%s)", row[1], row[2])
	}
	if !command.write {
		terminal.Successf("Wrote %s and %s. Nothing was written to the database (give --write to save).", linkedFile,
			unlinkedFile)
		return nil
	}
	saved, err := phrases.Save(ctx, entries)
	if err != nil {
		return err
	}
	terminal.Successf("Saved %d words, %d phrases and %d links to the database. Wrote %s and %s.", saved.Words,
		saved.Phrases, saved.Links, linkedFile, unlinkedFile)
	return nil
}

func writeRows(path string, header []string, rows [][]string) error {
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()
	writer := csv.NewWriter(file)
	if err := writer.Write(header); err != nil {
		return err
	}
	if err := writer.WriteAll(rows); err != nil {
		return err
	}
	return file.Close()
}
