// Package sentences shows learners the sentences of nahwu teachers approved, with the i'rab of each word.
package sentences

import (
	"net/http"
	"strconv"

	"go.laravel.com/head"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
	"app/modules/dictionary"
	"app/modules/grammar"
	"app/modules/linguistics/arabic/nahwu"
)

// sentencesPerLevel is how many sentences of a level the list shows.
const sentencesPerLevel = 100

// Word is a part of a sentence with the names of its i'rab.
type Word struct {
	models.SentenceWord
	Names nahwu.WordNames `json:"names"`
}

// Index lists the published sentences of a level.
func Index(r *web.Request) *web.Response {
	level := models.FirstGrammarLevel
	if number, ok := dictionary.Number(r.URL.Query().Get("level")); ok &&
		number >= models.FirstGrammarLevel && number <= models.LastGrammarLevel {
		level = int(number)
	}
	found, err := grammar.List(r, models.ReviewVerified, level, sentencesPerLevel)
	if err != nil {
		return web.Fail(err)
	}
	head.Merge(r, head.Head{Title: "Nahwu · level " + strconv.Itoa(level)})
	return inertia.Render("Nahwu", inertia.Props{
		"level": level, "first_level": models.FirstGrammarLevel, "last_level": models.LastGrammarLevel,
		"sentences": found,
	})
}

// Show is a published sentence with its words coloured by role and the i'rab of each.
func Show(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Abort(http.StatusNotFound)
	}
	sentence, err := grammar.Published(r, id)
	if err != nil {
		return web.Fail(err)
	}
	words := make([]Word, len(sentence.Words))
	for index, word := range sentence.Words {
		words[index] = Word{SentenceWord: word, Names: nahwu.NamesOf(word)}
	}
	head.Merge(r, head.Head{Title: sentence.Text, Description: sentence.TranslationMs})
	return inertia.Render("NahwuSentence", inertia.Props{"sentence": sentence, "words": words})
}
