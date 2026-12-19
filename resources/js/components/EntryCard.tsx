import { Link } from '@inertiajs/react';
import { type CSSProperties, Fragment, useState } from 'react';

import { favorite, share } from '../lib/actions';
import { NONE, useStored } from '../lib/storage';
import { arabicParts } from '../lib/arabicMatch';
import { ARABIC, type Entry, type Examples, type Match, type Sense } from '../lib/types';
import Icon from './Icon';
import PhraseExamples from './PhraseExamples';

function Highlight({ text, searchTerm }: { text: string; searchTerm?: string }) {
    if (!searchTerm) return <>{text}</>;
    // Arabic is matched without its marks, as it is typed.
    if (ARABIC.test(searchTerm)) {
        if (!ARABIC.test(text)) return <>{text}</>;
        return (
            <>
                {arabicParts(text, searchTerm).map((part, index) => (
                    <Fragment key={index}>{part.found ? <mark>{part.text}</mark> : part.text}</Fragment>
                ))}
            </>
        );
    }

    const pattern = new RegExp(`(${searchTerm.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')})`, 'ig');

    return (
        <>
            {text.split(pattern).map((part, index) => (
                <Fragment key={index}>{index % 2 ? <mark>{part}</mark> : part}</Fragment>
            ))}
        </>
    );
}

/** The meanings of one entry: Malay as the answer, English quieter under it. */
function Meanings({ entry, searchTerm }: { entry: Pick<Entry, 'malay' | 'english'>; searchTerm?: string }) {
    return (
        <div className="entry-meanings">
            {entry.malay && (
                <p className="meaning-malay" lang="ms">
                    <Highlight text={entry.malay} searchTerm={searchTerm} />
                </p>
            )}
            {entry.english && (
                <p className="meaning-english" lang="en">
                    <Highlight text={entry.english} searchTerm={searchTerm} />
                </p>
            )}
        </div>
    );
}

/** Other meanings named on a card before the reader is sent to the word's page. */
const otherMeaningsNamed = 3;

/**
 * The other meanings of a word the dictionary wrote as several entries, named in one quiet line: the card answers the
 * search with one meaning, and the word's page lists them all.
 */
function OtherMeanings({ entry, others }: { entry: Entry; others: Sense[] }) {
    const named: string[] = [];
    for (const sense of others) {
        const first = (sense.malay || sense.english).split(/[,;]/)[0]?.trim();
        if (first && !named.some((one) => one.toLowerCase() === first.toLowerCase())) named.push(first);
    }
    if (named.length === 0) return null;
    const rest = named.length - otherMeaningsNamed;

    return (
        <Link className="other-meanings" href={`/word/${entry.slug}`} lang="en">
            Other meanings: <span lang="ms">{named.slice(0, otherMeaningsNamed).join(' · ')}</span>
            {rest > 0 && ` and ${rest} more`} ›
        </Link>
    );
}

export function arabicOf(entry: Entry) {
    return entry.form ? `${entry.arabic} : ${entry.form}` : entry.arabic;
}

export default function EntryCard({
    entry,
    index = 0,
    searchTerm,
    examples,
    relevance,
    best = false,
}: {
    entry: Entry;
    index?: number;
    searchTerm?: string;
    /** The first phrases built on the word, shown under it. */
    examples?: Examples;
    /** How near the entry is to the search, and its nearest sense. */
    relevance?: Match;
    /** The first result: its badge says "Best match" in place of a percent. */
    best?: boolean;
}) {
    const saved = useStored<number[]>('fav', NONE).includes(entry.id);
    const [heartClicks, setHeartClicks] = useState(0);
    // A word the dictionary wrote as several entries answers with the sense the search met; the rest are only named.
    const senses = entry.senses && entry.senses.length > 1 ? entry.senses : [];
    const met = senses.find((sense) => sense.id === relevance?.sense) ?? senses[0];
    const answer = met ?? entry;
    const others = senses.filter((sense) => sense !== met);
    const form = met ? met.form : entry.form;

    return (
        <article className="card entry" style={{ '--i': index } as CSSProperties}>
            {/* The headword and its other forms on one line, the forms smaller after it. */}
            <div className="entry-head" lang="ar" dir="rtl">
                {relevance !== undefined && (
                    <span
                        className={`relevance ${best || relevance.score >= 90 ? 'high' : relevance.score >= 60 ? 'mid' : 'low'}`}
                        lang="en"
                        dir="ltr"
                        title={
                            best
                                ? `The nearest word to your search (${relevance.score}%)`
                                : 'How near this word is to your search'
                        }
                    >
                        {best ? 'Best match' : `${relevance.score}% match`}
                    </span>
                )}
                <Link className="entry-arabic" href={`/word/${entry.slug}`}>
                    <Highlight text={entry.arabic} searchTerm={searchTerm} />
                </Link>
                {form && (
                    <span className="entry-forms">
                        <Highlight text={form} searchTerm={searchTerm} />
                    </span>
                )}
            </div>
            <Meanings entry={answer} searchTerm={searchTerm} />
            {others.length > 0 && <OtherMeanings entry={entry} others={others} />}
            {examples && <PhraseExamples word={entry} phrases={examples.items} total={examples.total} quiet />}
            <div className="acts">
                <button
                    key={heartClicks}
                    type="button"
                    className={`icon fav ${heartClicks ? 'pop' : ''}`}
                    aria-pressed={saved}
                    aria-label={saved ? 'Remove from favorites' : 'Add to favorites'}
                    onClick={() => {
                        favorite(entry.id);
                        setHeartClicks(heartClicks + 1);
                    }}
                >
                    <Icon name={saved ? 'heartOn' : 'heart'} />
                </button>
                <button
                    type="button"
                    className="icon"
                    aria-label="Share"
                    onClick={() =>
                        share(
                            arabicOf(entry),
                            [entry.malay, entry.english].filter(Boolean).join(' · '),
                            `${location.origin}/word/${entry.slug}`,
                        )
                    }
                >
                    <Icon name="share" />
                </button>
                <Link className="details" href={`/word/${entry.slug}`}>
                    Details <Icon name="next" />
                </Link>
            </div>
        </article>
    );
}
