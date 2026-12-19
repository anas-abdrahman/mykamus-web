import { type Match } from './types';

/**
 * The scores as the list shows them: never higher than the card above, so the percents fall in the
 * order the results are listed. A result listed lower for being less used shows the score of the one
 * above it, not a higher one.
 */
export function descendingScores(ids: number[], relevance: Record<number, Match>): Record<number, Match> {
    const shown: Record<number, Match> = {};
    let ceiling = 100;
    for (const id of ids) {
        const match = relevance[id];
        if (match === undefined) {
            continue;
        }
        ceiling = Math.min(ceiling, match.score);
        shown[id] = { ...match, score: ceiling };
    }
    return shown;
}
