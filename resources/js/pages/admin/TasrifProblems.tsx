import { Link } from '@inertiajs/react';

import Frame from '@/components/admin/Frame';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';

type Line = { id: number; arabic: string; malay: string; reason: string; has_draft: boolean };

type Props = {
    kind: string;
    kinds: string[];
    counts: Record<string, number>;
    lines: Line[];
    page: number;
    last_page: number;
};

const kindNames: Record<string, { name: string; hint: string }> = {
    'perlu-mudari': {
        name: 'Needs the mudari’',
        hint: 'The entry may be a verb on the pattern أَفْعَلَ or an ism tafdil (for example أَبْقَى، أَطْيَبَ). If it is a verb, write its mudari’: أَبْقَى - يُبْقِي. If it is a noun, leave it.',
    },
    'dua-wazan': {
        name: 'Two patterns',
        hint: 'The entry can be read on two patterns (for example آثَرَ, on فَاعَلَ or أَفْعَلَ). Write its mudari’ so it is clear: آثَرَ - يُؤْثِرُ.',
    },
    baris: {
        name: 'Wrong marks',
        hint: 'The marks written fit no pattern (for example يَكِادُ for يَكَادُ، يُخَافُ for يُخِيفُ). Correct the marks.',
    },
    'tidak-teratur': {
        name: 'Irregular',
        hint: 'Verbs whose spelling does not follow the rules (for example اِسْتَحَى, one ya dropped). Leave them until a teacher sets their table.',
    },
};

export default function TasrifProblems({ kind, kinds, counts, lines, page, last_page: lastPage }: Props) {
    const address = (number: number) => `/admin/tasrif?kind=${kind}&page=${number}`;

    return (
        <Frame>
            <Card>
                <CardHeader>
                    <CardTitle>Tasrif problems</CardTitle>
                    <CardDescription>
                        Verb entries whose tasrif cannot be shown because of how the entry is written. Open the entry,
                        correct its Arabic, and save it like any edit. Entries with no mudari&rsquo; at all are under
                        Bab review.
                    </CardDescription>
                </CardHeader>
            </Card>

            <nav className="flex flex-wrap gap-2" aria-label="Kinds of problem">
                {kinds.map((name) => (
                    <Button key={name} asChild variant={name === kind ? 'default' : 'outline'} size="sm">
                        <Link href={`/admin/tasrif?kind=${name}`} aria-current={name === kind || undefined}>
                            {kindNames[name]?.name ?? name}
                            <b>{(counts[name] ?? 0).toLocaleString('en-US')}</b>
                        </Link>
                    </Button>
                ))}
            </nav>

            <Card>
                <CardHeader>
                    <CardTitle>{kindNames[kind]?.name ?? kind}</CardTitle>
                    <CardDescription>{kindNames[kind]?.hint}</CardDescription>
                </CardHeader>
                <CardContent className="grid gap-4">
                    {lines.length === 0 ? (
                        <p className="text-muted-foreground text-sm">No entry in this list.</p>
                    ) : (
                        <ul>
                            {lines.map((line) => (
                                <li
                                    key={line.id}
                                    className="flex flex-wrap items-baseline justify-between gap-2 border-b py-3 last:border-b-0"
                                >
                                    <span className="font-arabic text-2xl" lang="ar" dir="rtl">
                                        {line.arabic}
                                    </span>
                                    <span className="text-muted-foreground text-sm">
                                        {line.malay} ·{' '}
                                        <Link className="underline" href={`/admin/entries/${line.id}`}>
                                            correct entry {line.id}
                                        </Link>
                                        {line.has_draft && (
                                            <>
                                                {' '}
                                                <Badge variant="secondary">Has a draft</Badge>
                                            </>
                                        )}
                                    </span>
                                </li>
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
        </Frame>
    );
}
