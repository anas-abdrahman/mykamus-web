// Which letters of a word are its root (al-usul) and which are added (al-zawa'id), so each can be coloured: in
// اِسْتَغْفَرَ the root غ ف ر, and ا س ت added. A root letter that changed into a long vowel (the alif of قَالَ, which was
// a waw) is "changed". The word is read against its root in order, as package mizan weighs it on the server.

export type LetterKind = 'root' | 'added' | 'changed';

/** A run of letters of one kind, with their marks. */
export type LetterRun = { text: string; kind: LetterKind };

const isMark = (character: string) => /[ً-ْٰـ]/.test(character);

/** A letter as compared with a root letter: each hamza seat as ء. */
function bare(character: string) {
    return /[أإآؤئء]/.test(character) ? 'ء' : character;
}

/** A root letter: one letter, or "*" for one written و/ي or و/ي/ت/ء, whose letter is not known. */
function rootOf(rootText: string): string[] {
    return rootText
        .split(/\s+/)
        .filter(Boolean)
        .map((field) => (Array.from(field).length === 1 ? bare(field) : '*'));
}

const isWeak = (letter: string) => letter === 'و' || letter === 'ي' || letter === '*';

/** A letter and its marks. */
type Cluster = { letter: string; marks: string };

function clusters(word: string): Cluster[] {
    const found: Cluster[] = [];
    // Code points, not graphemes: each mark is read apart from its letter.
    for (const character of Array.from(word)) {
        if (isMark(character) && found.length > 0) found[found.length - 1].marks += character;
        else found.push({ letter: character, marks: '' });
    }
    return found;
}

/**
 * Splits a word into runs of root, added and changed letters, or returns null when the root's letters are not found
 * in it in order (then the word is shown plain). A letter with a shadda that stands for two root letters (مَدَّ) is root.
 */
export function rootRuns(word: string, rootText: string): LetterRun[] | null {
    const root = rootOf(rootText);
    if (root.length < 3) return null;
    const letters = clusters(word);
    const kinds: LetterKind[] = [];
    let next = 0;

    for (const { letter, marks } of letters) {
        const compared = bare(letter);
        // A weak root letter that is not written at all (قُلْ، يَعِدُ) is passed over when the next root letter is here.
        if (root[next] !== undefined && isWeak(root[next]) && root[next] !== compared && root[next + 1] === compared) {
            next += 1;
        }
        const wanted = root[next];
        const matches =
            wanted !== undefined &&
            (compared === wanted ||
                (wanted === '*' && /[وي]/.test(compared)) ||
                (wanted === '*' && compared === 'ت' && marks.includes('ّ')));
        if (matches) {
            kinds.push('root');
            next += 1;
            // A shadda over a letter the root writes twice (مَدَّ، اِسْتَمَرَّ) stands for both.
            if (marks.includes('ّ') && root[next] !== undefined && root[next] === wanted) next += 1;
            continue;
        }
        // A weak root letter written as a long vowel: the alif of قَالَ، the ya of يَبِيعُ.
        const isLong = /[اىوي]/.test(letter) && !/[َُِّ]/.test(marks);
        if (wanted !== undefined && isWeak(wanted) && isLong) {
            kinds.push('changed');
            next += 1;
            continue;
        }
        kinds.push('added');
    }
    // A weak last letter may be gone (قُلْ، اُدْعُ); any other root letter must have been found.
    while (next < root.length && isWeak(root[next])) next += 1;
    if (next < root.length) return null;

    const runs: LetterRun[] = [];
    letters.forEach(({ letter, marks }, index) => {
        const kind = kinds[index];
        const last = runs[runs.length - 1];
        if (last && last.kind === kind) last.text += letter + marks;
        else runs.push({ text: letter + marks, kind });
    });
    return runs;
}

/** The zero-width joiner, which keeps Arabic letters joined across a change of colour. */
export const JOINER = '‍';

/** Letters that join the letter after them: all but alif, dal, dhal, ra, zay, waw, ta marbuta, hamza and alif maqsura. */
export const joinsNext = (text: string) => {
    const letters = Array.from(text).filter((character) => !isMark(character));
    const last = letters[letters.length - 1];
    return last !== undefined && !/[اأإآدذرزوؤةءى\s]/.test(last);
};
