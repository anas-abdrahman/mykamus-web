import { router, useForm } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import CommunityField from '../../components/CommunityField';
import CommunityHead from '../../components/CommunityHead';
import { withLayout } from '../../components/Layout';
import { useText } from '../../lib/text';
import { toast } from '../../lib/toast';
import { ARABIC, type Entry } from '../../lib/types';

type List = { code: string; title: string; description: string; hidden: boolean };

type Props = { list: List; words: Entry[]; link: string; most: number };

async function search(query: string, language: string, signal: AbortSignal): Promise<Entry[]> {
    const response = await fetch(`/api/v1/search?limit=8&language=${language}&query=${encodeURIComponent(query)}`, {
        signal,
    });
    const body = (await response.json()) as { results?: Entry[] };

    return body.results ?? [];
}

/** Finds words to add. Latin letters may be Malay or English, so both are searched. */
function Finder({ code, taken }: { code: string; taken: Set<number> }) {
    const [query, setQuery] = useState('');
    const [found, setFound] = useState<Entry[]>([]);
    const { text: words } = useText();

    useEffect(() => {
        const text = query.trim();
        if (!text) {
            setFound([]);
            return;
        }
        const stop = new AbortController();
        const timer = setTimeout(() => {
            const languages = ARABIC.test(text) ? ['ar'] : ['ms', 'en'];
            Promise.all(languages.map((language) => search(text, language, stop.signal)))
                .then((results) => {
                    const unique = new Map(results.flat().map((entry) => [entry.id, entry]));
                    setFound([...unique.values()]);
                })
                .catch(() => {
                    // A newer search replaced this one, or the connection dropped.
                });
        }, 250);

        return () => {
            clearTimeout(timer);
            stop.abort();
        };
    }, [query]);

    return (
        <div className="card community-form">
            <CommunityField label={words.addWords} hint={words.addWordsHint} value={query} onChange={setQuery} />
            {found.map((entry) => (
                <div key={entry.id} className="word-row">
                    <span lang="ar" dir="rtl">
                        {entry.arabic}
                    </span>
                    <small>{[entry.malay, entry.english].filter(Boolean).join(' · ')}</small>
                    <button
                        type="button"
                        className="soft"
                        disabled={taken.has(entry.id)}
                        onClick={() =>
                            router.post(
                                `/community/lists/${code}/words`,
                                { entry_id: entry.id },
                                { preserveScroll: true, preserveState: true },
                            )
                        }
                    >
                        {taken.has(entry.id) ? words.added : words.add}
                    </button>
                </div>
            ))}
        </div>
    );
}

export default function EditList({ list, words, link, most }: Props) {
    const form = useForm({ title: list.title, description: list.description });
    const { text, locale } = useText();

    return (
        <section className="page community" lang={locale}>
            <CommunityHead title={list.title} back="/community/lists" />
            {list.hidden ? (
                <p className="notice problem">{text.listRemoved}</p>
            ) : (
                <div className="card community-form">
                    <p className="share-link">{link}</p>
                    <button
                        type="button"
                        className="send"
                        onClick={() => {
                            navigator.clipboard
                                .writeText(link)
                                .then(() => toast(text.linkCopied))
                                .catch(() => toast(text.copyByHand));
                        }}
                    >
                        {text.copyLink}
                    </button>
                </div>
            )}

            <Finder code={list.code} taken={new Set(words.map((word) => word.id))} />

            <p className="intro">{text.wordsOf(words.length, most)}</p>
            {words.map((entry) => (
                <div key={entry.id} className="card word-row">
                    <span lang="ar" dir="rtl">
                        {entry.arabic}
                    </span>
                    <small>{[entry.malay, entry.english].filter(Boolean).join(' · ')}</small>
                    <button
                        type="button"
                        className="soft"
                        onClick={() =>
                            router.post(
                                `/community/lists/${list.code}/words/${entry.id}/delete`,
                                {},
                                { preserveScroll: true },
                            )
                        }
                    >
                        {text.remove}
                    </button>
                </div>
            ))}

            <details className="safety">
                <summary>{text.renameOrDelete}</summary>
                <form
                    className="card community-form"
                    onSubmit={(event) => {
                        event.preventDefault();
                        form.post(`/community/lists/${list.code}`, { preserveScroll: true });
                    }}
                >
                    <CommunityField
                        label={text.name}
                        required
                        value={form.data.title}
                        onChange={(value) => form.setData('title', value)}
                    />
                    <CommunityField
                        label={text.note}
                        value={form.data.description}
                        onChange={(value) => form.setData('description', value)}
                    />
                    <button type="submit" className="send" disabled={form.processing}>
                        {text.save}
                    </button>
                    <button
                        type="button"
                        className="soft"
                        onClick={() => {
                            if (confirm(text.deleteListAsk)) router.post(`/community/lists/${list.code}/delete`);
                        }}
                    >
                        {text.deleteList}
                    </button>
                </form>
            </details>
        </section>
    );
}

EditList.layout = withLayout;
