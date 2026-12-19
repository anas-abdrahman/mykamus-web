/** The sentences of nahwu and the i'rab of their words, as the server sends them. */

export type SentenceWord = {
    id: number;
    position: number;
    text: string;
    entry_id: number | null;
    word_type: string;
    role: string;
    state: string;
    sign: string;
    sign_kind: string;
    irab_text: string;
    origin: string;
};

export type Sentence = {
    id: number;
    text: string;
    translation_ms: string;
    translation_en: string;
    level: number;
    source: string;
    review_status: string;
    approvals: number;
    words: SentenceWord[];
    created_at: string;
};

export type IrabReview = {
    reviewer_id: number;
    reviewer_name: string;
    decision: string;
    note: string;
    created_at: string;
};

/** One value of a list, with how a learner (Malay) and a kitab (Arabic) name it. */
export type Option = { value: string; malay: string; arabic: string };

export type Options = {
    word_types: Option[];
    roles: Option[];
    states: Option[];
    signs: Option[];
    sign_kinds: Option[];
};

/** The decisions a teacher makes of a sentence's i'rab (models.ReviewDecision). */
export const Decision = { Approve: 'approve', Reject: 'reject' } as const;

/** The review statuses of a sentence (models.ReviewStatus). */
export const ReviewStatus = { Unverified: 'unverified', Verified: 'verified', Rejected: 'rejected' } as const;

export const statusNames: Record<string, string> = {
    [ReviewStatus.Unverified]: 'Waiting for review',
    [ReviewStatus.Verified]: 'Published',
    [ReviewStatus.Rejected]: 'Rejected',
};

/** Who wrote a word's i'rab: the engine's rules or a person (models.Origin). */
export const Origin = { Rule: 'rule', Person: 'person' } as const;

/** Where a sentence comes from (models.SentenceSource). */
export const Source = { Teacher: 'teacher', Quran: 'quran', Hadith: 'hadith', Textbook: 'textbook' } as const;

export const sourceNames: Record<string, string> = {
    [Source.Teacher]: 'Written by a teacher',
    [Source.Quran]: 'Quran',
    [Source.Hadith]: 'Hadith',
    [Source.Textbook]: 'Textbook',
};
