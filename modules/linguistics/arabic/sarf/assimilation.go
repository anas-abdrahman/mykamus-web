package sarf

import (
	"slices"

	"app/modules/linguistics/arabic"
)

// Form 8 puts a ta after the first root letter (اِفْتَعَلَ). After some letters that ta changes (ibdal) or the two
// become one letter with a shadda (idgham):
//   - after ص and ض it becomes ط: اِصْطَبَرَ، اِضْطَرَبَ؛ after ط the two are written ط with a shadda: اِطَّلَعَ;
//   - after ز it becomes د: اِزْدَادَ؛ after د the two are written د with a shadda: اِدَّعَى;
//   - a waw or ya first, or a ta, becomes the ta, written with a shadda: اِتَّصَلَ، اِتَّسَرَ، اِتَّبَعَ;
//   - after ث، ذ and ظ the ta becomes that letter, written with a shadda: اِثَّنَى، اِذَّكَرَ، اِظَّلَمَ. Books also write
//     اِتَّأَرَ، اِدَّكَرَ and اِطَّلَمَ; the dictionary writes اِثَّنَى، اِذَّخَرَ، اِذَّكَرَ, so this is followed.

// formEightTa is what the ta of form 8 becomes after a first root letter, and whether the two are then written as one.
func formEightTa(first rune) (ta rune, joined bool) {
	switch first {
	case arabic.Sad, arabic.Dad:
		return arabic.Tah, false
	case arabic.Tah:
		return arabic.Tah, true
	case arabic.Zay:
		return arabic.Dal, false
	case arabic.Dal:
		return arabic.Dal, true
	case arabic.Waw, arabic.Ya, arabic.Ta:
		return arabic.Ta, true
	case arabic.Tha, arabic.Thal, arabic.Zah:
		return first, true
	}
	return arabic.Ta, false
}

// assimilateFormEight applies the change to one word of a form 8 verb: where its first root letter, with sukun, meets
// the ta. A word of another form, or of a first letter that changes nothing, comes back as it went.
func (verb Verb) assimilateFormEight(word string) string {
	if verb.Form != FormEight || word == "" {
		return word
	}
	first := verb.firstLetter()
	ta, joined := formEightTa(first)
	if ta == arabic.Ta && !joined {
		return word
	}
	wordLetters := arabic.Split(word)
	for index := 0; index+1 < len(wordLetters); index++ {
		if wordLetters[index].Character != first || !wordLetters[index].HasMark(arabic.Sukun) ||
			wordLetters[index+1].Character != arabic.Ta {
			continue
		}
		wordLetters[index+1].Character = ta
		if joined {
			wordLetters[index+1].Marks = append([]rune{arabic.Shadda}, wordLetters[index+1].Marks...)
			wordLetters = slices.Delete(wordLetters, index, index+1)
		}
		return arabic.Normal(arabic.Join(wordLetters))
	}
	return word
}
