package balaghah

import (
	"fmt"
	"slices"
	"strings"

	"app/models"
	"app/modules/linguistics/arabic"
	"app/modules/linguistics/arabic/wordforms"
	"app/modules/linguistics/engine"
)

// Verbs finds the verb a written word is a form of. wordforms.Index is one, over the dictionary's verbs.
type Verbs interface {
	Find(word string, most int) []wordforms.Match
}

// verbMatches is how many verbs a word is looked up against.
const verbMatches = 6

// Engine reads the styles of balaghah an Arabic text shows by a sign in its words, as the plan of ilmu Arab allows a
// machine: of ma'ani, whether each sentence is insya' (istifham, amr, nahy, nida', tamanni, tarajji) or khabar, and of
// what degree by its tools of taukid, and qasr by إِنَّمَا or a negation before إِلَّا; of bayan, tasybih by its tool;
// and of badi', tibaq by the table of opposites or a word said once negated, jinas of words a letter apart, and saja'.
// What rests on meaning (majaz, isti'arah, kinayah, the purpose of a style) is a teacher's: every reading is likely,
// and none is a mistake.
type Engine struct {
	verbs Verbs
}

// New is an engine that finds verbs with verbs; nil reads no word as a verb.
func New(verbs Verbs) *Engine { return &Engine{verbs: verbs} }

// Language is Arabic.
func (*Engine) Language() models.Language { return models.LanguageArabic }

// Name is engine.Balaghah.
func (*Engine) Name() engine.Name { return engine.Balaghah }

// token is a word of the text: as written, with its letters and marks; without its marks (plain), as the tools of
// the styles are compared, keeping its hamza (كَأَنَّ is not كَانَ); and without its hamza too (bare). stem is bare
// without a و or ف joined before it, content stem without the article and the letters joined before it.
type token struct {
	span                             engine.Span
	text, plain, bare, stem, content string
	letters                          []arabic.Letter
	// sentence is the number of the sentence the word is in; clauseEnd says a mark of a clause follows it, question
	// a question mark.
	sentence            int
	clauseEnd, question bool
}

// The marks that end a sentence, and those that end a clause within one.
const (
	sentenceMarks = ".!?\n" + string(arabic.QuestionMark)
	clauseMarks   = sentenceMarks + ",;:" + string(arabic.Comma) + string(arabic.Semicolon)
	questionMarks = "?" + string(arabic.QuestionMark)
)

// tokensOf are the words of a text, each with its sentence.
func tokensOf(text string) []token {
	spans := engine.Words(text)
	tokens := make([]token, len(spans))
	sentence := 0
	for index, span := range spans {
		written := engine.TextOf(text, span)
		plain := plainOf(written)
		stem := withoutConjunction(plain)
		tokens[index] = token{span: span, text: written, plain: plain, bare: bareOf(plain), stem: bareOf(stem),
			content: bareOf(withoutArticle(stem)), letters: arabic.Split(written), sentence: sentence}
		end := len([]rune(text))
		if index+1 < len(spans) {
			end = spans[index+1].Start
		}
		after := engine.TextOf(text, engine.Span{Start: span.End, End: end})
		tokens[index].clauseEnd = strings.ContainsAny(after, clauseMarks)
		tokens[index].question = strings.ContainsAny(after, questionMarks)
		if strings.ContainsAny(after, sentenceMarks) {
			sentence++
		}
	}
	return tokens
}

// plainOf is a word without its marks, with alif wasla a plain alif and alif maqsura ya, as the tools of the styles
// are compared.
func plainOf(word string) string {
	return strings.Map(func(character rune) rune {
		switch {
		case arabic.IsIgnorable(character) || character == arabic.DaggerAlif:
			return -1
		case character == arabic.AlifWasla:
			return arabic.Alif
		case character == arabic.AlifMaqsura:
			return arabic.Ya
		}
		return character
	}, word)
}

