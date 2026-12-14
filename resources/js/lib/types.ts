export type Lang = 'ar' | 'ms' | 'en';

export type Entry = {
    id: number;
    arabic: string;
    form: string;
    malay: string;
    english: string;
    slug: string;
    /** Set for a phrase built on words of the dictionary, not a word. */
    phrase?: boolean;
    /** On the main entry of a word written as several entries: all its senses, in order. */
    senses?: Sense[];
    /** The entry's own number among the senses of its word. */
    sense?: number;
};

/** How near a result is to the search, in percent, and the sense of the word that is nearest. */
export type Match = { score: number; sense?: number };

/** A meaning the dictionary gives together with the one searched, and how near (0 to 1). */
export type Synonym = { text: string; nearness: number };

/** One sense of a word the dictionary wrote as several entries. */
export type Sense = {
    id: number;
    position: number;
    form?: string;
    malay: string;
    english: string;
    slug: string;
};

/** Some phrases of a word, and how many it has. */
export type Examples = { total: number; items: Entry[] };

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
};

export const wordTypes: Record<string, string> = {
    noun: 'Noun · اِسْم',
    verb: 'Verb · فِعْل',
    particle: 'Particle · حَرْف',
    adjective: 'Adjective · صِفَة',
    phrase: 'Phrase · عِبَارَة',
};

/** A word a person has verified as related, and what it is to the word being looked at. */
export type RelatedWord = { relation: string; word: Entry };

/** Why a verb is conjugated as it is: one rule, in Malay, with examples from the verb's own table. */
export type Declension = {
    singular: string;
    dual: string;
    plural: string;
    feminine: string;
    feminine_dual: string;
    feminine_plural: string;
};

export type TasrifNote = { rule: string; text: string; examples: { before: string; after: string }[] };

/** A verb conjugated by the rules of sarf (package sarf on the server). */
export type TasrifCell = { person: { key: string; arabic: string }; text: string };
export type Tasrif = {
    form: number;
    kind: string;
    root: string;
    past: TasrifCell[];
    present: TasrifCell[];
    imperative: TasrifCell[];
    subjunctive: TasrifCell[];
    jussive: TasrifCell[];
    prohibition: TasrifCell[];
    passive_past: TasrifCell[];
    passive_present: TasrifCell[];
    pattern: string;
    place: string;
    instance: string;
    manner: string;
    elative: string;
    elative_feminine: string;
    notes: TasrifNote[];
    /** Set when the headword is a verb with its preposition or object: the words that are the verb. */
    phrase_verb?: string;
    /** The form named as sarf books do ("Thulathi mazid, two letters added"), and the bab of a bare verb (نَصَرَ). */
    category: string;
    bab?: string;
    mimi_masdar?: string;
    /** The tasrif istilahi: the words made from the verb, one after the other, as a student learns them. */
    line?: { name: string; lead?: string; text: string }[];
    /** The verb of wonder: مَا أَكْرَمَهُ، أَكْرِمْ بِهِ. */
    wonder?: { first: string; second: string };
    /** The participles for one, two and many, men and women (sound plurals only). */
    active_forms?: Declension;
    passive_forms?: Declension;
    /** The present and the imperative with the emphatic nun (nun taukid), heavy and light. */
    emphatic?: {
        present: TasrifCell[];
        present_light: TasrifCell[];
        imperative: TasrifCell[];
        imperative_light: TasrifCell[];
    };
    /** The headword is written in the passive; with active_unknown, only the passive is given. */
    majhul?: boolean;
    active_unknown?: boolean;
    active: string;
    passive: string;
    noun: string;
};
