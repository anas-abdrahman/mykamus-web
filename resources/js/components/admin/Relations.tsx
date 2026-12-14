import { Link, router } from '@inertiajs/react';
import { useState } from 'react';

import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';

export type Relation = { id: number; relation: string; entry_id: number; arabic: string; malay: string };

/** What the other word is to this one. */
const kinds: Record<string, string> = {
    synonym: 'Sinonim',
    antonym: 'Antonim',
    feminine: 'Bentuk muannath',
    masculine: 'Bentuk muzakkar',
    plural: 'Jamak',
    singular: 'Mufrad',
    derived: 'Kata terbitan',
    source: 'Kata asal',
    broader: 'Makna lebih umum',
    narrower: 'Makna lebih khusus',
    collocation: 'Gandingan kata',
    related: 'Berkaitan',
};

/** What this word is to the other one, which is how a relation is recorded. */
const choices = [
    ['synonym', 'sinonim bagi'],
    ['antonym', 'antonim bagi'],
    ['feminine_of', 'muannath bagi'],
    ['plural_of', 'jamak bagi'],
    ['derived_from', 'terbitan daripada'],
    ['broader', 'lebih umum daripada'],
    ['collocation', 'digandingkan dengan'],
    ['related', 'berkaitan dengan'],
];

type Found = { id: number; arabic: string; form: string; malay: string };

export default function Relations({ id, relations, canEdit }: { id: number; relations: Relation[]; canEdit: boolean }) {
    const [type, setType] = useState('synonym');
    const [query, setQuery] = useState('');
    const [found, setFound] = useState<Found[]>([]);
    const [error, setError] = useState('');

    async function search() {
        const response = await fetch(`/api/v1/search?limit=8&query=${encodeURIComponent(query.trim())}`);
        const body = (await response.json()) as { results?: Found[] };
        const results = (body.results ?? []).filter((word) => word.id !== id);
        setFound(results);
        setError(results.length === 0 ? 'Tiada perkataan dijumpai.' : '');
    }

    function add(to: number) {
        router.post(
            `/admin/entries/${id}/relations`,
            { type, to },
            {
                preserveScroll: true,
                onSuccess: () => {
                    setFound([]);
                    setQuery('');
                    setError('');
                },
                onError: (errors) => setError(Object.values(errors).join(' ')),
            },
        );
    }

    return (
        <Card>
            <CardHeader>
                <CardTitle>Perkataan berkaitan</CardTitle>
            </CardHeader>
            <CardContent className="grid gap-3">
                <p className="text-muted-foreground text-sm">
                    Hanya hubungan di sini dipaparkan kepada pelawat. Terjemahan yang sama sahaja bukan hubungan.
                </p>
                {relations.map((other) => (
                    <div key={other.id} className="flex items-center gap-3">
                        <span className="text-muted-foreground w-36 shrink-0 text-sm">
                            {kinds[other.relation] ?? other.relation}
                        </span>
                        <Link className="mr-auto" href={`/admin/entries/${other.entry_id}`}>
                            <span lang="ar" dir="rtl">
                                {other.arabic || `#${other.entry_id}`}
                            </span>{' '}
                            {other.malay}
                        </Link>
                        {canEdit && (
                            <Button
                                variant="outline"
                                size="sm"
                                onClick={() =>
                                    router.post(`/admin/relations/${other.id}/delete`, {}, { preserveScroll: true })
                                }
                            >
                                Buang
                            </Button>
                        )}
                    </div>
                ))}
                {canEdit && (
                    <>
                        <form
                            className="flex flex-wrap items-center gap-2"
                            onSubmit={(event) => {
                                event.preventDefault();
                                if (query.trim()) void search();
                            }}
                        >
                            <span className="text-sm">Perkataan ini</span>
                            <select
                                aria-label="Jenis hubungan"
                                className="border-input h-9 rounded-md border px-2 text-sm"
                                value={type}
                                onChange={(event) => setType(event.target.value)}
                            >
                                {choices.map(([value, label]) => (
                                    <option key={value} value={value}>
                                        {label}
                                    </option>
                                ))}
                            </select>
                            <Input
                                className="w-48"
                                aria-label="Cari perkataan"
                                placeholder="Cari perkataan"
                                value={query}
                                onChange={(event) => setQuery(event.target.value)}
                            />
                            <Button variant="outline">Cari</Button>
                        </form>
                        {found.map((word) => (
                            <div key={word.id} className="flex items-center gap-3">
                                <span className="mr-auto">
                                    <span lang="ar" dir="rtl">
                                        {[word.arabic, word.form].filter(Boolean).join(' ')}
                                    </span>{' '}
                                    {word.malay} <span className="text-muted-foreground text-sm">#{word.id}</span>
                                </span>
                                <Button size="sm" onClick={() => add(word.id)}>
                                    Pilih
                                </Button>
                            </div>
                        ))}
                        {error && <p className="text-destructive text-sm">{error}</p>}
                    </>
                )}
            </CardContent>
        </Card>
    );
}
