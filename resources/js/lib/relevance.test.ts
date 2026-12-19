import { describe, expect, it } from 'vite-plus/test';
import { descendingScores } from './relevance';

describe('descendingScores', () => {
    it('never shows a score higher than the card above', () => {
        const shown = descendingScores([1, 2, 3, 4], {
            1: { score: 93 },
            2: { score: 94, sense: 2 },
            3: { score: 95 },
            4: { score: 60 },
        });
        expect([shown[1].score, shown[2].score, shown[3].score, shown[4].score]).toEqual([93, 93, 93, 60]);
        expect(shown[2].sense).toBe(2);
    });

    it('skips results without a score', () => {
        const shown = descendingScores([1, 2, 3], { 1: { score: 80 }, 3: { score: 90 } });
        expect(shown[2]).toBeUndefined();
        expect(shown[3].score).toBe(80);
    });
});
