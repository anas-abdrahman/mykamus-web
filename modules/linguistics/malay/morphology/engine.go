package morphology

import (
	"fmt"
	"strings"

	"app/models"
	"app/modules/linguistics/engine"
	"app/modules/linguistics/stem"
)

// The features a Malay reading gives besides its root (engine.FeatureRoot). Affixes names them all as grammar books
// do ("meN- -kan"); the others name one kind each, and are left out when the word has none.
const (
	FeatureAffixes       engine.Feature = "affixes"
	FeaturePrefix        engine.Feature = "prefix"
	FeatureSuffix        engine.Feature = "suffix"
	FeaturePossessive    engine.Feature = "possessive"
	FeatureParticle      engine.Feature = "particle"
	FeatureReduplication engine.Feature = "reduplication"
)

// Reduplication is how a word repeats its root (penggandaan).
type Reduplication string

const (
	NoReduplication Reduplication = ""
	// Full repeats the whole word (kanak-kanak, berlari-lari, sayur-sayuran).
	Full Reduplication = "penuh"
	// Rhyming repeats it with its first sound changed (lauk-pauk, sayur-mayur).
	Rhyming Reduplication = "berentak"
)

// hyphen joins the two halves of a word written twice.
const hyphen = "-"

// Analysis is how a word is built: its root, its affixes and any reduplication, with why it is written so.
type Analysis struct {
	Root          string
	Affixes       Affixes
	Reduplication Reduplication
	Steps         []Step
	// Explained is false when the affixes the rules know do not write the word from its root.
	Explained bool
}

// Engine is the Malay morphology engine. It reads the root of each word as the dictionary's meanings show it, then
// finds the affixes that write the word from that root by the rules of Build, so that every analysis it gives is one
// it can also make.
type Engine struct {
	stemmer *stem.Stemmer
}

// NewEngine is the engine over a Malay stemmer, made by NewStemmer.
func NewEngine(stemmer *stem.Stemmer) *Engine { return &Engine{stemmer: stemmer} }

// Language is Malay.
func (*Engine) Language() models.Language { return models.LanguageMalay }

// Name is engine.Morphology.
func (*Engine) Name() engine.Name { return engine.Morphology }

// Analyze reads how each word of the text is built, and explains it in notes.
func (malay *Engine) Analyze(text string) engine.Result {
	result := engine.Result{Language: malay.Language(), Engine: malay.Name(), Text: text,
		Readings: []engine.Reading{}, Findings: []engine.Finding{}}
	for _, span := range engine.Words(text) {
		word := engine.TextOf(text, span)
		analysis := malay.Read(word)
		confidence := engine.Likely
		if !analysis.Explained {
			confidence = engine.Unknown
		}
		result.Readings = append(result.Readings, engine.Reading{Span: span, Text: word,
			Features: analysis.features(), Confidence: confidence})
		for _, step := range analysis.Steps {
			result.Findings = append(result.Findings, engine.Finding{Span: span, Kind: engine.KindNote, Rule: step.Rule,
				Explanation: step.Explanation, Confidence: confidence})
		}
	}
	return result
}

// Read reads how one word is built.
func (malay *Engine) Read(word string) Analysis {
	word = strings.ToLower(word)
	first, second, twice := strings.Cut(word, hyphen)
	if !twice {
		return malay.readOnce(word)
	}
	analysis := malay.readOnce(first)
	switch {
	case second == first, second == analysis.Root:
		analysis.Reduplication = Full
		analysis.Steps = append(analysis.Steps, Step{RuleReduplication,
			fmt.Sprintf("Penggandaan penuh: %s diulang menjadi %s.", second, word)})
	case second == first+written(SuffixAn) && analysis.Affixes == (Affixes{}):
		analysis.Reduplication, analysis.Affixes.Suffix = Full, SuffixAn
		analysis.Steps = append(analysis.Steps, Step{RuleReduplication,
			fmt.Sprintf("Penggandaan penuh berimbuhan: %s diulang, dengan akhiran -an, menjadi %s.", first, word)})
	case len(first) == len(second) && len(first) > 1 && first[1:] == second[1:]:
		analysis.Reduplication = Rhyming
		analysis.Steps = append(analysis.Steps, Step{RuleReduplication,
			fmt.Sprintf("Penggandaan berentak: %s diulang dengan bunyi awal berubah menjadi %s.", first, word)})
	default:
		return Analysis{Root: word, Explained: false, Steps: []Step{{RuleUnexplained,
			"Penggandaan perkataan ini belum dapat dihuraikan oleh kaedah."}}}
	}
	return analysis
}

// readOnce reads a word written once: the affixes that, by the rules, write it from the root the stemmer finds.
func (malay *Engine) readOnce(word string) Analysis {
	root := malay.stemmer.Stem(word)
	for _, prefix := range prefixes {
		for _, suffix := range suffixesOf[prefix] {
			for _, possessive := range possessives {
				for _, particle := range particles {
					affixes := Affixes{Prefix: prefix, Suffix: suffix, Possessive: possessive, Particle: particle}
					if built := Build(root, affixes); built.Word == word {
						return Analysis{Root: root, Affixes: affixes, Steps: built.Steps, Explained: true}
					}
				}
			}
		}
	}
	return Analysis{Root: root, Explained: false, Steps: []Step{{RuleUnexplained,
		fmt.Sprintf("Kata dasar %s dijumpai, tetapi imbuhan %s belum dapat dihuraikan oleh kaedah.", root, word)}}}
}

// features are what an analysis says about its word, leaving out the kinds of affix it has none of.
func (analysis Analysis) features() map[engine.Feature]string {
	features := map[engine.Feature]string{engine.FeatureRoot: analysis.Root}
	for feature, value := range map[engine.Feature]string{
		FeatureAffixes:       analysis.Affixes.String(),
		FeaturePrefix:        string(analysis.Affixes.Prefix),
		FeatureSuffix:        string(analysis.Affixes.Suffix),
		FeaturePossessive:    string(analysis.Affixes.Possessive),
		FeatureParticle:      string(analysis.Affixes.Particle),
		FeatureReduplication: string(analysis.Reduplication),
	} {
		if value != "" {
			features[feature] = value
		}
	}
	return features
}
