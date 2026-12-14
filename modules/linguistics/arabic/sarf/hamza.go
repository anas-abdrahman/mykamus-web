package sarf

// spell writes a word the rules made as it is written: each hamza on its seat, two hamzas in a row as one, and a
// waw with sukun after a kasra as ya. Words without a hamza or waw come out as they went in.
func spell(word string) string {
	if word == "" {
		return ""
	}
	ls := letters(word)
	ls = twoHamzas(ls)
	for i := range ls {
		if ls[i].r == hamza {
			ls[i].r = seat(ls, i)
		}
	}
	ls = madda(ls)
	ls = longWaw(ls)
	return Normal(write(ls))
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
	if l.has(sukun) {
		return sukun
	}
	return 0
}

// long says the letter lengthens the vowel before it: an alif, or a waw or ya with no mark of its own.
func (l letter) long() bool {
	return len(l.marks) == 0 && (l.r == alif || l.r == waw || l.r == ya)
}

// twoHamzas: a hamza with a vowel then one with sukun become one long vowel: أَأْ is آ, أُؤْ is أُو, إِئْ is إِي.
func twoHamzas(ls []letter) []letter {
	out := []letter{}
	for i := 0; i < len(ls); i++ {
		if ls[i].r == hamza && i+1 < len(ls) && ls[i+1].r == hamza && ls[i+1].has(sukun) {
			switch ls[i].vowel() {
			case fatha:
				out = append(out, letter{r: 'آ'})
				i++
				continue
			case damma:
				out = append(out, ls[i], letter{r: waw})
				i++
				continue
			case kasra:
				out = append(out, ls[i], letter{r: ya})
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
		if own == kasra {
			return 'إ'
		}
		return 'أ'
	}
	prev := ls[i-1]
	before := prev.vowel() // 0 after a sukun or a long vowel
	if i == len(ls)-1 {
		// At the end of a word the vowel before decides.
		switch before {
		case fatha:
			return 'أ'
		case damma:
			return 'ؤ'
		case kasra:
			return 'ئ'
		}
		return 'ء'
	}
	switch {
	case prev.r == ya && (prev.long() || prev.has(sukun)):
		return 'ئ'
	case prev.long():
		// After a long vowel: on the line unless its own vowel is kasra or damma (سَائِل، تَسَاؤُل، تَسَاءَلَ).
		switch own {
		case kasra:
			return 'ئ'
		case damma:
			if prev.r == alif {
				return 'ؤ'
			}
		}
		return 'ء'
	}
	// In the middle the stronger of its own vowel and the one before decides: kasra, then damma, then fatha.
	for _, v := range []rune{kasra, damma, fatha} {
		if own == v || before == v {
			switch v {
			case kasra:
				return 'ئ'
			case damma:
				return 'ؤ'
			}
			return 'أ'
		}
	}
	return 'أ'
}

// madda: a hamza on an alif with a fatha, then an alif, is written آ: قَرَأَا is قَرَآ.
func madda(ls []letter) []letter {
	out := []letter{}
	for i := 0; i < len(ls); i++ {
		if ls[i].r == 'أ' && ls[i].vowel() == fatha && len(ls[i].marks) == 1 && i+1 < len(ls) && ls[i+1].r == alif &&
			len(ls[i+1].marks) == 0 {
			out = append(out, letter{r: 'آ'})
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
		if ls[i].r != waw || len(ls[i].marks) != 1 || !ls[i].has(sukun) {
			continue
		}
		switch ls[i-1].vowel() {
		case kasra:
			ls[i] = letter{r: ya}
		case damma:
			ls[i] = letter{r: waw}
		}
	}
	return ls
}
