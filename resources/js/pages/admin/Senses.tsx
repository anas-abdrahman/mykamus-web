import { Link, router } from '@inertiajs/react';
import { useState } from 'react';

import Frame from '@/components/admin/Frame';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';

type Sense = {
    id: number;
    position: number;
    arabic: string;
    form?: string;
    malay: string;
    english: string;
    phrases: number;
    slug: string;
    has_draft?: boolean;
};

type Group = { main: number; kind: string; senses: Sense[] };

type Props = {
    kind: string;
    kinds: string[];
    counts: Record<string, number>;
    groups: Group[];
    page: number;
    last_page: number;
};

const kindNames: Record<string, { name: string; hint: string }> = {
    overlapping: {
        name: 'Overlapping',
        hint: 'Every meaning shares a word with another: often one meaning written twice. Merge the ones that say the same thing, and keep the rest.',
    },
    mixed: {
        name: 'Mixed',
        hint: 'Some meanings share words, some do not. Merge only those that say the same thing.',
    },
    distinct: {
        name: 'Distinct',
        hint: 'No two meanings share a word: usually different meanings of one word. Keep them, or take out an entry that is another word.',
    },
};

/** One sense of a word, with what an admin can do with it. */
function SenseRow({ sense, others }: { sense: Sense; others: Sense[] }) {
    const [into, setInto] = useState(others[0]?.id ?? 0);
    const target = others.find((other) => other.id === into);

    const merge = () => {
        if (!target) return;
        const asked = `Merge meaning ${sense.position} into meaning ${target.position} and publish? Its meanings, forms and examples move to meaning ${target.position}, and this entry is hidden.`;
        if (!window.confirm(asked)) return;
        router.post(`/admin/senses/${sense.id}/merge`, { into }, { preserveScroll: true });
    };
    const separate = () => {
        if (
            !window.confirm(`Take entry ${sense.id} out of this word? It stays in the dictionary as a word of its own.`)
        )
            return;
        router.post(`/admin/senses/${sense.id}/separate`, {}, { preserveScroll: true });
    };

    return (
        <li className="grid gap-2 border-b py-3 last:border-b-0 md:grid-cols-[2rem_1fr_auto] md:items-start">
            <span className="text-primary font-bold">{sense.position}.</span>
            <div className="grid gap-1">
                <p className="font-semibold" lang="ms">
                    {sense.malay || '—'}
                </p>
                {sense.english && (
                    <p className="text-muted-foreground text-sm" lang="en">
                        {sense.english}
                    </p>
                )}
                <p className="text-muted-foreground flex flex-wrap items-center gap-2 text-xs">
                    {sense.form && (
                        <span className="font-arabic text-base" lang="ar" dir="rtl">
                            {sense.form}
                        </span>
                    )}
                    <span>
                        {sense.phrases} {sense.phrases === 1 ? 'phrase' : 'phrases'}
                    </span>
                    <Link className="underline" href={`/admin/entries/${sense.id}`}>
                        entry {sense.id}
                    </Link>
                    {sense.has_draft && <Badge variant="secondary">Has a draft</Badge>}
                </p>
            </div>
            <div className="flex flex-wrap items-center gap-2">
                <select
                    className="border-input bg-background h-8 rounded-md border px-2 text-sm"
                    aria-label={`Merge meaning ${sense.position} into`}
                    value={into}
                    onChange={(event) => setInto(Number(event.target.value))}
                >
                    {others.map((other) => (
                        <option key={other.id} value={other.id}>
                            into {other.position}. {(other.malay || other.english).split(/[,;]/)[0]}
                        </option>
                    ))}
                </select>
                <Button size="sm" variant="outline" onClick={merge} disabled={sense.has_draft || target?.has_draft}>
                    Merge
                </Button>
                <Button size="sm" variant="ghost" onClick={separate}>
                    Not this word
                </Button>
            </div>
        </li>
    );
}

/** A word the rules grouped from repeated entries, waiting for an admin. */
function GroupCard({ group }: { group: Group }) {
    const phrases = group.senses.reduce((total, sense) => total + sense.phrases, 0);
    const keep = () =>
        router.post(`/admin/senses/${group.main}/keep`, {}, { preserveScroll: true, preserveState: false });

    return (
        <Card>
            <CardHeader className="flex flex-row flex-wrap items-center justify-between gap-3">
                <div>
                    <CardTitle className="font-arabic text-3xl font-normal" lang="ar" dir="rtl">
                        {group.senses[0]?.arabic}
                    </CardTitle>
                    <CardDescription>
                        {group.senses.length} meanings · {phrases} {phrases === 1 ? 'phrase' : 'phrases'} ·{' '}
                        <a
                            className="underline"
                            href={`/word/${group.senses[0]?.slug}`}
                            target="_blank"
                            rel="noreferrer"
                        >
                            see the word page
                        </a>
                    </CardDescription>
                </div>
                <Button size="sm" onClick={keep}>
                    Keep as separate meanings
                </Button>
            </CardHeader>
            <CardContent>
                <ol>
                    {group.senses.map((sense) => (
                        <SenseRow
                            key={sense.id}
                            sense={sense}
                            others={group.senses.filter((other) => other.id !== sense.id)}
                        />
                    ))}
                </ol>
            </CardContent>
        </Card>
    );
}

export default function Senses({ kind, kinds, counts, groups, page, last_page: lastPage }: Props) {
    const address = (number: number) => `/admin/senses?kind=${kind}&page=${number}`;

    return (
        <Frame>
            <Card>
                <CardHeader>
                    <CardTitle>Repeated meanings</CardTitle>
                    <CardDescription>
                        The first dictionary wrote each meaning of a word as an entry of its own; the rules put them
                        together as one word with numbered meanings. Check each word: merge two meanings that say the
                        same thing (published at once, so the apps get it), take out an entry that is another word, or
                        keep the meanings as they are. The words used in most phrases come first.
                    </CardDescription>
                </CardHeader>
            </Card>

            <nav className="flex flex-wrap gap-2" aria-label="Kinds of word">
                {kinds.map((name) => (
                    <Button key={name} asChild variant={name === kind ? 'default' : 'outline'} size="sm">
                        <Link href={`/admin/senses?kind=${name}`} aria-current={name === kind || undefined}>
                            {kindNames[name]?.name ?? name}
                            <b>{(counts[name] ?? 0).toLocaleString('en-US')}</b>
                        </Link>
                    </Button>
                ))}
            </nav>

            <p className="text-muted-foreground text-sm">{kindNames[kind]?.hint}</p>

            {groups.length === 0 ? (
                <Card>
                    <CardContent className="text-muted-foreground py-6 text-sm">
                        Nothing waits in this list.
                    </CardContent>
                </Card>
            ) : (
                groups.map((group) => <GroupCard key={group.main} group={group} />)
            )}

            {lastPage > 1 && (
                <div className="flex items-center justify-between gap-3">
                    <Button asChild variant="outline" size="sm">
                        <Link href={address(Math.max(1, page - 1))}>Previous</Link>
                    </Button>
                    <span className="text-muted-foreground text-sm">
                        Page {page} of {lastPage}
                    </span>
                    <Button asChild variant="outline" size="sm">
                        <Link href={address(Math.min(lastPage, page + 1))}>Next</Link>
                    </Button>
                </div>
            )}
        </Frame>
    );
}
