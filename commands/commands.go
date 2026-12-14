// Package commands holds the application's own console commands.
package commands

import laravel "go.laravel.com"

// All lists the commands.
var All = []laravel.Command{
	ImportDictionary{},
	CreateAdmin{},
	CorrectDictionary{},
	SuggestBab{},
	&MeasurePhrases{},
	&GroupSenses{},
	&EvaluateSearch{},
	&CarryData{},
	&EvaluateStems{},
}
