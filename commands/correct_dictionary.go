package commands

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"go.laravel.com/console"
	"go.laravel.com/model"

	"app/database/queries"
	"app/database/repository"
	"app/models"
	"app/modules/dictionary"
	"app/modules/dictionary/editorial"
	"app/services"
)

// CorrectionsFolder holds the checked corrections, one file a round, applied in the order of their names
// (2026-12-14-1-corrections.jsonl, then 2026-12-14-2-review.jsonl). A new round is a new file: one already applied
// is left as it is, since each line says the text it was written for.
const CorrectionsFolder = "resources/data/corrections"

// correctionFiles are the files of CorrectionsFolder in the order they are applied.
func correctionFiles() ([]string, error) {
	files, err := filepath.Glob(filepath.Join(CorrectionsFolder, "*.jsonl"))
	if err != nil {
		return nil, err
	}
	if len(files) == 0 {
		return nil, fmt.Errorf("no corrections in %s", CorrectionsFolder)
	}
	slices.Sort(files)
	return files, nil
}

// pendingReview starts the note of every draft that waits for a person.
const pendingReview = "pending_human_review"

// CorrectDictionary publishes the corrections, folds repeated entries into one and leaves unconfirmed translations
// as drafts. Running it again does nothing more.
type CorrectDictionary struct{}

// Name is what you type to run the command.
func (CorrectDictionary) Name() string { return "dictionary:correct" }

// Description is shown by the list command.
func (CorrectDictionary) Description() string {
	return "Publish the checked corrections and merge repeated entries"
}

// fix is one line of the file. A field left out stays as it is.
type fix struct {
	ID int64 `json:"id"`
	// Was is the Malay text the fix was written for.
	Was     string  `json:"was"`
	Arabic  *string `json:"arabic"`
	Malay   *string `json:"malay"`
	English *string `json:"english"`
	Form    *string `json:"form"`
	// Review is the question for a person. The suggested meanings go into the draft only.
	Review         string  `json:"review"`
	SuggestMalay   *string `json:"suggest_malay"`
	SuggestEnglish *string `json:"suggest_english"`
}

// Run applies the file on behalf of the first admin.
func (CorrectDictionary) Run(ctx context.Context, c *console.Console) error {
	admin, err := model.Query[models.User]().WhereEq("role", string(models.Admin)).OrderBy("id").First(ctx)
	if err != nil {
		return fmt.Errorf("an admin must publish the corrections (run admin:create): %w", err)
	}

	files, err := correctionFiles()
	if err != nil {
		return err
	}
	for _, path := range files {
		corrected, skipped, err := correct(ctx, admin, path)
		if err != nil {
			return err
		}
		c.Successf("%s: corrected %d entries; %d had changed and were left alone.", path, corrected, skipped)
	}

	hidden, err := merge(ctx, admin)
	if err != nil {
		return err
	}
	c.Successf("Hid %d repeated entries.", hidden)

	waiting, err := draftForReview(ctx, admin, files)
	if err != nil {
		return err
	}
	c.Successf("Left %d drafts waiting for a person.", waiting)
	return nil
}

func readFixes(path string) (fixes []fix, err error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer func() { err = errors.Join(err, file.Close()) }()

	lines := bufio.NewScanner(file)
	for lines.Scan() {
		var want fix
		if err := json.Unmarshal(lines.Bytes(), &want); err != nil {
			return nil, fmt.Errorf("read %s: %w", path, err)
		}
		fixes = append(fixes, want)
	}
	return fixes, lines.Err()
}

// change writes the given fields over the content; a nil field stays as it is.
func change(content models.Content, arabic, malay, english, form *string) models.Content {
	for _, field := range []struct {
		to   *string
		from *string
	}{{&content.Arabic, arabic}, {&content.Malay, malay}, {&content.English, english}, {&content.Form, form}} {
		if field.from != nil {
			*field.to = *field.from
		}
	}
	return dictionary.Tidy(content)
}

