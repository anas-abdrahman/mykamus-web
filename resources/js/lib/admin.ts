export type Staff = { name: string; role: 'admin'; can_edit: boolean };

export type RevisionStatus = 'draft' | 'reviewed' | 'published';

export type Example = { arabic: string; malay: string; english: string };

/** What the AI proposes for a word. Empty text means it was not sure. */
export type AiSuggestion = {
    malay: string;
    english: string;
    word_type: string;
    root: string;
    plural: string;
    examples: Example[];
    notes: string;
};

/** An entry as a person reads and writes it. */
export type Words = {
    arabic: string;
    /** Related forms, separated by "،". */
    form: string;
    /** Meanings separated by ",", and by ";" between senses. */
    malay: string;
    english: string;
    word_type: string;
    root: string;
    plural: string;
    examples: Example[];
    hidden: boolean;
};

export type Revision = {
    id: number;
    entry_id: number;
    content: Words;
    note: string | null;
    status: RevisionStatus;
    version: number | null;
    author_id: number;
    reviewer_id: number | null;
    publisher_id: number | null;
    updated_at: string;
};

/** One line of a list of entries. */
export type Line = { id: number; arabic: string; malay: string; english: string };

export type Report = { id: number; entry_id: number; message: string; created_at: string };

export type Problem =
    | 'no_english'
    | 'no_malay'
    | 'same_meaning'
    | 'numbers'
    | 'odd_symbols'
    | 'long_word'
    | 'english_in_malay'
    | 'duplicate';

export const problemNames: Record<Problem, { name: string; hint: string }> = {
    english_in_malay: {
        name: 'English in the Malay',
        hint: 'English text seems mixed into the Malay. Open the entry, check the suggestion, then publish.',
    },
    no_malay: { name: 'No Malay', hint: 'Entries with no Malay meaning yet.' },
    duplicate: { name: 'Repeated entry', hint: 'The Arabic and its meanings are the same. Hide one of them.' },
    odd_symbols: {
        name: 'Odd symbols',
        hint: 'A symbol, an Arabic letter or an unclosed bracket in the meaning.',
    },
    long_word: { name: 'Joined words', hint: 'A very long word: maybe a space is missing.' },
    same_meaning: { name: 'Malay same as English', hint: 'Maybe one of them is not translated yet.' },
    numbers: { name: 'Has a number', hint: 'Check whether the number is really part of the meaning.' },
    no_english: { name: 'No English', hint: 'Entries with no English meaning yet.' },
};

/** Staff names by id. */
export type People = Record<string, string>;

export const statusNames: Record<RevisionStatus, string> = {
    draft: 'Draft',
    reviewed: 'Reviewed',
    published: 'Published',
};

export function nameOf(people: People, id: number | null) {
    return id === null ? '' : (people[String(id)] ?? `user ${id}`);
}
