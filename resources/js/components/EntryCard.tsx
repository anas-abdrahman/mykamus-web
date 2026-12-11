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
            {entry.malay && (
                <div className="blk">
                    <div className="lbl">
                        <i />
                        Melayu
                    </div>
                    <p className="ms">
                        <Highlight text={entry.malay} searchTerm={searchTerm} />
                    </p>
                </div>
            )}
            <div className="blk">
                <div className="lbl">
                    <i />
                    Arab
                </div>
                <p className="ar" lang="ar" dir="rtl">
                    {arabicOf(entry)}
                </p>
            </div>
            {entry.english && (
                <div className="blk">
                    <div className="lbl">
                        <i />
                        English
                    </div>
                    <p className="en" lang="en">
                        <Highlight text={entry.english} searchTerm={searchTerm} />
                    </p>
                </div>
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
