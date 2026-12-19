// Package words shows the page of one word.
package words

import (
	"context"
	"fmt"
	"math/rand/v2"
	"net/http"
	"strings"

	"go.laravel.com/config"
	"go.laravel.com/head"
	"go.laravel.com/head/jsonld"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/modules/community/corrections"
	"app/modules/dictionary"
	"app/modules/dictionary/relations"
	"app/modules/linguistics/arabic/sarf"
	"app/modules/linguistics/arabic/wordforms"
	"app/services"
)

// Show is one word, at an address such as /word/41204-buku.
func Show(r *web.Request) *web.Response {
	words, err := services.From(r).Dictionary.Current(r)
	if err != nil {
		return web.Fail(err)
	}
	entry := words.BySlug(r.PathValue("slug"))
	if entry == nil {
		// A copy hidden in favour of another entry leads to it.
		if number, _, _ := strings.Cut(r.PathValue("slug"), "-"); number != "" {
			if id, ok := dictionary.Number(number); ok {
				if kept := words.CopyOf(id); kept != nil {
					return web.Redirect("/word/" + kept.Slug)
				}
			}
		}
		return web.Abort(http.StatusNotFound)
	}

	described := describe(entry, config.From(r).App.URL)
	// Every sense of a word has its page, but the word is one: search engines are pointed at the main entry's.
	if main := words.MainOf(entry); main != entry {
		described.Canonical = head.CanonicalURL("/word/" + main.Slug)
	}
	head.Merge(r, described)

	related, err := Related(r, words, entry.ID)
	if err != nil {
		return web.Fail(err)
	}

	checked := false
	if services.From(r).Community {
		if checked, err = corrections.Checked(r, entry.ID); err != nil {
			return web.Fail(err)
		}
	}

	return inertia.Render("Word", inertia.Props{
		"entry": entry, "detail": words.Detail(entry), "related": related, "checked": checked,
		"tasrif": Tasrif(r, entry), "family": Family(r, words, entry),
		"phrases": firstOf(words.PhrasesOf(entry.ID), mostPhrases), "phrase_total": len(words.PhrasesOf(entry.ID)),
		"built_on": words.WordsOf(entry.ID), "senses": words.SensesOf(entry.ID),
	})
}

// mostPhrases is the most phrases a word's page lists.
const mostPhrases = 60

// firstOf is at most the first count entries, never nil.
func firstOf(entries []*dictionary.Entry, count int) []*dictionary.Entry {
	if entries == nil {
		return []*dictionary.Entry{}
	}
	return entries[:min(count, len(entries))]
}

// FormEntries lists the dictionary's headwords for the word forms index.
func FormEntries(words *dictionary.Dictionary) []wordforms.Entry {
	entries := make([]wordforms.Entry, 0, words.Len())
	for position := range words.Len() {
		entry := words.At(uint64(position))
		entries = append(entries, wordforms.Entry{ID: entry.ID, Headword: entry.Arabic})
	}
	return entries
}

// mostFamily is the most words of one root a page lists.
const mostFamily = 60

// FamilyMember is a word of the same root as the page's word, with what it is and its mizan.
type FamilyMember struct {
	Label string            `json:"label"`
	Mizan string            `json:"mizan,omitempty"`
	Word  *dictionary.Entry `json:"word"`
}

// Family is the root of an entry and the dictionary words of that root, read by the rules of sarf, while tasrif is
// switched on and the index is built; otherwise nil. The page does not wait for the index to be built.
func Family(ctx context.Context, words *dictionary.Dictionary, entry *dictionary.Entry) any {
	if !services.From(ctx).Tasrif {
		return nil
	}
	index := services.From(ctx).WordForms.IndexIfReady(words, func() []wordforms.Entry { return FormEntries(words) })
	if index == nil {
		return nil
	}
	root, members := index.Family(entry.ID)
	if root == "" || len(members) < 2 {
		return nil
	}
	listed := []FamilyMember{}
	for _, member := range members {
		if found := words.Find(member.EntryID); found != nil && len(listed) < mostFamily {
			listed = append(listed, FamilyMember{member.Label, member.Mizan, found})
		}
	}
	return map[string]any{"root": root, "members": listed, "total": len(members)}
}

// Tasrif conjugates the word when it is a verb the rules cover and tasrif is switched on; otherwise nil.
func Tasrif(ctx context.Context, entry *dictionary.Entry) *sarf.Table {
	if !services.From(ctx).Tasrif {
		return nil
	}
	verb, verbText, err := sarf.ParsePhrase(entry.Arabic)
	if err != nil {
		return nil
	}
	table, err := sarf.Conjugate(verb)
	if err != nil {
		return nil
	}
	if verbText != entry.Arabic {
		table.PhraseVerb = verbText
	}
	return &table
}

// RelatedWord is a word with a verified relation to another.
type RelatedWord struct {
	Relation relations.Role    `json:"relation"`
	Word     *dictionary.Entry `json:"word"`
}

// Related lists the words a person has verified as related. Words hidden from visitors are left out.
func Related(ctx context.Context, words *dictionary.Dictionary, id int64) ([]RelatedWord, error) {
	links, err := relations.Of(ctx, id)
	if err != nil {
		return nil, err
	}
	related := []RelatedWord{}
	for _, link := range links {
		if word := words.Find(link.EntryID); word != nil {
			related = append(related, RelatedWord{Relation: link.Relation, Word: word})
		}
	}
	return related, nil
}

// Random goes to a different word every time.
func Random(r *web.Request) *web.Response {
	words, err := services.From(r).Dictionary.Current(r)
	if err != nil {
		return web.Fail(err)
	}
	entry := words.At(rand.Uint64())
	if entry == nil {
		return web.Abort(http.StatusNotFound)
	}
	return web.Redirect("/word/" + entry.Slug)
}

// describe tells search engines and chat apps what the page holds.
func describe(entry *dictionary.Entry, url string) head.Head {
	title := entry.Title()
	meanings := fmt.Sprintf("Malay: %s. English: %s.", entry.Malay, entry.English)

	return head.Head{
		Title:       title + " — " + entry.Malay,
		Description: title + " — " + meanings,
		Images: []head.Image{{
			URL:    "/og/" + entry.Slug,
			Alt:    fmt.Sprintf("%s: %s in Malay, %s in English", title, entry.Malay, entry.English),
			Width:  1200,
			Height: 630,
		}},
		Schemas: []head.Schema{jsonld.Thing{
			"@type":       "DefinedTerm",
			"name":        title,
			"description": meanings,
			"inLanguage":  "ar",
			"url":         url + "/word/" + entry.Slug,
			"inDefinedTermSet": map[string]any{
				"@type": "DefinedTermSet",
				"name":  "MyKamus Arabic–Malay–English dictionary",
				"url":   url + "/",
			},
		}},
	}
}
