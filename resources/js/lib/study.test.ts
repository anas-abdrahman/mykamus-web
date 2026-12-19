import { describe, expect, test } from 'vite-plus/test';

import {
    answered,
    clearlyHeard,
    isMastered,
    mastered,
    olderWords,
    progressOf,
    record,
    stamped,
    today,
    type Proof,
    type Records,
} from './study';

const day = 20_000;

/** The record after answering on each of these days. */
function after(days: number[], proof: Proof) {
    return days.reduce<ReturnType<typeof answered> | undefined>(
        (before, at) => answered(before, true, proof, at),
        undefined,
    )!;
}

describe('mastery', () => {
    test('needs recall on two different days', () => {
        expect(isMastered(after([day, day], 'recall'))).toBe(false);
        expect(isMastered(after([day, day + 1], 'recall'))).toBe(true);
    });

    test('is never proved by choosing, or by saying so', () => {
        const days = Array.from({ length: 60 }, (_, i) => day + i);
        expect(isMastered(after(days, 'recognition'))).toBe(false);
        expect(isMastered(after(days, 'self'))).toBe(false);
    });

    test('is lost by a wrong answer, and retyping it the same day does not count', () => {
        const known = after([day, day + 1], 'recall');
        const missed = answered(known, false, 'recognition', day + 5);
        expect(missed).toMatchObject({ box: 0, due: day + 5, recalls: 0 });

        const retyped = answered(missed, true, 'recall', day + 5);
        expect(retyped.recalls).toBe(0);
        expect(answered(retyped, true, 'recall', day + 6).recalls).toBe(1);
    });
});

describe('spaced repetition', () => {
    test('waits longer after each recall', () => {
        let progress = undefined as ReturnType<typeof answered> | undefined;
        let at = day;
        for (const wait of [1, 3, 7, 14, 30, 30]) {
            progress = answered(progress, true, 'recall', at);
            expect(progress.due).toBe(at + wait);
            at += wait;
        }
    });

    test('choosing right only brings a word to the next day', () => {
        expect(after([day, day + 1, day + 2], 'recognition')).toMatchObject({ box: 1, due: day + 3 });
    });

    test('choosing right does not pull back a word recalled before', () => {
        const progress = answered(after([day, day + 1], 'recall'), true, 'recognition', day + 4);
        expect(progress.box).toBe(2);
    });

    test('early practice does not move the due day', () => {
        const progress = after([day, day + 1], 'recall');
        expect(answered(progress, true, 'self', day + 2).due).toBe(progress.due);
    });
});

describe('records', () => {
    test('keep meaning and spelling apart', () => {
        let records: Records = {};
        records = record(records, 1, 'meaning', true, 'recall', day);
        records = record(records, 1, 'meaning', true, 'recall', day + 1);

        expect(mastered(records, [1], 'meaning')).toBe(1);
        expect(mastered(records, [1], 'spelling')).toBe(0);
        expect(progressOf(records, 1, 'spelling')).toBeUndefined();
    });

    test('read what lacks newer fields', () => {
        const old = { '1:meaning': { box: 3, due: day } } as unknown as Records;
        expect(progressOf(old, 1, 'meaning')).toEqual({ box: 3, due: day, recalls: 0, counted: -1 });
    });

    test('give a lesson up to five older words, unmastered first', () => {
        let records: Records = {};
        for (let id = 1; id <= 8; id++) records = record(records, id, 'meaning', true, 'recall', day);
        records = record(records, 1, 'meaning', true, 'recall', day + 1);
        records = record(records, 8, 'meaning', false, 'recall', day + 1);

        const older = olderWords(records, [2, 3]);
        expect(older).toHaveLength(5);
        expect(older).not.toContain(2);
        expect(older).not.toContain(1);
        expect(olderWords(records, [2, 3], 10).at(-1)).toBe(1);
    });
});

test('a spoken answer counts only when clearly heard', () => {
    expect(clearlyHeard(0, 0.9)).toBe(true);
    expect(clearlyHeard(1, 0.9)).toBe(false);
    expect(clearlyHeard(0, 0.5)).toBe(false);
    expect(clearlyHeard(0, undefined)).toBe(false);
});

test('a day follows the calendar of the student', () => {
    const late = new Date(2026, 11, 14, 23, 59);
    const next = new Date(2026, 11, 15, 0, 1);
    expect(today(next) - today(late)).toBe(1);
});

describe('stamped', () => {
    test('notes when a word was answered, and leaves the rest as it was', () => {
        const before = record({}, 1, 'meaning', true, 'recall', day);
        const after = stamped(before, 1, 'meaning', 1234);
        expect(after['1:meaning']).toEqual({ ...before['1:meaning'], at: 1234 });
        expect(before['1:meaning'].at).toBeUndefined();
    });
});
