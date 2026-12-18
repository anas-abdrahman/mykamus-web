// Package commands holds the application's own console commands.
package commands

import laravel "go.laravel.com"

// All lists the commands.
var All = []laravel.Command{
	// Building the database: setup runs the next four in order (after migrate); db:carry copies an older database.
	Setup{},
	CreateAdmin{},
	ImportDictionary{},
	CorrectDictionary{},
	&MeasurePhrases{},
	&GroupSenses{},
	&CarryData{},

	// Measuring, without writing: how well the search and the stemmer answer, and the bab a verb takes.
	&EvaluateSearch{},
	&EvaluateStems{},
	SuggestBab{},
}
