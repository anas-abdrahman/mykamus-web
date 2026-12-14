import { type Entry } from './types';

/** How a student answers. The choice levels pick among some answers; "advanced" is typed or spoken. */
export type Level = 'cards' | 'easy' | 'medium' | 'advanced';

/** The advanced level is quick: the higher the level, the less time to answer. */
export const levels: { id: Level; name: string; choices: number; seconds: number }[] = [
    { id: 'cards', name: 'Cards', choices: 0, seconds: 0 },
    { id: 'easy', name: 'Easy', choices: 2, seconds: 30 },
    { id: 'medium', name: 'Medium', choices: 3, seconds: 20 },
    { id: 'advanced', name: 'Advanced', choices: 0, seconds: 10 },
];

export type Verdict = 'right' | 'close' | 'wrong';

// The same rules as the Android app (data/study/Quiz.kt).
/** Notes such as (عن) or [لغة], and the plural written after "ج:", are not part of the answer. */
export const clean = (text: string) => text.replace(/\([^)]*\)|\[[^\]]*\]|\sج\s*:.*/g, '');

const meanings = (text: string) =>
    clean(text)
        .split(/[,;/،؛]/)
        .map((part) => part.trim())
        .filter((part) => part !== '' && part !== '--');

/** Every meaning that counts as the answer to an Arabic word. */
export const accepted = (entry: Entry) => [...meanings(entry.malay), ...meanings(entry.english)];

/** The text of an entry's choice. */
export const label = (entry: Entry) =>
    (meanings(entry.malay).length ? meanings(entry.malay) : meanings(entry.english)).join(', ');

function plain(text: string): string {
    const trimmed = text
        .replace(/[.!?؟"'’-]/g, ' ')
        .replace(/\s+/g, ' ')
        .trim()
        .toLowerCase();
    if (!/[\u0600-\u06ff]/.test(trimmed)) return trimmed;

    const folded = trimmed
        .normalize('NFKC')
        .replace(/\p{M}|\u0640/gu, '')
        .replace(/[\u0622\u0623\u0625\u0671]/g, 'ا')
        .replace(/ى/g, 'ي')
        .replace(/ة/g, 'ه')
        .replace(/ؤ/g, 'و')
        .replace(/ئ/g, 'ي');

    return folded.length > 4 && folded.startsWith('ال') ? folded.slice(2) : folded;
}

/** The number of single-letter changes between two words; swapping two neighbours counts as one. */
function distance(a: string, b: string): number {
    const rows = Array.from({ length: a.length + 1 }, (_, i) =>
        Array.from({ length: b.length + 1 }, (_, j) => (i === 0 ? j : j === 0 ? i : 0)),
    );
    for (let i = 1; i <= a.length; i++) {
        for (let j = 1; j <= b.length; j++) {
            const same = a[i - 1] === b[j - 1] ? 0 : 1;
            rows[i][j] = Math.min(rows[i - 1][j] + 1, rows[i][j - 1] + 1, rows[i - 1][j - 1] + same);
            if (i > 1 && j > 1 && a[i - 1] === b[j - 2] && a[i - 2] === b[j - 1]) {
                rows[i][j] = Math.min(rows[i][j], rows[i - 2][j - 2] + 1);
            }
        }
    }

    return rows[a.length][b.length];
}

/** A slip of one letter is accepted in words of five letters or more, two from nine. Arabic must match. */
export function judge(typed: string, answers: string[]): Verdict {
    const given = plain(typed);
    if (!given) return 'wrong';
    const wanted = answers.map(plain).filter(Boolean);
    if (wanted.includes(given)) return 'right';

    const close = wanted.some((answer) => {
        const allowed = /[\u0600-\u06ff]/.test(answer) ? 0 : answer.length >= 9 ? 2 : answer.length >= 5 ? 1 : 0;

        return allowed > 0 && distance(given, answer) <= allowed;
    });

    return close ? 'close' : 'wrong';
}

export function shuffled<T>(items: T[]): T[] {
    const copy = [...items];
    for (let last = copy.length - 1; last > 0; last--) {
        const other = Math.floor(Math.random() * (last + 1));
        [copy[last], copy[other]] = [copy[other], copy[last]];
    }

    return copy;
}

/**
 * The right choice and others from the pool, in random order. A word that shares a meaning with the answer is never
 * offered, or there would be two right answers. Null when the pool has too few different words.
 */
export function choices(entry: Entry, pool: Entry[], count: number): string[] | null {
    if (!label(entry) || count < 2) return null;
    const taken = new Set(accepted(entry).map(plain));
    const others: string[] = [];

    for (const other of shuffled(pool)) {
        if (others.length === count - 1) break;
        const keys = accepted(other).map(plain);
        if (!label(other) || keys.some((key) => taken.has(key))) continue;
        others.push(label(other));
        keys.forEach((key) => taken.add(key));
    }

    return others.length < count - 1 ? null : shuffled([...others, label(entry)]);
}
