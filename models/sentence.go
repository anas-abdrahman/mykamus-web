package models

import "time"

// Sentence is an Arabic sentence for nahwu, fully voweled, with the i'rab of each of its words.
type Sentence struct {
	ID            int64          `json:"id"`
	Text          string         `json:"text"`
	TranslationMs string         `json:"translation_ms"`
	TranslationEn string         `json:"translation_en"`
	Level         int            `json:"level"`
	Source        SentenceSource `json:"source"`
	ReviewStatus  ReviewStatus   `json:"review_status"`
	Approvals     int            `json:"approvals"`
	Words         []SentenceWord `json:"words"`
	CreatedAt     time.Time      `json:"created_at"`
}

// SentenceWord is one part of a sentence and its i'rab: a word, or a preposition written onto the noun after it.
type SentenceWord struct {
	ID       int64           `json:"id"`
	Position int             `json:"position"`
	Text     string          `json:"text"`
	EntryID  *int64          `json:"entry_id"`
	WordType GrammarWordType `json:"word_type"`
	Role     GrammarRole     `json:"role"`
	State    CaseState       `json:"state"`
	Sign     CaseSign        `json:"sign"`
	SignKind SignKind        `json:"sign_kind"`
	IrabText string          `json:"irab_text"`
	Origin   Origin          `json:"origin"`
}

// IrabReview is what a teacher decided of a sentence's i'rab.
type IrabReview struct {
	ReviewerID   int64          `json:"reviewer_id"`
	ReviewerName string         `json:"reviewer_name"`
	Decision     ReviewDecision `json:"decision"`
	Note         string         `json:"note"`
	CreatedAt    time.Time      `json:"created_at"`
}
