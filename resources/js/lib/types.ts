export type Lang = 'ar' | 'ms' | 'en';

export type Entry = {
    id: number;
    arabic: string;
    form: string;
    malay: string;
    english: string;
    slug: string;
};

export const ARABIC = /[؀-ۿ]/;

/** What a word's own page shows beyond the plain entry. */
export type Detail = {
    forms: string[];
    /** Senses, each a list of words that mean the same. */
    malay_senses: string[][];
    english_senses: string[][];
    word_type: string;
    root: string;
    plural: string;
    examples: { arabic: string; malay: string; english: string }[];
    similar: Entry[];
};

export const wordTypes: Record<string, string> = {
    noun: 'Noun · اِسْم',
    verb: 'Verb · فِعْل',
    particle: 'Particle · حَرْف',
    adjective: 'Adjective · صِفَة',
    phrase: 'Phrase · عِبَارَة',
};
