package sarf

import "app/modules/linguistics/arabic"

// spell writes a word the rules made as it is written: each hamza on its seat, two hamzas in a row as one, and a
// waw with sukun after a kasra as ya. Words without a hamza or waw come out as they went in.
func spell(word string) string {
	if word == "" {
		return ""
	}
	ls := letters(word)
	ls = twoHamzas(ls)
	for i := range ls {
		if ls[i].r == arabic.Hamza {
			ls[i].r = seat(ls, i)
		}
	}
	ls = madda(ls)
	ls = longWaw(ls)
	return arabic.Normal(write(ls))
}

func write(ls []letter) string {
	runes := []rune{}
	for _, l := range ls {
		runes = append(runes, l.r)
		runes = append(runes, l.marks...)
	}
	return string(runes)
}

// own is the vowel or sukun a letter carries, or 0.
func (l letter) own() rune {
	if v := l.vowel(); v != 0 {
		return v
	}
	if l.has(arabic.Sukun) {
		return arabic.Sukun
	}
	return 0
}

// long says the letter lengthens the vowel before it: an alif, or a waw or ya with no mark of its own.
func (l letter) long() bool {
	return len(l.marks) == 0 && (l.r == arabic.Alif || l.r == arabic.Waw || l.r == arabic.Ya)
}

// twoHamzas: a hamza with a vowel then one with sukun become one long vowel: أَأْ is آ, أُؤْ is أُو, إِئْ is إِي.
func twoHamzas(ls []letter) []letter {
	out := []letter{}
	for i := 0; i < len(ls); i++ {
		if ls[i].r == arabic.Hamza && i+1 < len(ls) && ls[i+1].r == arabic.Hamza && ls[i+1].has(arabic.Sukun) {
			switch ls[i].vowel() {
			case arabic.Fatha:
				out = append(out, letter{r: arabic.AlifMadda})
				i++
				continue
			case arabic.Damma:
				out = append(out, ls[i], letter{r: arabic.Waw})
				i++
				continue
			case arabic.Kasra:
				out = append(out, ls[i], letter{r: arabic.Ya})
				i++
				continue
			}
		}
		out = append(out, ls[i])
	}
	return out
}

// seat chooses where the hamza at i sits, by the rules of writing it (qawa'id al-imla').
func seat(ls []letter, i int) rune {
	own := ls[i].own()
	if i == 0 {
		if own == arabic.Kasra {
			return arabic.HamzaUnderAlif
		}
		return arabic.HamzaOnAlif
	}
	prev := ls[i-1]
	before := prev.vowel() // 0 after a sukun or a long vowel
	if i == len(ls)-1 {
		// At the end of a word the vowel before decides.
		switch before {
		case arabic.Fatha:
			return arabic.HamzaOnAlif
		case arabic.Damma:
			return arabic.HamzaOnWaw
		case arabic.Kasra:
			return arabic.HamzaOnYa
		}
		return arabic.Hamza
	}
	switch {
	case prev.r == arabic.Ya && (prev.long() || prev.has(arabic.Sukun)):
		return arabic.HamzaOnYa
	case prev.long():
		// After a long vowel: on the line unless its own vowel is kasra or damma (سَائِل، تَسَاؤُل، تَسَاءَلَ).
		switch own {
		case arabic.Kasra:
			return arabic.HamzaOnYa
		case arabic.Damma:
			if prev.r == arabic.Alif {
				return arabic.HamzaOnWaw
			}
		}
		return arabic.Hamza
	}
	// In the middle the stronger of its own vowel and the one before decides: kasra, then damma, then fatha.
	for _, v := range []rune{arabic.Kasra, arabic.Damma, arabic.Fatha} {
		if own == v || before == v {
			switch v {
			case arabic.Kasra:
				return arabic.HamzaOnYa
			case arabic.Damma:
				return arabic.HamzaOnWaw
			}
			return arabic.HamzaOnAlif
		}
	}
	return arabic.HamzaOnAlif
}

// madda: a hamza on an alif with a fatha, then an alif, is written آ: قَرَأَا is قَرَآ.
func madda(ls []letter) []letter {
	out := []letter{}
	for i := 0; i < len(ls); i++ {
		if ls[i].r == arabic.HamzaOnAlif && ls[i].vowel() == arabic.Fatha && len(ls[i].marks) == 1 && i+1 < len(ls) && ls[i+1].r == arabic.Alif &&
			len(ls[i+1].marks) == 0 {
			out = append(out, letter{r: arabic.AlifMadda})
			i++
			continue
		}
		out = append(out, ls[i])
	}
	return out
}

// longWaw: a waw with sukun after a kasra is a ya (اِوْجَلْ is اِيجَلْ); after a damma it is a long waw (اُوجُهْ).
func longWaw(ls []letter) []letter {
	for i := 1; i < len(ls); i++ {
		if ls[i].r != arabic.Waw || len(ls[i].marks) != 1 || !ls[i].has(arabic.Sukun) {
			continue
		}
		switch ls[i-1].vowel() {
		case arabic.Kasra:
			ls[i] = letter{r: arabic.Ya}
		case arabic.Damma:
			ls[i] = letter{r: arabic.Waw}
		}
	}
	return ls
}
