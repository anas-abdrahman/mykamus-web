// Package tables names every table, so that a migration and the queries name each one the same way.
package tables

// Language: the languages, scripts and kinds of words the dictionary knows.
const (
	Languages     = "language.languages"
	Scripts       = "language.scripts"
	PartsOfSpeech = "language.parts_of_speech"
	RelationTypes = "language.relation_types"
)

// Accounts and what they may do.
const (
	Users           = "identity.users"
	Roles           = "access.roles"
	Permissions     = "access.permissions"
	RolePermissions = "access.role_permissions"
	Suspensions     = "moderation.suspensions"
	AuditLog        = "moderation.audit_log"
)

// The dictionary itself.
const (
	Entries         = "lexicon.entries"
	Forms           = "lexicon.forms"
	PhraseWords     = "lexicon.phrase_words"
	Translations    = "translation.translations"
	Relations       = "semantics.relations"
	Roots           = "morphology.roots"
	EntryMorphology = "morphology.entry_morphology"
	Examples        = "corpus.examples"
	ExampleTexts    = "corpus.example_texts"
)

// Editing: the history of each entry, what visitors report and what the AI suggested.
const (
	Revisions            = "knowledge.revisions"
	Reports              = "knowledge.reports"
	AssistantSuggestions = "assistant.suggestions"
)

// Learning: shared word lists and each learner's progress.
const (
	Decks        = "learning.decks"
	DeckEntries  = "learning.deck_entries"
	StudyRecords = "progress.study_records"
)

// The community: members, their suggestions and what keeps it safe.
const (
	Profiles          = "community.profiles"
	Identities        = "community.identities"
	TermsAcceptances  = "community.terms_acceptances"
	Blocks            = "community.blocks"
	Corrections       = "community.corrections"
	CorrectionVotes   = "community.correction_votes"
	CorrectionReports = "community.correction_reports"
	LockedEntries     = "community.locked_entries"
	DeckReports       = "community.deck_reports"
)

// Sessions is the framework's table of signed-in browsers.
const Sessions = "sessions"

// Grammar: the sentences of nahwu, the i'rab of their words, and the teachers' reviews.
const (
	Sentences     = "grammar.sentences"
	SentenceWords = "grammar.sentence_words"
	IrabReviews   = "grammar.irab_reviews"
)
