package models

// RelationType is how one word is related to another, as the relation types of the language data name it. The first
// word is the type of the second: "the first is a plural of the second".
type RelationType string

const (
	RelationSynonym     RelationType = "synonym"
	RelationAntonym     RelationType = "antonym"
	RelationRelated     RelationType = "related"
	RelationDerivedFrom RelationType = "derived_from"
	RelationFeminineOf  RelationType = "feminine_of"
	RelationPluralOf    RelationType = "plural_of"
	RelationBroader     RelationType = "broader"
	RelationCollocation RelationType = "collocation"
)

// RelationTypes are all the relations someone can record.
func RelationTypes() []RelationType {
	return []RelationType{
		RelationSynonym, RelationAntonym, RelationRelated, RelationDerivedFrom, RelationFeminineOf, RelationPluralOf,
		RelationBroader, RelationCollocation,
	}
}

// WordType is the kind of word an entry is, as language.parts_of_speech names it.
type WordType string

const (
	WordNoun      WordType = "noun"
	WordVerb      WordType = "verb"
	WordParticle  WordType = "particle"
	WordAdjective WordType = "adjective"
	WordPhrase    WordType = "phrase"
)

// WordTypes are all the kinds of word an entry can be given.
func WordTypes() []WordType {
	return []WordType{WordNoun, WordVerb, WordParticle, WordAdjective, WordPhrase}
}

// WordTypeCodes are the kinds of word as plain text, for validating a form.
func WordTypeCodes() []string {
	codes := make([]string, 0, len(WordTypes()))
	for _, wordType := range WordTypes() {
		codes = append(codes, string(wordType))
	}
	return codes
}

// Language is the code of a language the dictionary is written or explained in, one of language.languages.
type Language string

const (
	LanguageArabic  Language = "ar"
	LanguageMalay   Language = "ms"
	LanguageEnglish Language = "en"
)

// Languages are all the languages of the dictionary: the Arabic it explains, then the languages it explains it in.
func Languages() []Language { return []Language{LanguageArabic, LanguageMalay, LanguageEnglish} }

// Script is the code of a writing system, one of language.scripts.
type Script string

const (
	ScriptArabic Script = "Arab"
	ScriptLatin  Script = "Latn"
)

// ScriptOf is the writing system a language of the dictionary is written in.
func ScriptOf(language Language) Script {
	if language == LanguageArabic {
		return ScriptArabic
	}
	return ScriptLatin
}

// Transitivity is how many objects a verb takes, which the nahwu engine reads to know what a sentence needs.
type Transitivity string

const (
	// Intransitive verbs take no object (lazim): جَلَسَ.
	Intransitive Transitivity = "intransitive"
	// Transitive verbs take one object (muta'addi): كَتَبَ.
	Transitive Transitivity = "transitive"
	// Ditransitive verbs take two objects: أَعْطَى.
	Ditransitive Transitivity = "ditransitive"
)

// Transitivities are all the kinds of transitivity a verb entry can be given.
func Transitivities() []Transitivity { return []Transitivity{Intransitive, Transitive, Ditransitive} }
