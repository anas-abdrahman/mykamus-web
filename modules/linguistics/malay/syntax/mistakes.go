package syntax

import (
	"fmt"
	"strings"
	"unicode"
	"unicode/utf8"

	"app/modules/linguistics/engine"
	"app/modules/linguistics/malay/morphology"
)

// The rules the engine checks, from Tatabahasa Dewan, so that a teacher can check each and a learner can read why a
// sentence is wrong.
const (
	RuleDoubleIntensifier engine.Rule = "ms.syntax.double_intensifier"
	RulePluralDoubled     engine.Rule = "ms.syntax.plural_doubled"
	RulePronounDoubled    engine.Rule = "ms.syntax.pronoun_doubled"
	RulePassivePronoun    engine.Rule = "ms.syntax.passive_pronoun"
	RuleDaripada          engine.Rule = "ms.syntax.daripada"
)

// mistake is a run of words written wrongly, from first to last, with their right form and why.
type mistake struct {
	first, last int
	suggestion  string
	rule        engine.Rule
	explanation string
	confidence  engine.Confidence
}

// longestIntensified is how many words a leading intensifier and sekali may hold between them: sangat cantik sekali,
// amat besar hati sekali.
const longestIntensified = 2

// check is the mistake that begins at a word, if any.
func (malay *Engine) check(tokens []token, index int) *mistake {
	for _, rule := range []func([]token, int) *mistake{malay.checkDoubleIntensifier, malay.checkPassivePronoun,
		malay.checkDoubled, malay.checkDaripada} {
		if found := rule(tokens, index); found != nil {
			return found
		}
	}
	return nil
}

// checkDoubleIntensifier finds a leading intensifier with sekali after the same word: sangat cantik sekali is
// sangat cantik or cantik sekali. sekali lagi and sekali gus (once) are not intensifiers.
func (*Engine) checkDoubleIntensifier(tokens []token, index int) *mistake {
	if !leadingIntensifiers[tokens[index].lower] {
		return nil
	}
	for last := index + 2; last <= index+1+longestIntensified && last < len(tokens); last++ {
		if tokens[last].clauseStart || leadingIntensifiers[tokens[last-1].lower] {
			return nil
		}
		if tokens[last].lower != wordSekali {
			continue
		}
		if last+1 < len(tokens) && !tokens[last+1].clauseStart && notIntensifyingSekali[tokens[last+1].lower] {
			return nil
		}
		words := []string{}
		for _, word := range tokens[index:last] {
			words = append(words, word.text)
		}
		strengthened := strings.ToLower(strings.Join(words[1:], " "))
		return &mistake{first: index, last: last, suggestion: strings.Join(words, " "), rule: RuleDoubleIntensifier,
			confidence: engine.Certain, explanation: fmt.Sprintf(
				"Dua kata penguat untuk satu kata adjektif: pilih satu sahaja, %s %s atau %s sekali.",
				tokens[index].lower, strengthened, strengthened)}
	}
	return nil
}

// checkDoubled finds a noun doubled after a word that already says many (banyak buku-buku is banyak buku, para
// guru-guru para guru), and a pronoun doubled (mereka-mereka is mereka). A word that is always written doubled
// (kanak-kanak), or that the dictionary's meanings use more often doubled than not, is left.
func (malay *Engine) checkDoubled(tokens []token, index int) *mistake {
	word := tokens[index]
	once, again, doubled := strings.Cut(word.lower, hyphen)
	if !doubled || once != again || reduplicated[word.lower] {
		return nil
	}
	single := word.text[:len(once)]
	if pronouns[once] {
		return &mistake{first: index, last: index, suggestion: single, rule: RulePronounDoubled,
			confidence: engine.Certain, explanation: fmt.Sprintf(
				"Kata ganti nama tidak digandakan untuk menunjukkan jamak: %s sudah merujuk kepada orang itu.", once)}
	}
	if index == 0 || tokens[index].clauseStart || !quantifiers[tokens[index-1].lower] ||
		malay.stemmer.Count(once) <= malay.stemmer.Count(word.lower) {
		return nil
	}
	return &mistake{first: index, last: index, suggestion: single, rule: RulePluralDoubled, confidence: engine.Certain,
		explanation: fmt.Sprintf("%s sudah menunjukkan jamak, jadi kata nama selepasnya tidak digandakan: %s %s.",
			tokens[index-1].lower, tokens[index-1].lower, once)}
}

