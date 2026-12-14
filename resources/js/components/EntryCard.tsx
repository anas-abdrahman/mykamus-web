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

/** The meanings of one entry, Malay then English. */
function Meanings({ entry, searchTerm }: { entry: Pick<Entry, 'malay' | 'english'>; searchTerm?: string }) {
    return (
        <dl className="entry-meanings">
            {entry.malay && (
                <div>
                    <dt>MS</dt>
                    <dd lang="ms">
                        <Highlight text={entry.malay} searchTerm={searchTerm} />
                    </dd>
                </div>
            )}
            {entry.english && (
                <div>
                    <dt>EN</dt>
                    <dd lang="en">
                        <Highlight text={entry.english} searchTerm={searchTerm} />
                    </dd>
                </div>
            )}
        </dl>
    );
}

/** Senses shown on a card before the rest are left to the word's page. */
const sensesShown = 3;

/**
 * The senses of a word the dictionary wrote as several entries, numbered. The sense the search met is shown first,
 * keeping its number, so the reader sees at once why the word was found.
 */
function SenseList({
    entry,
    senses,
    searchTerm,
    first,
}: {
    entry: Entry;
    senses: Sense[];
    searchTerm?: string;
    /** The sense nearest the search. */
    first?: number;
}) {
    const ordered = [...senses.filter((sense) => sense.id === first), ...senses.filter((sense) => sense.id !== first)];
    const shown = ordered.slice(0, sensesShown);

    return (
        <>
            <ol className="entry-senses">
                {shown.map((sense) => (
                    <li key={sense.id} className={sense.id === first ? 'met' : undefined}>
                        <span className="sense-number">{sense.position}.</span>
                        <div className="sense-meanings">
                            {sense.malay && (
                                <p className="sense-malay" lang="ms">
                                    <Highlight text={sense.malay} searchTerm={searchTerm} />
                                </p>
                            )}
                            {sense.english && (
                                <p className="sense-english" lang="en">
                                    <Highlight text={sense.english} searchTerm={searchTerm} />
                                </p>
                            )}
                        </div>
                        {sense.form && sense.form !== entry.form && (
                            <span className="sense-form" lang="ar" dir="rtl">
                                <Highlight text={sense.form} searchTerm={searchTerm} />
                            </span>
                        )}
                    </li>
                ))}
            </ol>
            {senses.length > shown.length && (
                <Link className="more-senses" href={`/word/${entry.slug}`}>
                    + {senses.length - shown.length} more {senses.length - shown.length === 1 ? 'meaning' : 'meanings'}
                </Link>
            )}
        </>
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
}: {
    entry: Entry;
    index?: number;
    searchTerm?: string;
    /** The first phrases built on the word, shown under it. */
    examples?: Examples;
    /** How near the entry is to the search, and its nearest sense. */
    relevance?: Match;
}) {
    const saved = useStored<number[]>('fav', NONE).includes(entry.id);
    const [heartClicks, setHeartClicks] = useState(0);

    return (
        <article className="card entry" style={{ '--i': index } as CSSProperties}>
            {/* The headword and its other forms on one line, the forms smaller after it. */}
            <div className="entry-head" lang="ar" dir="rtl">
                {relevance !== undefined && (
                    <span
                        className={`relevance ${relevance.score >= 90 ? 'high' : relevance.score >= 60 ? 'mid' : 'low'}`}
                        lang="en"
                        dir="ltr"
                        title="How near this word is to your search"
                    >
                        {relevance.score}% match
                    </span>
                )}
                <Link className="entry-arabic" href={`/word/${entry.slug}`}>
                    <Highlight text={entry.arabic} searchTerm={searchTerm} />
                </Link>
                {entry.form && (
                    <span className="entry-forms">
                        <Highlight text={entry.form} searchTerm={searchTerm} />
                    </span>
                )}
            </div>
            {entry.senses && entry.senses.length > 1 ? (
                <SenseList entry={entry} senses={entry.senses} searchTerm={searchTerm} first={relevance?.sense} />
            ) : (
                <Meanings entry={entry} searchTerm={searchTerm} />
            )}
            {examples && (
                <PhraseExamples
                    word={entry}
                    phrases={examples.items}
                    total={examples.total}
                    more={`/word/${entry.slug}#contoh-ayat`}
                />
            )}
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
