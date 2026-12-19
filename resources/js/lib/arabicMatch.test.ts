import { describe, expect, test } from 'vite-plus/test';

import { arabicParts } from './arabicMatch';

const found = (text: string, term: string) =>
    arabicParts(text, term)
        .filter((part) => part.found)
        .map((part) => part.text);

describe('arabicParts', () => {
    test('finds a word typed without marks, keeping its marks', () => {
        expect(found('سَلَام', 'سلام')).toEqual(['سَلَام']);
        expect(found('أَلْقَى تَحِيَّةً أو سَلَاماً (على)', 'سلام')).toEqual(['سَلَاماً']);
    });

    test('any hamza seat, ى and ة match their plain letter', () => {
        expect(found('إِسْلَام', 'اسلام')).toEqual(['إِسْلَام']);
        expect(found('تَحِيَّة', 'تحيه')).toEqual(['تَحِيَّة']);
    });

    test('the whole word is found, so its letters stay joined', () => {
        expect(found('اِسْتِسْلَامِيّ : مُسْتَسْلِم', 'سلام')).toEqual(['اِسْتِسْلَامِيّ']);
        expect(found('تَدَيَّنَ بِالإِسْلَام', 'سلام')).toEqual(['بِالإِسْلَام']);
        expect(found('دارُ السَّلَام : الجَنَّة', 'سلام')).toEqual(['السَّلَام']);
    });

    test('the parts put back together are the text', () => {
        const text = 'سِلْم : سَلَام';
        expect(
            arabicParts(text, 'سلام')
                .map((part) => part.text)
                .join(''),
        ).toBe(text);
    });

    test('nothing is found for an empty term', () => {
        expect(found('سَلَام', '')).toEqual([]);
    });
});