// bareOf is a word without its marks and with its hamza on alif a plain alif, as the words of tibaq, jinas and saja'
// are compared.
func bareOf(word string) string {
	return strings.Map(func(character rune) rune {
		if character == arabic.HamzaOnAlif || character == arabic.HamzaUnderAlif || character == arabic.AlifMadda {
			return arabic.Alif
		}
		return character
	}, plainOf(word))
}

// shortestStem is the fewest letters a word keeps once a letter joined before it is taken away.
const shortestStem = 3

// withoutConjunction is a plain word without the و or ف joined before it (وَهَلْ is هَلْ), if what is left is a word.
func withoutConjunction(plain string) string {
	letters := []rune(plain)
	if len(letters) > shortestStem && (letters[0] == arabic.Waw || letters[0] == arabic.Fa) {
		return string(letters[1:])
	}
	return plain
}

// article is al-, the article.
var article = string([]rune{arabic.Alif, arabic.Lam})

// withoutArticle is a plain word without the article and the preposition joined before it: الْبَحْرِ, بِالْقَلَمِ,
// لِلطَّالِبِ and كَالْبَحْرِ are بحر، قلم، طالب، بحر. A word that begins with a hamza (آلَة، إِلَخ) has no article.
func withoutArticle(plain string) string {
	letters := []rune(plain)
	switch {
	case len(letters) > 4 && slices.Contains([]rune{arabic.Ba, arabic.Kaf}, letters[0]) &&
		string(letters[1:3]) == article:
		return string(letters[3:])
	case len(letters) > 3 && letters[0] == arabic.Lam && letters[1] == arabic.Lam:
		return string(letters[2:])
	case len(letters) > 3 && string(letters[:2]) == article:
		return string(letters[2:])
	}
	return plain
}

// reading is what the engine finds in a text: the styles of each word, the parts of a tasybih, the emphases of each
// sentence, and the notes for a learner.
type reading struct {
	tokens   []token
	styles   []map[Style]bool
	parts    []string
	emphases map[int]int
	findings []engine.Finding
}

// mark gives words a style, with a note over them.
func (read *reading) mark(style Style, explanation string, positions ...int) {
	for _, position := range positions {
		read.styles[position][style] = true
	}
	first, last := slices.Min(positions), slices.Max(positions)
	read.findings = append(read.findings, engine.Finding{Kind: engine.KindNote, Rule: RuleStyle,
		Span:        engine.Span{Start: read.tokens[first].span.Start, End: read.tokens[last].span.End},
		Explanation: explanation, Confidence: engine.Likely})
}

// Analyze reads the styles of a text.
func (balaghah *Engine) Analyze(text string) engine.Result {
	tokens := tokensOf(text)
	read := &reading{tokens: tokens, styles: make([]map[Style]bool, len(tokens)), parts: make([]string, len(tokens)),
		emphases: map[int]int{}}
	for index := range tokens {
		read.styles[index] = map[Style]bool{}
	}
	balaghah.readInsya(read)
	balaghah.readTaukid(read)
	readQasr(read)
	readTasybih(read)
	readTibaq(read)
	readJinas(read)
	readSaja(read)
	result := engine.Result{Language: balaghah.Language(), Engine: balaghah.Name(), Text: text,
		Readings: make([]engine.Reading, len(tokens)), Findings: []engine.Finding{}}
	for index, word := range tokens {
		features := map[engine.Feature]string{}
		var styles []string
		for _, style := range styleOrder {
			if read.styles[index][style] {
				styles = append(styles, string(style))
			}
		}
		if len(styles) > 0 {
			features[FeatureStyle] = strings.Join(styles, manyStyles)
		}
		if read.parts[index] != "" {
			features[FeaturePart] = read.parts[index]
		}
		result.Readings[index] = engine.Reading{Span: word.span, Text: word.text, Features: features,
			Confidence: engine.Likely}
	}
	result.Findings = append(result.Findings, read.sentences(result.Readings)...)
	result.Findings = append(result.Findings, read.findings...)
	return result
}

