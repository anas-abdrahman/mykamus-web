package syntax

import (
	"strings"

	"app/models"
	"app/modules/linguistics/engine"
	"app/modules/linguistics/malay/morphology"
	"app/modules/linguistics/stem"
)

// FeatureAspect is the aspect a kata bantu aspek gives, on it and on the word it helps.
const FeatureAspect engine.Feature = "aspect"

// Engine is the Malay syntax engine. It reads the kind of each word it can be sure of: the closed classes from its
// tables, and the verbs and nouns their affixes show (menulis, ditulis, bekerja; penulis, kebersihan); the voice of
// each verb and the aspect its kata bantu gives; and the mistakes of Tatabahasa Dewan a learner makes: a double
// intensifier (sangat cantik sekali), a noun doubled after a word that already says many (banyak buku-buku), a
// pronoun doubled (mereka-mereka), a passive in di- with a pronoun of the first or second person (dibaca oleh saya),
// and dari where daripada goes (lebih dari, dari saya).
type Engine struct {
	stemmer    *stem.Stemmer
	morphology *morphology.Engine
}

// NewEngine is the engine over a Malay stemmer, whose counts say which words the dictionary's meanings use.
func NewEngine(stemmer *stem.Stemmer) *Engine {
	return &Engine{stemmer: stemmer, morphology: morphology.NewEngine(stemmer)}
}

// Language is Malay.
func (*Engine) Language() models.Language { return models.LanguageMalay }

// Name is engine.Syntax.
func (*Engine) Name() engine.Name { return engine.Syntax }

// token is a word of a sentence: as written, in lower case, and whether it begins a sentence or clause.
type token struct {
	span        engine.Span
	text, lower string
	clauseStart bool
}

// clauseMarks end a sentence or a clause, and brackets set a part apart.
const clauseMarks = ".,;:!?()"

// tokensOf are the words of a text.
func tokensOf(text string) []token {
	spans := engine.Words(text)
	tokens := make([]token, len(spans))
	for index, span := range spans {
		written := engine.TextOf(text, span)
		clauseStart := index == 0
		if !clauseStart {
			between := engine.TextOf(text, engine.Span{Start: spans[index-1].End, End: span.Start})
			clauseStart = strings.ContainsAny(between, clauseMarks)
		}
		tokens[index] = token{span: span, text: written, lower: strings.ToLower(written), clauseStart: clauseStart}
	}
	return tokens
}

// passiveNote explains a passive verb in di- to a learner.
const passiveNote = "Kata kerja pasif di-: subjek menerima perbuatan. Pelaku diri ketiga boleh hadir selepasnya " +
	"(ditulis oleh Ali); pelaku diri pertama dan kedua mendahului kata kerja tanpa di- (buku itu saya tulis)."

// Analyze reads the words, voice, aspect and mistakes of a text.
func (malay *Engine) Analyze(text string) engine.Result {
	tokens := tokensOf(text)
	result := engine.Result{Language: malay.Language(), Engine: malay.Name(), Text: text,
		Readings: make([]engine.Reading, len(tokens)), Findings: []engine.Finding{}}
	for index, word := range tokens {
		features := map[engine.Feature]string{}
		result.Readings[index] = engine.Reading{Span: word.span, Text: word.text, Features: features,
			Confidence: engine.Likely}
		class, voice := malay.classOf(word.lower)
		if class != "" {
			features[engine.FeatureClass] = string(class)
		}
		if voice != "" {
			features[engine.FeatureVoice] = string(voice)
		}
		if voice == VoicePassive {
			result.Findings = append(result.Findings, engine.Finding{Span: word.span, Kind: engine.KindNote,
				Explanation: passiveNote, Confidence: engine.Likely})
		}
	}
	for index, word := range tokens {
		aspect, found := aspects[word.lower]
		if !found {
			continue
		}
		result.Readings[index].Features[FeatureAspect] = string(aspect)
		if helped := malay.helped(tokens, index); helped >= 0 {
			result.Readings[helped].Features[FeatureAspect] = string(aspect)
		}
	}
	for index := 0; index < len(tokens); index++ {
		found := malay.check(tokens, index)
		if found == nil {
			continue
		}
		span := engine.Span{Start: tokens[found.first].span.Start, End: tokens[found.last].span.End}
		for position := found.first; position <= found.last; position++ {
			result.Readings[position].Features[engine.FeatureMistake] = engine.HasMistake
			result.Readings[position].Confidence = found.confidence
		}
		result.Readings[found.first].Features[engine.FeatureSuggestion] = found.suggestion
		result.Findings = append(result.Findings, engine.Finding{Span: span, Kind: engine.KindMistake, Rule: found.rule,
			Explanation: found.explanation, Suggestion: found.suggestion, Confidence: found.confidence})
		index = found.last
	}
	return result
}

