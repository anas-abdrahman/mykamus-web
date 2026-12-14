import { Link, router } from '@inertiajs/react';
import { Flag, Plus, Search } from 'lucide-react';
import { useState } from 'react';

import Frame, { useStaff } from '@/components/admin/Frame';
import LineList from '@/components/admin/LineList';
import StatusBadge from '@/components/admin/StatusBadge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { type Line, type Problem, problemNames, type Revision } from '@/lib/admin';

type Props = {
    query: string;
    language: string;
    results: Line[];
    waiting: Revision[];
    published_count: number;
    overview: { entries: number; reports: number; problems: Partial<Record<Problem, number>> };
};

const languages = [
    ['ms', 'Malay'],
    ['en', 'English'],
    ['ar', 'Arabic'],
];

const row = 'hover:bg-accent -mx-2 flex items-center gap-3 rounded-md px-2 py-2';

const amount = (number: number) => number.toLocaleString('en-US');

export default function Entries({ query, language, results, waiting, published_count, overview }: Props) {
    const canEdit = useStaff()?.can_edit ?? false;
    const [text, setText] = useState(query);
    const [chosen, setChosen] = useState(language);

    return (
        <Frame>
            <div className="grid grid-cols-2 gap-3 sm:grid-cols-4">
                {[
                    { label: 'Words', value: overview.entries, href: '/admin' },
                    { label: 'Not published', value: waiting.length, href: '/admin#waiting' },
                    { label: 'Published', value: published_count, href: '/admin#waiting' },
                    { label: 'New reports', value: overview.reports, href: '/admin/reports' },
                ].map((tile) => (
                    <Link
                        key={tile.label}
                        href={tile.href}
                        className="bg-card hover:border-primary rounded-xl border p-4 shadow-sm transition-colors"
                    >
                        <span className="text-primary block text-2xl font-bold">{amount(tile.value)}</span>
                        <span className="text-muted-foreground text-sm">{tile.label}</span>
                    </Link>
                ))}
            </div>

            <Card>
                <CardContent className="grid gap-3">
                    <form
                        className="flex flex-wrap gap-2"
                        onSubmit={(event) => {
                            event.preventDefault();
                            router.get('/admin', { query: text, language: chosen }, { preserveState: true });
                        }}
                    >
                        <Input
                            className="min-w-40 flex-1"
                            type="search"
                            placeholder="Search a word or an entry number"
                            aria-label="Search"
                            value={text}
                            onChange={(event) => setText(event.target.value)}
                        />
                        <div className="flex gap-1" role="group" aria-label="Language">
                            {languages.map(([code, name]) => (
                                <Button
                                    key={code}
                                    type="button"
                                    variant={chosen === code ? 'secondary' : 'ghost'}
                                    aria-pressed={chosen === code}
                                    onClick={() => setChosen(code)}
                                >
                                    {name}
                                </Button>
                            ))}
                        </div>
                        <Button>
                            <Search />
                            Search
                        </Button>
                        {canEdit && (
                            <Button asChild variant="outline">
                                <Link href="/admin/new">
                                    <Plus />
                                    New word
                                </Link>
                            </Button>
                        )}
                    </form>

                    {query && results.length === 0 && <p className="text-muted-foreground text-sm">No entry found.</p>}
                    <LineList lines={results} />
                </CardContent>
            </Card>

            <Card id="waiting">
                <CardHeader>
                    <CardTitle>Not published ({waiting.length})</CardTitle>
                    <CardDescription>{published_count} corrections published.</CardDescription>
                </CardHeader>
                <CardContent className="divide-y">
                    {waiting.length === 0 && <p className="text-muted-foreground text-sm">Nothing waiting.</p>}
                    {waiting.map((revision) => (
                        <Link key={revision.id} href={`/admin/entries/${revision.entry_id}`} className={row}>
                            <span className="text-muted-foreground w-16 text-xs">#{revision.entry_id}</span>
                            <span className="min-w-0 flex-1">{revision.content.malay || revision.content.english}</span>
                            <StatusBadge status={revision.status} />
                        </Link>
                    ))}
                </CardContent>
            </Card>

            <Card>
                <CardHeader>
                    <CardTitle>To check</CardTitle>
                    <CardDescription>
                        <Flag className="mr-1 inline size-3" />
                        Worked out from the dictionary as it is now. Nothing is changed automatically.
                    </CardDescription>
                </CardHeader>
                <CardContent className="flex flex-wrap gap-2">
                    {(Object.keys(problemNames) as Problem[]).map((problem) => (
                        <Button key={problem} asChild variant="outline" size="sm">
                            <Link href={`/admin/check?problem=${problem}`}>
                                {problemNames[problem].name}
                                <b className="text-primary">{amount(overview.problems[problem] ?? 0)}</b>
                            </Link>
                        </Button>
                    ))}
                </CardContent>
            </Card>
        </Frame>
    );
}
