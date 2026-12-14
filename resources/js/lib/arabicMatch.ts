// Finding an Arabic word in Arabic text the way a reader types it: without marks, and with any hamza seat. سلام is
// found in سَلَام and in أَلْقَى سَلَاماً; the part found keeps its marks, so it can be shown as written.

/** The marks: tanwin, the short vowels, shadda, sukun, the dagger alif; and the tatweel. */
const isMark = (character: string) => /[ً-ْٰـ]/.test(character);

/** One letter as compared: every alif with a hamza or madda as alif, ى as ي, ة as ه, ؤ and ئ as ء. */
function compared(character: string) {
    switch (character) {
        case 'أ':
        case 'إ':
        case 'آ':
        case 'ٱ':
            return 'ا';
        case 'ى':
            return 'ي';
        case 'ة':
            return 'ه';
        case 'ؤ':
        case 'ئ':
            return 'ء';
    }
    return character;
}

/** A part of the text, and whether it is a match. */
export type Part = { text: string; found: boolean };

/** Splits text into the parts that match the term and those that do not, marks and hamza seats aside. */
export function arabicParts(text: string, term: string): Part[] {
    // Code points, not graphemes: each mark is compared apart from its letter.
    const wanted = Array.from(term)
        .filter((character) => !isMark(character) && character.trim() !== '')
        .map(compared);
    if (wanted.length === 0) return [{ text, found: false }];

    const characters = Array.from(text);
    // The letters of the text and where each one starts.
    const letters: { letter: string; at: number }[] = [];
    characters.forEach((character, at) => {
        if (!isMark(character)) letters.push({ letter: compared(character), at });
    });

    const parts: Part[] = [];
    let shownUpTo = 0;
    for (let start = 0; start + wanted.length <= letters.length; start++) {
        if (!wanted.every((letter, offset) => letters[start + offset].letter === letter)) continue;
        const from = letters[start].at;
        // The match ends where the letter after it starts, so its last letter keeps its marks.
        const to = start + wanted.length < letters.length ? letters[start + wanted.length].at : characters.length;
        if (from > shownUpTo) parts.push({ text: characters.slice(shownUpTo, from).join(''), found: false });
        parts.push({ text: characters.slice(from, to).join(''), found: true });
        shownUpTo = to;
        start += wanted.length - 1;
    }
    if (shownUpTo < characters.length) parts.push({ text: characters.slice(shownUpTo).join(''), found: false });

    return parts;
}
