package sarf

import "strings"

// How sarf books name a verb's form: by the letters of its root and how many are added, and for a bare verb of three
// letters by its bab. The form numbers (FormOne to FormTen) are a Western habit the books do not use: they only name
// the forms in the code.

// categoryNames name the forms as the books do.
var categoryNames = map[int]string{
	FormOne:                    "Thulathi mujarrad",
	FormTwo:                    "Thulathi mazid, one letter added",
	FormThree:                  "Thulathi mazid, one letter added",
	FormFour:                   "Thulathi mazid, one letter added",
	FormFive:                   "Thulathi mazid, two letters added",
	FormSix:                    "Thulathi mazid, two letters added",
	FormSeven:                  "Thulathi mazid, two letters added",
	FormEight:                  "Thulathi mazid, two letters added",
	FormNine:                   "Thulathi mazid, two letters added",
	FormTen:                    "Thulathi mazid, three letters added",
	FormNineLengthened:         "Thulathi mazid, three letters added",
	FormQuadriliteral:          "Ruba'i mujarrad",
	FormQuadriliteralReflexive: "Ruba'i mazid, one letter added",
	FormQuadriliteralDoubled:   "Ruba'i mazid, two letters added",
}

// Category names the verb's form as the books do: "Thulathi mazid, two letters added".
func Category(form int) string { return categoryNames[form] }

// bab is the verb that names the bab of a bare verb of three letters (نَصَرَ، ضَرَبَ، فَتَحَ، عَلِمَ، حَسِبَ، كَرُمَ), or "".
func (verb Verb) bab() string {
	if verb.Form != FormOne || verb.ActiveUnknown {
		return ""
	}
	name, ok := babNames[verb.babVowelsPair()]
	if !ok {
		return ""
	}
	verbName, _, _ := strings.Cut(name, " (")
	return verbName
}
