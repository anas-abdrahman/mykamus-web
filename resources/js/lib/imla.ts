import { clean, shuffled } from './quiz';

// Spelling (imla') questions, with the same rules as the Android app (data/study/Imla.kt). The right spelling is the
// dictionary's; the wrong ones are made from it by one change that students often get wrong.

/** The words written in a field: the dictionary may hold several, such as a past and a present verb. */
export const forms = (text: string) =>
    clean(text)
        .split(/\s+-\s+|[,;/،؛]/)
        .map((part) => part.trim())
        .filter((part) => /[\u0621-\u064a]/.test(part));

/** Letters that are easily written for one another, wherever they stand. */
const alike = ['بتث', 'جحخ', 'دذ', 'رز', 'سشص', 'صض', 'طظ', 'ضظ', 'عغ', 'قك', 'ذز'];
const vowels = '\u064e\u064f\u0650';

const isMark = (letter: string) => /[\u064b-\u065f\u0670\u0640]/u.test(letter);

/** The letters only: vowels are not asked of someone typing. */
const bare = (text: string) =>
    Array.from(text.normalize('NFKC'))
        .filter((letter) => !isMark(letter))
        .join('')
        .trim()
        .replace(/\s+/g, ' ');

/** The word with one letter or vowel changed, grouped by the kind of mistake. */
function mistakes(word: string): string[][] {
    const all = Array.from(word);
    const letters = all.flatMap((letter, index) => (!isMark(letter) && letter !== ' ' ? [index] : []));
    const first = letters[0];
    const last = letters[letters.length - 1] ?? -1;
    const at = (index: number, others: string) =>
        Array.from(others, (other) => all.map((letter, i) => (i === index ? other : letter)).join(''));

    const hamzaFor: Record<string, string> = { أ: 'إاآ', إ: 'أا', آ: 'أا', ؤ: 'ئء', ئ: 'ؤء', ء: 'أئ' };
    const hamza = letters.flatMap((i) => {
        if (all[i] === 'ا') return i === first ? at(i, 'أإ') : [];

        return all[i] in hamzaFor ? at(i, hamzaFor[all[i]]) : [];
    });
    const endingFor: Record<string, string> = { ة: 'هت', ه: 'ة', ت: 'ة', ى: 'يا', ي: 'ى' };
    const endings = last >= 0 && all[last] in endingFor ? at(last, endingFor[all[last]]) : [];
    const dots = letters.flatMap((i) =>
        alike.filter((group) => group.includes(all[i])).flatMap((group) => at(i, group.replace(all[i], ''))),
    );
    // The vowel of the last letter changes with the grammar of a sentence, so it is left alone.
    const harakat = all.flatMap((letter, i) =>
        vowels.includes(letter) && i < last ? at(i, vowels.replace(letter, '')) : [],
    );

    return [hamza, endings, dots, harakat].filter((group) => group.length > 0);
}

/**
 * Some spellings of the word in random order, one of them right. Spellings in "valid" are never offered as wrong.
 * Null when the word has too few places to go wrong.
 */
export function spellingChoices(word: string, valid: string[], count: number): string[] | null {
    const full = new Set([...valid, word]);
    const allowed = new Set([...full].map(bare));
    const groups = shuffled(
        mistakes(word)
            .map((group) =>
                shuffled(
                    group.filter((one) => !full.has(one) && (bare(one) === bare(word) || !allowed.has(bare(one)))),
                ),
            )
            .filter((group) => group.length > 0),
    );

    // One kind of mistake at a time, so the choices are not all of the same sort.
    const wrong = new Set<string>();
    for (let turn = 0; wrong.size < count - 1 && groups.length > 0;) {
        const index = turn % groups.length;
        const next = groups[index].pop();
        if (next) wrong.add(next);
        if (groups[index].length === 0) groups.splice(index, 1);
        else turn++;
    }

    return count < 2 || wrong.size < count - 1 ? null : shuffled([...wrong, word]);
}

/** A dictated word must have every letter right, hamza and ta marbuta included. */
export const rightSpelling = (typed: string, valid: string[]) =>
    bare(typed) !== '' && valid.some((one) => bare(one) === bare(typed));
