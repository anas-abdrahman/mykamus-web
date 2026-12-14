import { Link, router } from '@inertiajs/react';
import { useState } from 'react';

import Frame from '@/components/admin/Frame';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';

type Choice = { vowel: string; present: string; probability: number };
type Line = { id: number; arabic: string; malay: string; choices: Choice[]; has_draft: boolean };
type Entry = { id: number; arabic: string; malay: string };
type Accuracy = { verbs: number; first: number; first_two: number; confident: number; confident_right: number };

type Props = {
    source: string;
    sources: string[];
    counts: Record<string, number>;
    lines: Line[];
    page: number;
    last_page: number;
    suspicious: Entry[];
    accuracy: Accuracy;
};

const sourceNames: Record<string, { name: string; hint: string }> = {
    kamus: {
        name: 'In the dictionary',
        hint: 'The same madi is in another entry with its mudari’. Almost certain; check quickly.',
    },
    kaedah: {
        name: 'Rule of sarf',
        hint: 'The rules of sarf allow one mudari’ only (for example, فَعُلَ is always يَفْعُلُ).',
    },
    model: {
        name: 'Model’s guess',
        hint: 'The model guesses from verbs whose bab is known. Choose the right one; do not accept it as it is.',
    },
};

const percent = (part: number, whole: number) => (whole ? Math.round((100 * part) / whole) : 0);

function LineRow({ line }: { line: Line }) {
    const [chosen, setChosen] = useState(line.choices.length === 1 ? line.choices[0].vowel : '');
    const send = (publish: boolean) =>
        router.post(`/admin/bab/${line.id}`, { vowel: chosen, publish }, { preserveScroll: true });

    return (
        <li className="grid gap-3 border-b py-4 last:border-b-0">
            <div className="flex flex-wrap items-baseline justify-between gap-2">
                <span className="font-arabic text-2xl" lang="ar" dir="rtl">
                    {line.arabic}
                </span>
                <span className="text-muted-foreground text-sm">
                    {line.malay} ·{' '}
                    <Link className="underline" href={`/admin/entries/${line.id}`}>
                        entry {line.id}
                    </Link>
                </span>
            </div>
            {line.has_draft ? (
                <p className="text-sm">
                    <Badge variant="secondary">Has a draft</Badge> Open the entry to check and publish it.
                </p>
            ) : (
                <div className="flex flex-wrap items-center gap-2">
                    {line.choices.map((choice) => (
                        <Button
                            key={choice.vowel}
                            type="button"
                            variant={chosen === choice.vowel ? 'default' : 'outline'}
                            aria-pressed={chosen === choice.vowel}
                            onClick={() => setChosen(choice.vowel)}
                        >
                            <span className="font-arabic text-xl" lang="ar" dir="rtl">
                                {choice.present}
                            </span>
                            <span className="text-xs opacity-80">{choice.probability}%</span>
                        </Button>
                    ))}
                    <span className="ml-auto flex gap-2">
                        <Button
                            type="button"
                            variant="outline"
                            size="sm"
                            disabled={!chosen}
                            onClick={() => send(false)}
                        >
                            Save draft
                        </Button>
                        <Button type="button" size="sm" disabled={!chosen} onClick={() => send(true)}>
                            Publish
                        </Button>
                    </span>
                </div>
            )}
        </li>
    );
}

export default function Bab({
    source,
    sources,
    counts,
    lines,
    page,
    last_page: lastPage,
    suspicious,
    accuracy,
}: Props) {
    const address = (number: number) => `/admin/bab?source=${source}&page=${number}`;

    return (
        <Frame>
            <Card>
                <CardHeader>
                    <CardTitle>Bab review</CardTitle>
                    <CardDescription>
                        Thulathi verbs whose entry gives the madi alone, so their tasrif cannot be shown yet. Choose the
                        right mudari&rsquo;. It is saved as a draft (or published at once) as &ldquo;madi -
                        mudari&rsquo;&rdquo;, with its history like any edit.
                    </CardDescription>
                </CardHeader>
                <CardContent className="text-muted-foreground grid gap-1 text-sm">
                    <p>
                        The model&rsquo;s accuracy (tried on {accuracy.verbs} verbs whose bab is known): right with its
                        first guess {percent(accuracy.first, accuracy.verbs)}% of the time, within two guesses{' '}
                        {percent(accuracy.first_two, accuracy.verbs)}%. Guesses of 80% and above are right{' '}
                        {percent(accuracy.confident_right, accuracy.confident)}% of the time.
                    </p>
                </CardContent>
            </Card>

            <nav className="flex flex-wrap gap-2" aria-label="Where the guesses come from">
                {sources.map((name) => (
                    <Button key={name} asChild variant={name === source ? 'default' : 'outline'} size="sm">
                        <Link href={`/admin/bab?source=${name}`} aria-current={name === source || undefined}>
                            {sourceNames[name]?.name ?? name}
                            <b>{(counts[name] ?? 0).toLocaleString('en-US')}</b>
                        </Link>
                    </Button>
                ))}
            </nav>

            <Card>
                <CardHeader>
                    <CardTitle>{sourceNames[source]?.name ?? source}</CardTitle>
                    <CardDescription>{sourceNames[source]?.hint}</CardDescription>
                </CardHeader>
                <CardContent className="grid gap-4">
                    {lines.length === 0 ? (
                        <p className="text-muted-foreground text-sm">No verb in this list.</p>
                    ) : (
                        <ul>
                            {lines.map((line) => (
                                <LineRow key={line.id} line={line} />
                            ))}
                        </ul>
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
                </CardContent>
            </Card>

            {suspicious.length > 0 && (
                <Card>
                    <CardHeader>
                        <CardTitle>Maybe wrong in the dictionary</CardTitle>
                        <CardDescription>
                            These entries give فَعَلَ يَفْعَلُ without a throat letter as &lsquo;ain or lam, which hardly
                            happens in sarf. Open them and check the mudari&rsquo;.
                        </CardDescription>
                    </CardHeader>
                    <CardContent>
                        <ul className="grid gap-2">
                            {suspicious.map((entry) => (
                                <li key={entry.id} className="flex flex-wrap items-baseline justify-between gap-2">
                                    <span className="font-arabic text-xl" lang="ar" dir="rtl">
                                        {entry.arabic}
                                    </span>
                                    <Link className="text-sm underline" href={`/admin/entries/${entry.id}`}>
                                        {entry.malay} · entry {entry.id}
                                    </Link>
                                </li>
                            ))}
                        </ul>
                    </CardContent>
                </Card>
            )}
        </Frame>
    );
}
