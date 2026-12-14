import { Link } from '@inertiajs/react';
import { type CSSProperties, Fragment, useState } from 'react';

import { favorite, share } from '../lib/actions';
import { NONE, useStored } from '../lib/storage';
import { ARABIC, type Entry } from '../lib/types';
import Icon from './Icon';

function Highlight({ text, searchTerm }: { text: string; searchTerm?: string }) {
    if (!searchTerm || ARABIC.test(searchTerm)) return <>{text}</>;

    const pattern = new RegExp(`(${searchTerm.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')})`, 'ig');

    return (
        <>
            {text.split(pattern).map((part, index) => (
                <Fragment key={index}>{index % 2 ? <mark>{part}</mark> : part}</Fragment>
            ))}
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
}: {
    entry: Entry;
    index?: number;
    searchTerm?: string;
}) {
    const saved = useStored<number[]>('fav', NONE).includes(entry.id);
    const [heartClicks, setHeartClicks] = useState(0);

    return (
        <article className="card entry" style={{ '--i': index } as CSSProperties}>
            {/* The headword and its other forms on one line, the forms smaller after it. */}
            <div className="entry-head" lang="ar" dir="rtl">
                <Link className="entry-arabic" href={`/word/${entry.slug}`}>
                    {entry.arabic}
                </Link>
                {entry.form && <span className="entry-forms">{entry.form}</span>}
            </div>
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
