import { Link } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import { type Entry } from '../lib/types';

type Found = { form: string; kind: string; pronoun?: string; stripped?: string[]; word: Entry };

/**
 * The verbs an Arabic word a reader met may come from: تَعَلَّمْتُمْ is تَعَلَّمَ. It is asked for after the results are shown,
 * as the first question after a change to the dictionary takes a few seconds.
 */
export default function WordOrigins({ query }: { query: string }) {
    const [found, setFound] = useState<Found[]>([]);

    useEffect(() => {
        const stop = new AbortController();
        setFound([]);
        void fetch(`/api/v1/forms?query=${encodeURIComponent(query)}`, { signal: stop.signal })
            .then((response) => (response.ok ? (response.json() as Promise<{ results: Found[] }>) : { results: [] }))
            .then((answer) => setFound(answer.results))
            .catch(() => undefined);

        return () => stop.abort();
    }, [query]);

    if (found.length === 0) return null;

    return (
        <section className="card origins" lang="en">
            <h2>Word origin</h2>
            <ul>
                {found.map((one) => (
                    <li key={`${one.word.id}-${one.form}-${one.kind}-${one.pronoun ?? ''}`}>
                        <Link href={`/word/${one.word.slug}`}>
                            <span className="origins-verb" lang="ar" dir="rtl">
                                {one.word.arabic}
                            </span>
                            <span className="origins-meaning" lang="ms">
                                {one.word.malay}
                            </span>
                        </Link>
                        <p>
                            <span lang="ar">{one.form}</span> is the {one.kind}
                            {one.pronoun && (
                                <>
                                    {' '}
                                    for <span lang="ar">{one.pronoun}</span>
                                </>
                            )}
                            {one.stripped && one.stripped.length > 0 && (
                                <>
                                    {' '}
                                    (with <span lang="ar">{one.stripped.join(' ')}</span> taken off)
                                </>
                            )}
                        </p>
                    </li>
                ))}
            </ul>
            <p className="tasrif-unchecked">Made by the rules of sarf. Not yet checked by a teacher.</p>
        </section>
    );
}
