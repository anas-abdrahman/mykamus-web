import { expect, test } from 'vite-plus/test';

import { rightSpelling, spellingChoices } from './imla';
import { accepted, choices, judge } from './quiz';
import { type Entry } from './types';

const word = (id: number, arabic: string, malay: string, english: string): Entry => ({
    id,
    arabic,
    form: '',
    malay,
    english,
    slug: `${id}`,
});

test('a typed answer forgives a small slip, not another word', () => {
    const answers = accepted(word(1, 'كِتَاب', 'Buku, Kitab (lama)', 'Notebook ج: notebooks'));

    expect(judge('buku', answers)).toBe('right');
    expect(judge('notebok', answers)).toBe('close');
    expect(judge('baku', answers)).toBe('wrong');
});

test('a choice question has one right answer', () => {
    const pool = [word(1, 'أ', 'Buku', 'Book'), word(2, 'ب', 'Kitab', 'Book'), word(3, 'ج', 'Pena', 'Pen')];
    const options = choices(pool[0], pool, 2)!;

    expect(options.sort()).toEqual(['Buku', 'Pena']);
    expect(choices(pool[0], pool, 3)).toBeNull();
});

test('spelling is strict about letters, and a valid spelling is never offered as wrong', () => {
    expect(rightSpelling('أحمر', ['أَحْمَر'])).toBe(true);
    expect(rightSpelling('احمر', ['أَحْمَر'])).toBe(false);

    const options = spellingChoices('أَحْمَر', ['أَحْمَر'], 3)!;
    expect(options).toContain('أَحْمَر');
    expect(new Set(options).size).toBe(3);
});
