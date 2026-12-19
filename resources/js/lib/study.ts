// What a student knows, kept in their own browser. Spaced repetition with boxes, and mastery: a word is mastered only
// after it was recalled unaided on two different days. Choosing among answers never proves that.

/** What is measured; the two are recorded apart. */
export type Skill = 'meaning' | 'spelling';

/**
 * How an answer was given, which decides what it proves. "recall": typed, or spoken and clearly heard. "self": the
 * student says they knew it, or was not clearly heard. "recognition": picked among choices, which can be guessed.
 */
export type Proof = 'recall' | 'self' | 'recognition';

export type Progress = {
    /** 0 = not known yet; the higher the box the longer until the next question. */
    box: number;
    /** The day it should be asked again, counted in days since 1970. */
    due: number;
    /** On how many different days it was recalled unaided since it was last got wrong. */
    recalls: number;
    /** The last day that can no longer be counted: it was recalled, or got wrong, then. */
    counted: number;
    /** When it was last answered, in milliseconds: of two copies of a record, the later one is kept. */
    at?: number;
};

/** Saved by word and skill, such as "12:meaning". */
export type Records = Record<string, Progress>;

export const STUDY_KEY = 'study';
export const MASTERY_DAYS = 2;
/** How many older words a lesson asks again. */
export const OLD_WORDS = 5;

/** Days to wait in each box. */
const waits = [0, 1, 3, 7, 14, 30];
/** Choosing the right answer brings a word no further than this box, so it is asked again the next day. */
const RECOGNITION_BOX = 1;
/** How sure a browser must be of what it heard before a spoken answer counts as recalled. */
const CLEARLY_HEARD = 0.8;

const key = (id: number, skill: Skill) => `${id}:${skill}`;

export const today = (now = new Date()) => Math.floor((now.getTime() - now.getTimezoneOffset() * 60_000) / 86_400_000);

const fresh = (day: number): Progress => ({ box: 0, due: day, recalls: 0, counted: -1 });

/** The record of one word and skill. Whatever a saved record lacks is filled in. */
export function progressOf(records: Records, id: number, skill: Skill): Progress | undefined {
    const saved = records[key(id, skill)];

    return saved && { ...fresh(0), ...saved };
}

export const isDue = (progress: Progress | undefined, day: number) => !progress || progress.due <= day;

export const isMastered = (progress: Progress | undefined) => !!progress && progress.recalls >= MASTERY_DAYS;

export function answered(before: Progress | undefined, correct: boolean, proof: Proof, day: number): Progress {
    const progress = before ?? fresh(day);
    // A wrong answer starts the word again, mastery included. Retyping what was just shown is not remembering it.
    if (!correct) return { box: 0, due: day, recalls: 0, counted: day };

    const counts = proof === 'recall' && progress.counted !== day;
    const recalled = counts ? { ...progress, recalls: progress.recalls + 1, counted: day } : progress;
    // Practising before the day it is due does not count as remembering it for longer.
    if (!isDue(progress, day)) return recalled;

    const next = Math.min(progress.box + 1, waits.length - 1);
    const box = proof === 'recognition' ? Math.max(progress.box, Math.min(next, RECOGNITION_BOX)) : next;

    return { ...recalled, box, due: day + waits[box] };
}

export const record = (
    records: Records,
    id: number,
    skill: Skill,
    correct: boolean,
    proof: Proof,
    day = today(),
): Records => ({ ...records, [key(id, skill)]: answered(progressOf(records, id, skill), correct, proof, day) });

/** The records with one word's answer noted as given now, so a sync keeps the newer copy. */
export const stamped = (records: Records, id: number, skill: Skill, now = Date.now()): Records => ({
    ...records,
    [key(id, skill)]: { ...records[key(id, skill)], at: now },
});

/** A spoken answer proves recall only if it was the browser's first guess, and a sure one. */
export const clearlyHeard = (guess: number, confidence: number | undefined) =>
    guess === 0 && confidence !== undefined && confidence >= CLEARLY_HEARD;

export const mastered = (records: Records, ids: number[], skill: Skill) =>
    ids.filter((id) => isMastered(progressOf(records, id, skill))).length;

/** Words practised before and not in this lesson, to ask again with it: not mastered first, then longest waiting. */
export function olderWords(records: Records, lesson: number[], limit = OLD_WORDS): number[] {
    const inLesson = new Set(lesson);
    const seen = new Set(Object.keys(records).map((name) => Number(name.split(':')[0])));
    const rank = (id: number) => {
        const progress = progressOf(records, id, 'meaning') ?? progressOf(records, id, 'spelling')!;

        return [isMastered(progress) ? 1 : 0, progress.due] as const;
    };

    return [...seen]
        .filter((id) => id > 0 && !inLesson.has(id))
        .sort((a, b) => rank(a)[0] - rank(b)[0] || rank(a)[1] - rank(b)[1])
        .slice(0, limit);
}