func correct(ctx context.Context, admin models.User, path string) (corrected, skipped int, err error) {
	fixes, err := readFixes(path)
	if err != nil {
		return 0, 0, err
	}

	corrections := map[int64]editorial.Correction{}
	for _, want := range fixes {
		record, err := dictionary.Read(ctx, want.ID)
		if err != nil {
			return 0, 0, fmt.Errorf("entry %d: %w", want.ID, err)
		}
		content := record.Content()
		after := change(content, want.Arabic, want.Malay, want.English, want.Form)
		switch {
		case content.Arabic == after.Arabic && content.Malay == after.Malay &&
			content.English == after.English && content.Form == after.Form:
		case content.Malay != want.Was:
			skipped++
		default:
			corrections[want.ID] = editorial.Correction{Content: after, Note: "Semakan data 14 Disember 2026"}
		}
	}
	if len(corrections) == 0 {
		return 0, skipped, nil
	}
	return len(corrections), skipped, editorial.PublishAll(ctx, admin, corrections)
}

// draftForReview saves one unpublished draft per question in the files. An entry that already has a draft, or was
// asked about before, is left alone.
func draftForReview(ctx context.Context, admin models.User, files []string) (int, error) {
	fixes := []fix{}
	for _, path := range files {
		read, err := readFixes(path)
		if err != nil {
			return 0, err
		}
		fixes = append(fixes, read...)
	}

	waiting := 0
	for _, want := range fixes {
		if want.Review == "" {
			continue
		}
		asked, err := repository.Queries(ctx).ListEntryRevisions(ctx, want.ID)
		if err != nil {
			return 0, fmt.Errorf("entry %d: %w", want.ID, err)
		}
		if slices.ContainsFunc(asked, func(revision queries.KnowledgeRevision) bool {
			return revision.Status != string(models.Published) || strings.HasPrefix(revision.Note.String, pendingReview)
		}) {
			continue
		}
		record, err := dictionary.Read(ctx, want.ID)
		if err != nil {
			return 0, fmt.Errorf("entry %d: %w", want.ID, err)
		}
		note := pendingReview + ": " + want.Review + " (Disediakan oleh AI, belum disahkan.)"
		content := change(record.Content(), nil, want.SuggestMalay, want.SuggestEnglish, nil)
		if err := editorial.SaveDraft(ctx, admin, want.ID, editorial.Correction{Content: content, Note: note}); err != nil {
			return 0, fmt.Errorf("entry %d: %w", want.ID, err)
		}
		waiting++
	}
	return waiting, nil
}

// merge folds each set of entries with the same Arabic and meanings into the one with the lowest id.
func merge(ctx context.Context, admin models.User) (int, error) {
	words, err := services.From(ctx).Dictionary.Current(ctx)
	if err != nil {
		return 0, err
	}
	groups := map[string][]int64{}
	for _, entry := range words.Check()[dictionary.Duplicate] {
		key := entry.Arabic + "\x00" + dictionary.NormalizeLatin(entry.Malay) + "\x00" + dictionary.NormalizeLatin(entry.English)
		groups[key] = append(groups[key], entry.ID)
	}

	corrections := map[int64]editorial.Correction{}
	hidden := 0
	for _, ids := range groups {
		slices.Sort(ids)
		same := make([]models.Content, len(ids))
		for i, id := range ids {
			record, err := dictionary.Read(ctx, id)
			if err != nil {
				return 0, fmt.Errorf("entry %d: %w", id, err)
			}
			same[i] = record.Content()
		}
		for i, content := range editorial.Merge(same) {
			if i == 0 && content.Form == same[0].Form && content.Plural == same[0].Plural &&
				len(content.Examples) == len(same[0].Examples) {
				continue
			}
			note := fmt.Sprintf("Entri berulang: digabungkan ke #%d", ids[0])
			corrections[ids[i]] = editorial.Correction{Content: dictionary.Tidy(content), Note: note}
		}
		hidden += len(ids) - 1
	}
	if len(corrections) == 0 {
		return 0, nil
	}
	return hidden, editorial.PublishAll(ctx, admin, corrections)
}
