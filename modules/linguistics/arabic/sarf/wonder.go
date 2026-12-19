package sarf

import (
	"strings"

	"app/modules/linguistics/arabic"
)

// The verb of wonder (fi'il al-ta'ajjub) says how much a thing is so: مَا أَكْرَمَهُ (how generous he is!) and أَكْرِمْ بِهِ.
// A bare verb whose meaning can be more or less makes it from its own letters. Any other verb says it with أَشَدَّ and
// its masdar: مَا أَشَدَّ اِسْتِخْرَاجَهُ، أَشْدِدْ بِاسْتِخْرَاجِهِ.

// Wonder is the two forms of the verb of wonder, said of "him" (ـهُ).
type Wonder struct {
	First  string `json:"first"`
	Second string `json:"second"`
}

var (
	wonderWhat = string([]rune{arabic.Mim, arabic.Fatha, arabic.Alif})                                                                     // مَا
	ofHim      = string([]rune{arabic.Heh, arabic.Damma})                                                                                  // ـهُ
	withHim    = string([]rune{arabic.Ba, arabic.Kasra, arabic.Heh, arabic.Kasra})                                                         // بِهِ
	withPrefix = string([]rune{arabic.Ba, arabic.Kasra})                                                                                   // بِـ
	ofHimAfter = string([]rune{arabic.Heh, arabic.Kasra})                                                                                  // ـهِ
	moreStrong = string([]rune{arabic.Hamza, arabic.Fatha, arabic.Shin, arabic.Fatha, arabic.Dal, arabic.Shadda, arabic.Fatha})            // أَشَدَّ
	beStrong   = string([]rune{arabic.Hamza, arabic.Fatha, arabic.Shin, arabic.Sukun, arabic.Dal, arabic.Kasra, arabic.Dal, arabic.Sukun}) // أَشْدِدْ
)

// wonder makes the verb of wonder of a verb, or nil when it has none the rules can write.
func (verb Verb) wonder(table Table) *Wonder {
	if verb.Form == FormOne && !verb.ActiveUnknown && !verb.DropsHamza {
		first, middle, last := verb.firstLetter(), verb.middleLetter(), verb.lastLetter()
		switch {
		case verb.Kind == Naqis && middle != arabic.UnknownWeak:
			return &Wonder{
				First:  wonderWhat + " " + spellWord(arabic.Compose(arabic.Hamza, arabic.Fatha, first, arabic.Sukun, middle, arabic.Fatha, arabic.Alif)+ofHim),
				Second: spellWord(arabic.Compose(arabic.Hamza, arabic.Fatha, first, arabic.Sukun, middle, arabic.Kasra)) + " " + withHim,
			}
		case verb.Kind == Mudaaf:
			return &Wonder{
				First:  wonderWhat + " " + spellWord(arabic.Compose(arabic.Hamza, arabic.Fatha, first, arabic.Fatha, last, arabic.Shadda, arabic.Fatha)+ofHim),
				Second: spellWord(arabic.Compose(arabic.Hamza, arabic.Fatha, first, arabic.Sukun, last, arabic.Kasra, last, arabic.Sukun)) + " " + withHim,
			}
		case (verb.Kind == Sound || verb.Kind == Mithal || verb.Kind == Ajwaf) && middle != arabic.UnknownWeak &&
			last != arabic.UnknownWeak:
			return &Wonder{
				First:  wonderWhat + " " + spellWord(arabic.Compose(arabic.Hamza, arabic.Fatha, first, arabic.Sukun, middle, arabic.Fatha, last, arabic.Fatha)+ofHim),
				Second: spellWord(arabic.Compose(arabic.Hamza, arabic.Fatha, first, arabic.Sukun, middle, arabic.Kasra, last, arabic.Sukun)) + " " + withHim,
			}
		}
	}
	// Otherwise with أَشَدَّ and the masdar, when it is known.
	masdar := table.Noun
	if masdar == "" {
		return nil
	}
	stem := []rune(masdar)
	if stem[len(stem)-1] == arabic.TaMarbuta {
		stem[len(stem)-1] = arabic.Ta
	}
	// After بِـ the hamza that drops is written bare: بِاسْتِخْرَاجِهِ.
	bare := string(stem)
	if letters := arabic.Split(bare); len(letters) > 0 && isWaslAlif(letters[0].Character) {
		letters[0].Marks = nil
		bare = arabic.Join(letters)
	}
	return &Wonder{
		First:  wonderWhat + " " + spellWord(moreStrong) + " " + respell(string(stem)+string(arabic.Fatha)+ofHim),
		Second: spellWord(beStrong) + " " + strings.TrimSpace(respell(withPrefix+bare+string(arabic.Kasra)+ofHimAfter)),
	}
}