// sentences gives the first word of each sentence what the sentence is, and notes it: insya' when a word shows a
// style of insya', otherwise khabar of the degree its emphases give.
func (read *reading) sentences(readings []engine.Reading) []engine.Finding {
	var findings []engine.Finding
	for _, sentence := range read.sentenceSpans() {
		first, last := sentence[0], sentence[1]
		kind := SentenceKhabarIbtidai
		switch emphases := read.emphases[read.tokens[first].sentence]; {
		case slices.ContainsFunc(read.styles[first:last+1], func(styles map[Style]bool) bool {
			for style := range styles {
				if insya[style] {
					return true
				}
			}
			return false
		}):
			kind = SentenceInsya
		case emphases >= inkariEmphases:
			kind = SentenceKhabarInkari
		case emphases >= talabiEmphases:
			kind = SentenceKhabarTalabi
		}
		readings[first].Features[FeatureSentence] = string(kind)
		findings = append(findings, engine.Finding{Kind: engine.KindNote, Rule: RuleSentence,
			Span:        engine.Span{Start: read.tokens[first].span.Start, End: read.tokens[last].span.End},
			Explanation: fmt.Sprintf(explainSentence, sentenceNotes[kind]), Confidence: engine.Likely})
	}
	return findings
}

// verbKinds are the kinds of form a word may be among the dictionary's verbs.
func (balaghah *Engine) verbKinds(word string) map[int]bool {
	kinds := map[int]bool{}
	if balaghah.verbs == nil {
		return kinds
	}
	for _, match := range balaghah.verbs.Find(word, verbMatches) {
		for _, kind := range []int{wordforms.Past, wordforms.PassivePast, wordforms.Present, wordforms.PassivePresent,
			wordforms.Imperative} {
			if match.Kind == wordforms.KindName(kind) {
				kinds[kind] = true
			}
		}
	}
	return kinds
}

// is says whether a word is one of a set, as written without its marks or after a و or ف joined before it (وَلَا،
// فَهَلْ), and its vowels agree with the table's where both write them.
func (word token) is(set map[string][]arabic.Letter) bool {
	if listed, found := set[word.plain]; found {
		return vowelsAgree(listed, word.letters)
	}
	letters := []rune(word.plain)
	if len(letters) <= 2 || letters[0] != arabic.Waw && letters[0] != arabic.Fa {
		return false
	}
	listed, found := set[string(letters[1:])]
	return found && vowelsAgree(listed, word.letters)
}

// vowelsAgree says whether a written word carries, on each letter but the last (whose vowel its case changes), the
// vowel or sukun the table writes there, where both write one. The words are read from their end, so a و or ف
// joined before the written word is passed over.
func vowelsAgree(listed, written []arabic.Letter) bool {
	for back := 2; back <= len(listed) && back <= len(written); back++ {
		one, other := listed[len(listed)-back].OwnMark(), written[len(written)-back].OwnMark()
		if one != 0 && other != 0 && one != other {
			return false
		}
	}
	return true
}

// hasMarks says whether a word is written with its marks.
func (word token) hasMarks() bool {
	return slices.ContainsFunc(word.letters, func(letter arabic.Letter) bool { return len(letter.Marks) > 0 })
}

// sentenceSpans are the first and last positions of each sentence.
func (read *reading) sentenceSpans() [][2]int {
	var spans [][2]int
	for first := 0; first < len(read.tokens); {
		last := first
		for last+1 < len(read.tokens) && read.tokens[last+1].sentence == read.tokens[first].sentence {
			last++
		}
		spans = append(spans, [2]int{first, last})
		first = last + 1
	}
	return spans
}

// lastLetter is the last letter of a word, with its marks.
func (word token) lastLetter() arabic.Letter {
	if len(word.letters) == 0 {
		return arabic.Letter{}
	}
	return word.letters[len(word.letters)-1]
}
