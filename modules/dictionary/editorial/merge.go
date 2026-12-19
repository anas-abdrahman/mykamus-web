package editorial

import (
	"slices"
	"strings"

	"app/models"
	"app/modules/dictionary"
	"app/modules/linguistics/arabic"
)

// formListSeparator separates the related forms written in one field.
var formListSeparator = string(arabic.Comma) + " "

// Merge folds entries that say the same thing into the first: it gets the related forms, plurals and examples of all,
// and the others are hidden. Nothing is erased, so their ids still answer.
func Merge(same []models.Content) []models.Content {
	merged := slices.Clone(same)
	keep := &merged[0]
	for index := range merged[1:] {
		other := &merged[index+1]
		keep.Form = joinForms(keep.Form, other.Form)
		keep.Plural = joinForms(keep.Plural, other.Plural)
		for _, example := range other.Examples {
			if !slices.Contains(keep.Examples, example) {
				keep.Examples = append(keep.Examples, example)
			}
		}
		if keep.Root == "" {
			keep.Root = other.Root
		}
		if keep.WordType == "" {
			keep.WordType = other.WordType
		}
		other.Hidden = true
	}
	return merged
}

func joinForms(first, second string) string {
	all := append(dictionary.Forms(first), dictionary.Forms(second)...)
	return strings.Join(dictionary.Forms(strings.Join(all, formListSeparator)), formListSeparator)
}
