import { Link } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import EntryCard from '../components/EntryCard';
import Icon from '../components/Icon';
import { withLayout } from '../components/Layout';
import { NONE, useStored, write } from '../lib/storage';
import { toast } from '../lib/toast';
import { type Entry } from '../lib/types';

type Tab = 'favorites' | 'history';

export default function Favorites({ tab: initialTab }: { tab: Tab }) {
    const [tab, setTab] = useState<Tab>(initialTab);
    const favorites = useStored<number[]>('fav', NONE);
    const viewed = useStored<number[]>('viewed', NONE);
    const [entries, setEntries] = useState<Record<number, Entry>>({});
    const ids = tab === 'favorites' ? favorites : viewed;
    const idsKey = ids.join(',');

    useEffect(() => setTab(initialTab), [initialTab]);

    useEffect(() => {
        if (!idsKey) return;

        void fetch(`/api/v1/words?ids=${idsKey}`)
            .then((response) => response.json() as Promise<{ results: Entry[] }>)
            .then((body) => setEntries(Object.fromEntries(body.results.map((entry) => [entry.id, entry]))));
    }, [idsKey]);

    const shown = ids.map((id) => entries[id]).filter(Boolean);

    return (
        <section className="page">
            <div className="dhead">
                <Link className="icon" href="/" aria-label="Back">
                    <Icon name="back" />
                </Link>
                <h1>{tab === 'favorites' ? 'Favorites' : 'History'}</h1>
            </div>

            <div className="seg solo" data-tab={tab}>
                <label>
                    <input type="radio" name="tab" checked={tab === 'favorites'} onChange={() => setTab('favorites')} />
                    <span>Favorites</span>
                </label>
                <label>
                    <input type="radio" name="tab" checked={tab === 'history'} onChange={() => setTab('history')} />
                    <span>History</span>
                </label>
            </div>

            <div className="list">
                {ids.length === 0 ? (
                    <p className="count" style={{ textAlign: 'center' }}>
                        {tab === 'favorites'
                            ? 'No favorites yet. Tap the heart on a word to save it here.'
                            : 'Your search history is empty.'}
                    </p>
                ) : (
                    shown.map((entry, index) => <EntryCard key={entry.id} entry={entry} index={index % 30} />)
                )}
            </div>

            {tab === 'history' && ids.length > 0 && (
                <button
                    type="button"
                    className="soft wide"
                    onClick={() => {
                        write('viewed', []);
                        write('history', []);
                        toast('History cleared');
                    }}
                >
                    Clear all
                </button>
            )}
        </section>
    );
}

Favorites.layout = withLayout;
