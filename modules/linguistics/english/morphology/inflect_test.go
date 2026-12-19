package morphology

import (
	"strings"
	"testing"
)

// The forms a teacher checks: every rule of spelling, and the irregular words, in British English.
func TestConjugate(t *testing.T) {
	for verb, want := range map[string][4]string{
		// base: third person, past, past participle, present participle
		"walk":   {"walks", "walked", "walked", "walking"},
		"watch":  {"watches", "watched", "watched", "watching"},
		"fix":    {"fixes", "fixed", "fixed", "fixing"},
		"study":  {"studies", "studied", "studied", "studying"},
		"play":   {"plays", "played", "played", "playing"},
		"go":     {"goes", "went", "gone", "going"},
		"do":     {"does", "did", "done", "doing"},
		"have":   {"has", "had", "had", "having"},
		"be":     {"is", "was", "been", "being"},
		"make":   {"makes", "made", "made", "making"},
		"live":   {"lives", "lived", "lived", "living"},
		"see":    {"sees", "saw", "seen", "seeing"},
		"agree":  {"agrees", "agreed", "agreed", "agreeing"},
		"die":    {"dies", "died", "died", "dying"},
		"lie":    {"lies", "lay", "lain", "lying"},
		"dye":    {"dyes", "dyed", "dyed", "dyeing"},
		"age":    {"ages", "aged", "aged", "ageing"},
		"stop":   {"stops", "stopped", "stopped", "stopping"},
		"run":    {"runs", "ran", "run", "running"},
		"quit":   {"quits", "quit", "quit", "quitting"},
		"rain":   {"rains", "rained", "rained", "raining"},
		"visit":  {"visits", "visited", "visited", "visiting"},
		"open":   {"opens", "opened", "opened", "opening"},
		"begin":  {"begins", "began", "begun", "beginning"},
		"prefer": {"prefers", "preferred", "preferred", "preferring"},
		"travel": {"travels", "travelled", "travelled", "travelling"},
		"cancel": {"cancels", "cancelled", "cancelled", "cancelling"},
		"appeal": {"appeals", "appealed", "appealed", "appealing"},
		"panic":  {"panics", "panicked", "panicked", "panicking"},
		"learn":  {"learns", "learnt", "learnt", "learning"},
		"write":  {"writes", "wrote", "written", "writing"},
		"swim":   {"swims", "swam", "swum", "swimming"},
		"get":    {"gets", "got", "got", "getting"},
		"forget": {"forgets", "forgot", "forgotten", "forgetting"},
		"show":   {"shows", "showed", "shown", "showing"},
	} {
		conjugation := Conjugate(verb)
		got := [4]string{conjugation.ThirdPerson.Word, conjugation.Past.Word, conjugation.PastParticiple.Word,
			conjugation.PresentParticiple.Word}
		if got != want {
			t.Errorf("%s: %v, want %v", verb, got, want)
		}
	}
}

func TestAlternativesAreRead(t *testing.T) {
	if learnt := Conjugate("learn").Past; !learnt.Writes("learned") || !learnt.Writes("learnt") {
		t.Errorf("learn: %+v", learnt)
	}
	if proven := Conjugate("prove").PastParticiple; proven.Word != "proved" || !proven.Writes("proven") {
		t.Errorf("prove: %+v", proven)
	}
}

func TestPlural(t *testing.T) {
	for noun, want := range map[string]string{
		"book": "books", "box": "boxes", "church": "churches", "wish": "wishes", "bus": "buses", "city": "cities",
		"day": "days", "potato": "potatoes", "photo": "photos", "radio": "radios", "knife": "knives",
		"leaf": "leaves", "roof": "roofs", "child": "children", "man": "men", "person": "people", "sheep": "sheep",
		"crisis": "crises", "criterion": "criteria", "quiz": "quizzes", "datum": "data",
	} {
		if got := Plural(noun).Word; got != want {
			t.Errorf("%s: %s, want %s", noun, got, want)
		}
	}
}

func TestCompare(t *testing.T) {
	for adjective, want := range map[string][2]string{
		"tall": {"taller", "tallest"}, "big": {"bigger", "biggest"}, "large": {"larger", "largest"},
		"happy": {"happier", "happiest"}, "new": {"newer", "newest"}, "simple": {"simpler", "simplest"},
		"narrow": {"narrower", "narrowest"}, "beautiful": {"more beautiful", "most beautiful"},
		"careful": {"more careful", "most careful"}, "good": {"better", "best"}, "bad": {"worse", "worst"},
		"far": {"further", "furthest"}, "cruel": {"crueller", "cruellest"},
	} {
		comparison := Compare(adjective)
		if got := [2]string{comparison.Comparative.Word, comparison.Superlative.Word}; got != want {
			t.Errorf("%s: %v, want %v", adjective, got, want)
		}
	}
}

func TestDerive(t *testing.T) {
	for _, test := range []struct{ word, suffix, want string }{
		{"quick", suffixLy, "quickly"}, {"happy", suffixLy, "happily"}, {"gentle", suffixLy, "gently"},
		{"basic", suffixLy, "basically"}, {"kind", suffixNess, "kindness"}, {"happy", suffixNess, "happiness"},
		{"pay", suffixMent, "payment"}, {"shy", suffixLy, "shyly"},
	} {
		if got := Derive(test.word, test.suffix).Word; got != test.want {
			t.Errorf("%s + -%s: %s, want %s", test.word, test.suffix, got, test.want)
		}
	}
}

// Every form the rules write is explained in Malay, so a learner reads why.
func TestEveryChangedSpellingIsExplained(t *testing.T) {
	for _, verb := range []string{"study", "stop", "travel", "panic", "make", "die", "go", "watch"} {
		for _, built := range []Built{Conjugate(verb).ThirdPerson, Conjugate(verb).Past,
			Conjugate(verb).PresentParticiple} {
			if len(built.Steps) == 0 || strings.TrimSpace(built.Steps[0].Explanation) == "" {
				t.Errorf("%s → %s has no explanation", verb, built.Word)
			}
		}
	}
}