// checkPassivePronoun finds a passive in di- whose doer is a pronoun of the first or second person: dibaca oleh saya
// is saya baca, as in buku itu saya baca. Such a doer goes before the verb, which drops di-.
func (malay *Engine) checkPassivePronoun(tokens []token, index int) *mistake {
	if index+2 >= len(tokens) || tokens[index+1].lower != wordOleh || !firstAndSecond[tokens[index+2].lower] ||
		tokens[index+1].clauseStart || tokens[index+2].clauseStart {
		return nil
	}
	analysis := malay.morphology.Read(tokens[index].lower)
	if !analysis.Explained || analysis.Affixes.Prefix != morphology.PrefixDi &&
		analysis.Affixes.Prefix != morphology.PrefixDiper {
		return nil
	}
	without := morphology.Affixes{Suffix: analysis.Affixes.Suffix}
	if analysis.Affixes.Prefix == morphology.PrefixDiper {
		without.Prefix = morphology.PrefixPer
	}
	verb := morphology.Build(analysis.Root, without).Word
	pronoun := tokens[index+2].lower
	return &mistake{first: index, last: index + 2, suggestion: likeCase(tokens[index].text, pronoun+" "+verb),
		rule: RulePassivePronoun, confidence: engine.Certain, explanation: fmt.Sprintf(
			"Dalam ayat pasif, pelaku diri pertama dan kedua (%s) mendahului kata kerja tanpa awalan di- dan tanpa "+
				"oleh: %s %s.", pronoun, pronoun, verb)}
}

// checkDaripada finds dari where daripada goes: after a comparison or a word that takes it (lebih daripada, berbeza
// daripada, terdiri daripada), and before a person (daripada saya). dari is for a place, a time or a direction.
func (*Engine) checkDaripada(tokens []token, index int) *mistake {
	if tokens[index].lower != wordDari || tokens[index].clauseStart {
		return nil
	}
	reason := ""
	switch {
	case index > 0 && takesDaripada[tokens[index-1].lower]:
		reason = fmt.Sprintf("%s mengambil daripada, bukan dari.", tokens[index-1].lower)
	case index > 1 && comparing[tokens[index-2].lower] && !tokens[index-1].clauseStart &&
		(index+1 >= len(tokens) || !placesAndTimes[tokens[index+1].lower]):
		reason = fmt.Sprintf("Perbandingan %s %s mengambil daripada, bukan dari.", tokens[index-2].lower,
			tokens[index-1].lower)
	case index+1 < len(tokens) && pronouns[tokens[index+1].lower] && !tokens[index+1].clauseStart:
		reason = fmt.Sprintf("daripada dipakai sebelum orang (%s); dari untuk tempat, masa dan arah.",
			tokens[index+1].lower)
	default:
		return nil
	}
	return &mistake{first: index, last: index, suggestion: likeCase(tokens[index].text, wordDaripada),
		rule: RuleDaripada, confidence: engine.Certain, explanation: reason}
}

// likeCase writes a suggestion with a capital first letter when the word written had one.
func likeCase(written, suggestion string) string {
	first, _ := utf8.DecodeRuneInString(written)
	if !unicode.IsUpper(first) {
		return suggestion
	}
	head, size := utf8.DecodeRuneInString(suggestion)
	return string(unicode.ToUpper(head)) + suggestion[size:]
}
