package sarf

import "strings"

// How sarf books name a verb's form: by the letters of its root and how many are added, and for a bare verb of three
// letters by its bab. The numbers I to XV are a Western habit the books do not use.

// categoryNames name the forms as the books do.
var categoryNames = map[int]string{
	1:                          "Thulathi mujarrad",
	2:                          "Thulathi mazid satu huruf",
	3:                          "Thulathi mazid satu huruf",
	4:                          "Thulathi mazid satu huruf",
	5:                          "Thulathi mazid dua huruf",
	6:                          "Thulathi mazid dua huruf",
	7:                          "Thulathi mazid dua huruf",
	8:                          "Thulathi mazid dua huruf",
	9:                          "Thulathi mazid dua huruf",
	10:                         "Thulathi mazid tiga huruf",
	FormNineLengthened:         "Thulathi mazid tiga huruf",
	FormQuadriliteral:          "Ruba'i mujarrad",
	FormQuadriliteralReflexive: "Ruba'i mazid satu huruf",
	FormQuadriliteralDoubled:   "Ruba'i mazid dua huruf",
}

// Category names the verb's form as the books do: "Thulathi mazid dua huruf".
func Category(form int) string { return categoryNames[form] }

// bab is the verb that names the bab of a bare verb of three letters (نَصَرَ، ضَرَبَ، فَتَحَ، عَلِمَ، حَسِبَ، كَرُمَ), or "".
func (verb Verb) bab() string {
	if verb.Form != 1 || verb.ActiveUnknown {
		return ""
	}
	name, ok := babNames[verb.babVowelsPair()]
	if !ok {
		return ""
	}
	verbName, _, _ := strings.Cut(name, " (")
	return verbName
}
