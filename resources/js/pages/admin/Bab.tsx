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
        name: 'Ada dalam kamus',
        hint: 'Madi yang sama ada di entri lain bersama mudari’nya. Hampir pasti; semak dengan cepat.',
    },
    kaedah: {
        name: 'Kaedah sarf',
        hint: 'Kaedah sarf hanya membenarkan satu mudari’ (contoh: فَعُلَ selalu يَفْعُلُ).',
    },
    model: {
        name: 'Cadangan model',
        hint: 'Model meneka daripada kata kerja yang babnya diketahui. Pilih yang betul; jangan terima begitu sahaja.',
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
                        entri {line.id}
                    </Link>
                </span>
            </div>
            {line.has_draft ? (
                <p className="text-sm">
                    <Badge variant="secondary">Ada draf</Badge> Buka entri untuk menyemak dan menerbitkannya.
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
                            Simpan draf
                        </Button>
                        <Button type="button" size="sm" disabled={!chosen} onClick={() => send(true)}>
                            Terbitkan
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
                    <CardTitle>Semakan bab</CardTitle>
                    <CardDescription>
                        Kata kerja thulathi yang entrinya hanya menulis madi, jadi tasrifnya belum boleh dipaparkan.
                        Pilih mudari&rsquo; yang betul. Pilihan disimpan sebagai draf (atau terus diterbitkan) dalam
                        bentuk &ldquo;madi - mudari&rsquo;&rdquo;, dengan sejarah seperti suntingan biasa.
                    </CardDescription>
                </CardHeader>
                <CardContent className="text-muted-foreground grid gap-1 text-sm">
                    <p>
                        Ketepatan model (diuji pada {accuracy.verbs} kata kerja yang babnya diketahui): betul pada
                        cadangan pertama {percent(accuracy.first, accuracy.verbs)}%, dalam dua cadangan{' '}
                        {percent(accuracy.first_two, accuracy.verbs)}%. Cadangan 80% ke atas betul{' '}
                        {percent(accuracy.confident_right, accuracy.confident)}% kali.
                    </p>
                </CardContent>
            </Card>

            <nav className="flex flex-wrap gap-2" aria-label="Sumber cadangan">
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
                        <p className="text-muted-foreground text-sm">Tiada kata kerja dalam senarai ini.</p>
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

            {suspicious.length > 0 && (
                <Card>
                    <CardHeader>
                        <CardTitle>Mungkin silap dalam kamus</CardTitle>
                        <CardDescription>
                            Entri ini menulis فَعَلَ يَفْعَلُ tanpa huruf halqi pada &lsquo;ain atau lam, yang hampir tidak
                            berlaku dalam sarf. Buka dan semak mudari&rsquo;nya.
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
                                        {entry.malay} · entri {entry.id}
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