// helped is the position of the word a kata bantu aspek helps: the next word that is not of a closed class, past the
// modals and negations (sudah boleh pergi, belum tidur), in the same clause; or -1.
func (malay *Engine) helped(tokens []token, index int) int {
	for position := index + 1; position < len(tokens) && !tokens[position].clauseStart; position++ {
		word := tokens[position].lower
		switch class, _ := malay.classOf(word); {
		case class == ClassAuxiliary || class == ClassNegation:
			continue
		case class == "" || class == ClassVerb || class == ClassNoun:
			return position
		}
		return -1
	}
	return -1
}

// verbPrefixes are the prefixes that make a verb, with its voice.
var verbPrefixes = map[morphology.Prefix]Voice{morphology.PrefixMeN: VoiceActive, morphology.PrefixMemper: VoiceActive,
	morphology.PrefixBer: VoiceActive, morphology.PrefixDi: VoicePassive, morphology.PrefixDiper: VoicePassive}

// nounAffixes are the affixes that make a noun: penulis, pelajar, kebersihan, persatuan.
var nounAffixes = []morphology.Affixes{{Prefix: morphology.PrefixPeN}, {Prefix: morphology.PrefixPe},
	{Prefix: morphology.PrefixPeN, Suffix: morphology.SuffixAn},
	{Prefix: morphology.PrefixKe, Suffix: morphology.SuffixAn},
	{Prefix: morphology.PrefixPer, Suffix: morphology.SuffixAn}}

// classOf is the kind of a word, from the tables of the closed classes or from the affixes of a verb or a noun, and
// the voice of a verb.
func (malay *Engine) classOf(word string) (Class, Voice) {
	switch {
	case pronouns[word]:
		return ClassPronoun, ""
	case prepositions[word]:
		return ClassPreposition, ""
	case conjunctions[word]:
		return ClassConjunction, ""
	case aspects[word] != "", modals[word]:
		return ClassAuxiliary, ""
	case negations[word]:
		return ClassNegation, ""
	case intensifiers[word]:
		return ClassIntensifier, ""
	case quantifiers[word]:
		return ClassQuantifier, ""
	case questions[word]:
		return ClassQuestion, ""
	case strings.HasPrefix(word, classifierPrefix) && classifiers[strings.TrimPrefix(word, classifierPrefix)]:
		return ClassClassifier, ""
	}
	if strings.Contains(word, hyphen) {
		return "", ""
	}
	analysis := malay.morphology.Read(word)
	if !analysis.Explained || analysis.Root == word || malay.stemmer.Count(analysis.Root) == 0 {
		return "", ""
	}
	bare := morphology.Affixes{Prefix: analysis.Affixes.Prefix, Suffix: analysis.Affixes.Suffix}
	if voice, verb := verbPrefixes[bare.Prefix]; verb {
		return ClassVerb, voice
	}
	for _, affixes := range nounAffixes {
		if bare == affixes {
			return ClassNoun, ""
		}
	}
	return "", ""
}
