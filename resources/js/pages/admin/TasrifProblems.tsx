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
        name: 'Perlu mudari’',
        hint: 'Entri ini boleh jadi kata kerja wazan أَفْعَلَ atau ism tafdil (contoh: أَبْقَى، أَطْيَبَ). Jika ia kata kerja, tulis mudari’nya: أَبْقَى - يُبْقِي. Jika ia kata nama, biarkan.',
    },
    'dua-wazan': {
        name: 'Dua wazan',
        hint: 'Entri ini boleh dibaca sebagai dua wazan (contoh: آثَرَ, wazan فَاعَلَ atau أَفْعَلَ). Tulis mudari’nya supaya jelas: آثَرَ - يُؤْثِرُ.',
    },
    baris: {
        name: 'Baris salah',
        hint: 'Baris yang ditulis tidak sepadan dengan mana-mana wazan (contoh: يَكِادُ untuk يَكَادُ، يُخَافُ untuk يُخِيفُ). Betulkan barisnya.',
    },
    'tidak-teratur': {
        name: 'Tidak teratur',
        hint: 'Kata kerja yang ejaannya tidak mengikut kaedah (contoh: اِسْتَحَى, satu ya gugur). Biarkan sehingga guru menentukan jadualnya.',
    },
};

export default function TasrifProblems({ kind, kinds, counts, lines, page, last_page: lastPage }: Props) {
    const address = (number: number) => `/admin/tasrif?kind=${kind}&page=${number}`;

    return (
        <Frame>
            <Card>
                <CardHeader>
                    <CardTitle>Masalah tasrif</CardTitle>
                    <CardDescription>
                        Entri kata kerja yang tasrifnya tidak dapat dipaparkan kerana cara entri itu ditulis. Buka
                        entri, betulkan kata Arabnya, dan simpan seperti suntingan biasa. Entri yang tiada mudari&rsquo;
                        langsung ada di Semakan bab.
                    </CardDescription>
                </CardHeader>
            </Card>

            <nav className="flex flex-wrap gap-2" aria-label="Jenis masalah">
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
                        <p className="text-muted-foreground text-sm">Tiada entri dalam senarai ini.</p>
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
                                            betulkan entri {line.id}
                                        </Link>
                                        {line.has_draft && (
                                            <>
                                                {' '}
                                                <Badge variant="secondary">Ada draf</Badge>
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
