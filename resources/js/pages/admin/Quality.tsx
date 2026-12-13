import { Link } from '@inertiajs/react';

import Frame from '@/components/admin/Frame';
import LineList from '@/components/admin/LineList';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { type Line, type Problem, problemNames } from '@/lib/admin';

type Props = {
    problem: Problem;
    kinds: Problem[];
    counts: Partial<Record<Problem, number>>;
    results: Line[];
    page: number;
    last_page: number;
};

export default function Quality({ problem, kinds, counts, results, page, last_page: lastPage }: Props) {
    const address = (number: number) => `/admin/check?problem=${problem}&page=${number}`;

    return (
        <Frame>
            <nav className="flex flex-wrap gap-2" aria-label="Jenis masalah">
                {kinds.map((kind) => (
                    <Button key={kind} asChild variant={kind === problem ? 'default' : 'outline'} size="sm">
                        <Link href={`/admin/check?problem=${kind}`} aria-current={kind === problem || undefined}>
                            {problemNames[kind].name}
                            <b>{(counts[kind] ?? 0).toLocaleString('en-US')}</b>
                        </Link>
                    </Button>
                ))}
            </nav>

            <Card>
                <CardHeader>
                    <CardTitle>{problemNames[problem].name}</CardTitle>
                    <CardDescription>{problemNames[problem].hint}</CardDescription>
                </CardHeader>
                <CardContent className="grid gap-4">
                    {results.length === 0 ? (
                        <p className="text-muted-foreground text-sm">Tiada entri jenis ini.</p>
                    ) : (
                        <LineList lines={results} />
                    )}
                    {lastPage > 1 && (
                        <div className="flex items-center justify-between gap-3">
                            <Button asChild variant="outline" size="sm">
                                <Link href={address(Math.max(1, page - 1))}>Sebelum</Link>
                            </Button>
                            <span className="text-muted-foreground text-sm">
                                Halaman {page} daripada {lastPage}
                            </span>
                            <Button asChild variant="outline" size="sm">
                                <Link href={address(Math.min(lastPage, page + 1))}>Seterusnya</Link>
                            </Button>
                        </div>
                    )}
                </CardContent>
            </Card>
        </Frame>
    );
}
