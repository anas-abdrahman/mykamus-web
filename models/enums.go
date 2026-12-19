package models

// The values the database allows in its status and kind columns. Each list function returns every value, in the order
// the migrations check them.

// EntryKind tells a word from a phrase built of words.
type EntryKind string

const (
	EntryWord   EntryKind = "word"
	EntryPhrase EntryKind = "phrase"
)

// EntryKinds are all the kinds of entry.
func EntryKinds() []EntryKind { return []EntryKind{EntryWord, EntryPhrase} }

// FormKinds are the kinds of term kept as forms of the Arabic; meanings are translations.
func FormKinds() []TermKind { return []TermKind{Headword, Related, Plural, Spelling} }

// RevisionStatuses are all the steps of a correction.
func RevisionStatuses() []RevisionStatus { return []RevisionStatus{Draft, Reviewed, Published} }

// Roles are all the kinds of account.
func Roles() []Role { return []Role{Admin, Moderator, Learner} }

// Origin is who made a row: the rules, a person, the first import or the AI.
type Origin string

const (
	OriginRule   Origin = "rule"
	OriginPerson Origin = "person"
	OriginImport Origin = "import"
	OriginAI     Origin = "ai"
)

// Deciders are who decides what the rules work out: the rules themselves, until a person decides otherwise.
func Deciders() []Origin { return []Origin{OriginRule, OriginPerson} }

// Sources are where knowledge a person checks comes from.
func Sources() []Origin { return []Origin{OriginPerson, OriginImport, OriginAI} }

// ReviewStatus is whether a person has checked a piece of knowledge.
type ReviewStatus string

const (
	ReviewUnverified ReviewStatus = "unverified"
	ReviewVerified   ReviewStatus = "verified"
	ReviewRejected   ReviewStatus = "rejected"
)

// ReviewStatuses are all the states of a check.
func ReviewStatuses() []ReviewStatus {
	return []ReviewStatus{ReviewUnverified, ReviewVerified, ReviewRejected}
}

// PhraseBasis is how the rules know which word a phrase is built on.
type PhraseBasis string

const (
	// BasisMeaning: the word's meaning appears in the phrase's meaning.
	BasisMeaning PhraseBasis = "meaning"
	// BasisOnly: the word is the only entry spelt so.
	BasisOnly PhraseBasis = "only"
	// BasisSpelling: the spelling alone matches; such a link is not shown.
	BasisSpelling PhraseBasis = "spelling"
)

// PhraseBases are all the ways a phrase is linked to a word.
func PhraseBases() []PhraseBasis { return []PhraseBasis{BasisMeaning, BasisOnly, BasisSpelling} }

// CorrectionStatus says where a member's suggestion is.
type CorrectionStatus string

const (
	CorrectionPending  CorrectionStatus = "pending"
	CorrectionApproved CorrectionStatus = "approved"
	CorrectionRejected CorrectionStatus = "rejected"
	// CorrectionOutdated: the word changed before the suggestion was decided.
	CorrectionOutdated CorrectionStatus = "outdated"
	// CorrectionUndone: an admin took back what was approved.
	CorrectionUndone CorrectionStatus = "undone"
)

// CorrectionStatuses are all the states of a suggestion.
func CorrectionStatuses() []CorrectionStatus {
	return []CorrectionStatus{CorrectionPending, CorrectionApproved, CorrectionRejected, CorrectionOutdated, CorrectionUndone}
}

// ReportStatus says whether a member's report waits for a moderator.
type ReportStatus string

const (
	ReportOpen   ReportStatus = "open"
	ReportClosed ReportStatus = "closed"
)

// ReportStatuses are all the states of a report.
func ReportStatuses() []ReportStatus { return []ReportStatus{ReportOpen, ReportClosed} }

// ReportReason is why a member reports something.
type ReportReason string

const (
	ReasonSpam      ReportReason = "spam"
	ReasonAbuse     ReportReason = "abuse"
	ReasonWrong     ReportReason = "wrong"
	ReasonCopyright ReportReason = "copyright"
	ReasonOther     ReportReason = "other"
)

// ReportReasons are all the reasons a member may give.
func ReportReasons() []ReportReason {
	return []ReportReason{ReasonSpam, ReasonAbuse, ReasonWrong, ReasonCopyright, ReasonOther}
}

// Skill is what a learner practises with a word.
type Skill string

const (
	SkillMeaning  Skill = "meaning"
	SkillSpelling Skill = "spelling"
)

// Skills are all the skills a learner practises.
func Skills() []Skill { return []Skill{SkillMeaning, SkillSpelling} }

// NeverCounted is the counted day of a study record whose word was never yet recalled or missed. Days are counted
// from 1 January 1970, so every real day is zero or more.
const NeverCounted = -1

// Direction is which way a script is read.
type Direction string

const (
	LeftToRight Direction = "ltr"
	RightToLeft Direction = "rtl"
)

// Directions are both ways a script is read.
func Directions() []Direction { return []Direction{LeftToRight, RightToLeft} }

// Permission is something a role may do, one of access.permissions.
type Permission string

const (
	// PermissionCreateContent is taking part: suggesting corrections, voting and making word lists.
	PermissionCreateContent Permission = "content.create"
	// PermissionModerate is handling reports, hiding what should not be there and suspending accounts.
	PermissionModerate Permission = "content.moderate"
)

// Permissions are all the things a role may be allowed.
func Permissions() []Permission { return []Permission{PermissionCreateContent, PermissionModerate} }
