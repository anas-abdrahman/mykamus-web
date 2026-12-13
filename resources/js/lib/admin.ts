export type Staff = { name: string; role: 'admin' | 'teacher'; can_edit: boolean };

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
        name: 'English dalam Melayu',
        hint: 'Teks English nampaknya tercampur dalam Melayu. Buka entri, semak cadangan, kemudian terbitkan.',
    },
    no_malay: { name: 'Tiada Melayu', hint: 'Entri yang belum ada maksud Melayu.' },
    duplicate: { name: 'Entri berulang', hint: 'Arab dan maksudnya sama. Sembunyikan salah satu.' },
    odd_symbols: {
        name: 'Simbol pelik',
        hint: 'Ada simbol, huruf Arab atau kurungan yang tidak ditutup dalam maksud.',
    },
    long_word: { name: 'Perkataan bercantum', hint: 'Perkataan yang sangat panjang, mungkin tertinggal ruang.' },
    same_meaning: { name: 'Melayu sama dengan English', hint: 'Mungkin salah satu belum diterjemah.' },
    numbers: { name: 'Ada nombor', hint: 'Semak sama ada nombor itu memang sebahagian daripada maksud.' },
    no_english: { name: 'Tiada English', hint: 'Entri yang belum ada maksud English.' },
};

/** Staff names by id. */
export type People = Record<string, string>;

export const statusNames: Record<RevisionStatus, string> = { draft: 'Draf', reviewed: 'Disemak', published: 'Terbit' };

export function nameOf(people: People, id: number | null) {
    return id === null ? '' : (people[String(id)] ?? `pengguna ${id}`);
}
