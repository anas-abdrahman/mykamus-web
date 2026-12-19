import { Link } from '@inertiajs/react';
import { Fragment } from 'react';

import { arabicParts } from '../lib/arabicMatch';
import { type Entry } from '../lib/types';

/** The word itself in a headword: before its present, without what is in brackets (سَلَام، كَتَبَ - يَكْتُبُ → كَتَبَ). */
export function wordOf(arabic: string) {
    return (
        arabic
            .split(/\s*-\s*/)[0]
            .replace(/\([^)]*\)|\[[^\]]*\]/g, ' ')
            .trim()
            .split(/[\s،,]+/)[0] ?? ''
    );
}

/** A phrase with its word coloured, so the reader sees how the word is used. */
export function PhraseText({ phrase, word }: { phrase: string; word: string }) {
    return (
        <>
            {arabicParts(phrase, word).map((part, index) => (
                <Fragment key={index}>{part.found ? <b className="example-word">{part.text}</b> : part.text}</Fragment>
            ))}
        </>
    );
}

/** Phrases built on a word: each in Arabic with the word coloured, and its Malay meaning. */
export default function PhraseExamples({
    word,
    phrases,
    total,
    more,
    quiet = false,
}: {
    word: Entry;
    phrases: Entry[];
    total: number;
    /** Where to see them all, when only some are shown. */
    more?: string;
    /** On a result card: the phrases alone, without a title or a link to the rest. */
    quiet?: boolean;
}) {
    if (phrases.length === 0) return null;
    const bare = wordOf(word.arabic);

    return (
        <div className={`phrase-examples ${quiet ? 'quiet' : ''}`} lang="en">
            {!quiet && <p className="phrase-examples-title">Example phrases ({total})</p>}
            <ul>
                {phrases.map((phrase) => (
                    <li key={phrase.id}>
                        <Link href={`/word/${phrase.slug}`}>
                            <span className="example-ar" lang="ar" dir="rtl">
                                <PhraseText phrase={phrase.arabic} word={bare} />
                            </span>
                            <span className="example-ms">{phrase.malay || phrase.english}</span>
                        </Link>
                    </li>
                ))}
            </ul>
            {!quiet && more && total > phrases.length && (
                <Link className="phrase-examples-more" href={more}>
                    See all ({total}) ›
                </Link>
            )}
        </div>
    );
}
