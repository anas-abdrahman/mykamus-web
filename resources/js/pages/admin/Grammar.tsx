import { Link, useForm } from '@inertiajs/react';

import Frame from '@/components/admin/Frame';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { type Sentence, sourceNames, statusNames } from '@/lib/grammar';

type Props = {
    status: string;
    statuses: string[];
    sentences: Sentence[];
    sources: string[];
    first_level: number;
    last_level: number;
    approvals_to_publish: number;
};

const selectClass = 'border-input bg-background h-9 w-full rounded-md border px-2 text-sm';

function AddSentence({ sources, levels }: { sources: string[]; levels: number[] }) {
    const form = useForm({ text: '', translation_ms: '', translation_en: '', level: levels[0], source: sources[0] });

    return (
        <Card>
            <CardHeader>
                <CardTitle>Add a sentence</CardTitle>
                <CardDescription>
                    Write the Arabic fully voweled. The engine suggests the i&rsquo;rab of each word as a draft; check
                    and correct it on the next page.
                </CardDescription>
            </CardHeader>
            <CardContent>
                <form
                    className="grid gap-4"
                    onSubmit={(event) => {
                        event.preventDefault();
                        form.post('/admin/grammar');
                    }}
                >
                    <div className="grid gap-2">
                        <Label htmlFor="text">Arabic sentence</Label>
                        <Input
                            id="text"
                            lang="ar"
                            dir="rtl"
                            className="font-arabic text-xl"
                            value={form.data.text}
                            onChange={(event) => form.setData('text', event.target.value)}
                            required
                        />
                        {form.errors.text && <p className="text-destructive text-sm">{form.errors.text}</p>}
                    </div>
                    <div className="grid gap-4 sm:grid-cols-2">
                        <div className="grid gap-2">
                            <Label htmlFor="translation_ms">Malay translation</Label>
                            <Input
                                id="translation_ms"
                                value={form.data.translation_ms}
                                onChange={(event) => form.setData('translation_ms', event.target.value)}
                                required
                            />
                            {form.errors.translation_ms && (
                                <p className="text-destructive text-sm">{form.errors.translation_ms}</p>
                            )}
                        </div>
                        <div className="grid gap-2">
                            <Label htmlFor="translation_en">English translation (optional)</Label>
                            <Input
                                id="translation_en"
                                value={form.data.translation_en}
                                onChange={(event) => form.setData('translation_en', event.target.value)}
                            />
                        </div>
                        <div className="grid gap-2">
                            <Label htmlFor="level">Level</Label>
                            <select
                                id="level"
                                className={selectClass}
                                value={form.data.level}
                                onChange={(event) => form.setData('level', Number(event.target.value))}
                            >
                                {levels.map((level) => (
                                    <option key={level} value={level}>
                                        Level {level}
                                    </option>
                                ))}
                            </select>
                            {form.errors.level && <p className="text-destructive text-sm">{form.errors.level}</p>}
                        </div>
                        <div className="grid gap-2">
                            <Label htmlFor="source">Source</Label>
                            <select
                                id="source"
                                className={selectClass}
                                value={form.data.source}
                                onChange={(event) => form.setData('source', event.target.value)}
                            >
                                {sources.map((source) => (
                                    <option key={source} value={source}>
                                        {sourceNames[source] ?? source}
                                    </option>
                                ))}
                            </select>
                        </div>
                    </div>
                    <div>
                        <Button type="submit" disabled={form.processing}>
                            Add and check the i&rsquo;rab
                        </Button>
                    </div>
                </form>
            </CardContent>
        </Card>
    );
}

export default function Grammar({
    status,
    statuses,
    sentences,
    sources,
    first_level: firstLevel,
    last_level: lastLevel,
    approvals_to_publish: approvalsToPublish,
}: Props) {
    const levels = Array.from({ length: lastLevel - firstLevel + 1 }, (_, index) => firstLevel + index);

    return (
        <Frame>
            <AddSentence sources={sources} levels={levels} />
            <Card>
                <CardHeader>
                    <CardTitle>Sentences</CardTitle>
                    <CardDescription>
                        A sentence reaches learners once {approvalsToPublish} teachers approve its i&rsquo;rab. Saving
                        a change to the i&rsquo;rab clears the approvals.
                    </CardDescription>
                    <nav className="flex flex-wrap gap-2 pt-2">
                        {statuses.map((each) => (
                            <Button key={each} asChild size="sm" variant={each === status ? 'default' : 'outline'}>
                                <Link href={`/admin/grammar?status=${each}`}>{statusNames[each] ?? each}</Link>
                            </Button>
                        ))}
                    </nav>
                </CardHeader>
                <CardContent>
                    {sentences.length === 0 ? (
                        <p className="text-muted-foreground text-sm">No sentences here.</p>
                    ) : (
                        <ul>
                            {sentences.map((sentence) => (
                                <li key={sentence.id} className="grid gap-1 border-b py-3 last:border-b-0">
                                    <Link
                                        href={`/admin/grammar/${sentence.id}`}
                                        className="font-arabic text-2xl hover:underline"
                                        lang="ar"
                                        dir="rtl"
                                    >
                                        {sentence.text}
                                    </Link>
                                    <p className="text-muted-foreground flex flex-wrap items-center gap-2 text-sm">
                                        {sentence.translation_ms}
                                        <Badge variant="secondary">Level {sentence.level}</Badge>
                                        <Badge variant="outline">
                                            {sentence.approvals}/{approvalsToPublish} approvals
                                        </Badge>
                                    </p>
                                </li>
                            ))}
                        </ul>
                    )}
                </CardContent>
            </Card>
        </Frame>
    );
}
