// Package commands holds the application's own console commands.
package commands

import laravel "go.laravel.com"

// All lists the commands.
var All = []laravel.Command{
	// The database is built by migrate --seed. These add to it later: an admin, a new round of corrections, the
	// phrases and senses again (or only measured).
	CreateAdmin{},
	CorrectDictionary{},
	&MeasurePhrases{},
	&GroupSenses{},

	// Measuring, without writing: how well the search and the stemmer answer, and the bab a verb takes.
	&EvaluateSearch{},
	&EvaluateStems{},
	SuggestBab{},
}
