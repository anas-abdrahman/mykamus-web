import { Link, router } from '@inertiajs/react';
import { Plus, Search } from 'lucide-react';
import { useState } from 'react';

import Frame, { useStaff } from '@/components/admin/Frame';
import StatusBadge from '@/components/admin/StatusBadge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import type { Revision, Words } from '@/lib/admin';

type Props = {
    query: string;
    language: string;
    results: (Omit<Words, 'form'> & { id: number })[];
    waiting: Revision[];
    published_count: number;
};

const languages = [
    ['ms', 'Melayu'],
    ['en', 'English'],
    ['ar', 'Arab'],
];

const row = 'hover:bg-accent -mx-2 flex items-center gap-3 rounded-md px-2 py-2';

export default function Entries({ query, language, results, waiting, published_count }: Props) {
    const canEdit = useStaff()?.can_edit ?? false;
    const [text, setText] = useState(query);
    const [chosen, setChosen] = useState(language);

    return (
        <Frame>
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
                            placeholder="Cari perkataan atau nombor entri"
                            aria-label="Cari"
                            value={text}
                            onChange={(event) => setText(event.target.value)}
                        />
                        <div className="flex gap-1" role="group" aria-label="Bahasa">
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
                            Cari
                        </Button>
                        {canEdit && (
                            <Button asChild variant="outline">
                                <Link href="/admin/new">
                                    <Plus />
                                    Perkataan baru
                                </Link>
                            </Button>
                        )}
                    </form>

                    {query && results.length === 0 && (
                        <p className="text-muted-foreground text-sm">Tiada entri dijumpai.</p>
                    )}
                    <div className="divide-y">
                        {results.map((entry) => (
                            <Link key={entry.id} href={`/admin/entries/${entry.id}`} className={row}>
                                <span className="text-muted-foreground w-16 text-xs">#{entry.id}</span>
                                <span className="min-w-0 flex-1">
                                    <span className="block font-medium">{entry.malay || 'tiada Melayu'}</span>
                                    <span className="text-muted-foreground block text-sm">
                                        {entry.english || 'tiada English'}
                                    </span>
                                </span>
                                <span className="font-arabic text-2xl" lang="ar" dir="rtl">
                                    {entry.arabic}
                                </span>
                            </Link>
                        ))}
                    </div>
                </CardContent>
            </Card>

            <Card>
                <CardHeader>
                    <CardTitle>Belum terbit ({waiting.length})</CardTitle>
                    <CardDescription>{published_count} pembetulan sudah terbit.</CardDescription>
                </CardHeader>
                <CardContent className="divide-y">
                    {waiting.length === 0 && <p className="text-muted-foreground text-sm">Tiada yang menunggu.</p>}
                    {waiting.map((revision) => (
                        <Link key={revision.id} href={`/admin/entries/${revision.entry_id}`} className={row}>
                            <span className="text-muted-foreground w-16 text-xs">#{revision.entry_id}</span>
                            <span className="min-w-0 flex-1">{revision.malay || revision.english}</span>
                            <StatusBadge status={revision.status} />
                        </Link>
                    ))}
                </CardContent>
            </Card>
        </Frame>
    );
}
