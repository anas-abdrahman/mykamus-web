import { describe, expect, test } from 'vite-plus/test';

import { rootRuns } from './rootLetters';

/** The runs as "kind:text" for short comparison. */
const runs = (word: string, root: string) => rootRuns(word, root)?.map((run) => `${run.kind}:${run.text}`) ?? null;

describe('rootRuns', () => {
    test('a derived verb: its added letters apart from its root', () => {
        expect(runs('اِسْتَغْفَرَ', 'غ ف ر')).toEqual(['added:اِسْتَ', 'root:غْفَرَ']);
    });

    test('a noun with letters added inside it', () => {
        expect(runs('كِتَابَة', 'ك ت ب')).toEqual(['root:كِتَ', 'added:ا', 'root:بَ', 'added:ة']);
        expect(runs('مُعَلِّم', 'ع ل م')).toEqual(['added:مُ', 'root:عَلِّم']);
    });

    test('a weak root letter written as a long vowel is changed', () => {
        expect(runs('قَالَ', 'ق و ل')).toEqual(['root:قَ', 'changed:ا', 'root:لَ']);
        expect(runs('دَعَا', 'د ع و')).toEqual(['root:دَعَ', 'changed:ا']);
    });

    test('a weak root letter that is gone, and a doubled one under a shadda', () => {
        expect(runs('قُلْ', 'ق و ل')).toEqual(['root:قُلْ']);
        // The waw of يَقُولُ is the root waw itself, unchanged.
        expect(runs('يَقُولُ', 'ق و ل')).toEqual(['added:يَ', 'root:قُولُ']);
        expect(runs('مَدَّ', 'م د د')).toEqual(['root:مَدَّ']);
    });

    test('a hamza on any seat is the root hamza', () => {
        expect(runs('أَكَلَ', 'ء ك ل')).toEqual(['root:أَكَلَ']);
        expect(runs('أَكْرَمَ', 'ك ر م')).toEqual(['added:أَ', 'root:كْرَمَ']);
    });

    test('a word that is not of the root is not coloured', () => {
        expect(runs('قَلَم', 'ك ت ب')).toBeNull();
    });
});
