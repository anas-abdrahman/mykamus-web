import { useForm } from '@inertiajs/react';
import { Plus, RotateCcw, Save, Trash2 } from 'lucide-react';

import Assistant from '@/components/admin/Assistant';

import { Alert, AlertDescription } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Checkbox } from '@/components/ui/checkbox';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';
import type { Example, Words } from '@/lib/admin';

type Props = {
    /** Empty while a new word is being written. */
    id: number | null;
    /** Where the draft is sent. */
    action: string;
    title: string;
    start: Words;
    note: string;
    original: Words | null;
    /** A guess at how mixed Malay and English should be told apart. */
    suggestion: { malay: string; english: string } | null;
    onDirty: (dirty: boolean) => void;
};

const fields = (words: Words) => ({
    arabic: words.arabic,
    form: words.form,
    malay: words.malay,
    english: words.english,
    word_type: words.word_type,
    root: words.root,
    plural: words.plural,
    examples: words.examples,
});

const wordTypes = [
    ['', 'Not set'],
    ['noun', 'Noun (اِسْم)'],
    ['verb', 'Verb (فِعْل)'],
    ['particle', 'Particle (حَرْف)'],
    ['adjective', 'Adjective (صِفَة)'],
    ['phrase', 'Phrase (عِبَارَة)'],
];

const blankExample: Example = { arabic: '', malay: '', english: '' };

function Field({ id, label, children }: { id: string; label: string; children: React.ReactNode }) {
    return (
        <div className="grid gap-2">
            <Label htmlFor={id}>{label}</Label>
            {children}
        </div>
    );
}

export default function CorrectionForm({ id, action, title, start, note, original, suggestion, onDirty }: Props) {
    const form = useForm({ ...fields(start), hidden: start.hidden, note });

    const change = (field: keyof typeof form.data, value: string | boolean | Example[]) => {
        form.setData(field, value);
        onDirty(true);
    };
    const changeExample = (at: number, part: keyof Example, value: string) =>
        change(
            'examples',
            form.data.examples.map((example, index) => (index === at ? { ...example, [part]: value } : example)),
        );
    const restore = (words: Words) => {
        form.setData({ ...fields(words), hidden: false, note: 'Back to the original' });
        onDirty(true);
    };
    const save = (event: React.FormEvent) => {
        event.preventDefault();
        form.post(action, { preserveScroll: true, onSuccess: () => onDirty(false) });
    };
    const text = (field: 'arabic' | 'form' | 'malay' | 'english' | 'root' | 'plural' | 'note') => ({
        id: field,
        value: form.data[field],
        onChange: (event: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>) =>
            change(field, event.target.value),
    });
    const arabic = { lang: 'ar', dir: 'rtl', className: 'font-arabic h-12 text-2xl md:text-2xl' };
    const errors = Object.values(form.errors);

    return (
        <Card>
            <CardHeader>
                <CardTitle>{title}</CardTitle>
            </CardHeader>
            <CardContent>
                <form className="grid gap-4" onSubmit={save}>
                    {suggestion && form.data.english === '' && (
                        <Alert>
                            <AlertDescription className="grid gap-2">
                                <p>English text seems mixed into the Malay. This is a guess: please check it.</p>
                                <p className="text-foreground">
                                    <b>Malay:</b> {suggestion.malay}
                                    <br />
                                    <b>English:</b> {suggestion.english}
                                </p>
                                <Button
                                    type="button"
                                    variant="secondary"
                                    size="sm"
                                    className="justify-self-start"
                                    onClick={() => {
                                        form.setData({ ...form.data, ...suggestion });
                                        onDirty(true);
                                    }}
                                >
                                    Use the suggestion
                                </Button>
                            </AlertDescription>
                        </Alert>
                    )}
                    <Field id="arabic" label="Arabic">
                        <Input required {...arabic} {...text('arabic')} />
                    </Field>
                    <Field id="form" label="Synonyms or forms (Arabic)">
                        <Input {...arabic} {...text('form')} />
                    </Field>
                    <Field id="malay" label="Malay">
                        <Textarea rows={2} {...text('malay')} />
                    </Field>
                    <Field id="english" label="English">
                        <Textarea rows={2} {...text('english')} />
                    </Field>
                    <p className="text-muted-foreground -mt-2 text-xs">
                        Pisahkan maksud yang sama dengan koma (,) dan maksud yang berbeza dengan koma bertitik (;).
                    </p>
                    <Assistant
                        id={id}
                        words={form.data}
                        wordTypes={wordTypes}
                        onUse={(values) => {
                            form.setData({ ...form.data, ...values });
                            onDirty(true);
                        }}
                    />
                    <div className="grid gap-4 sm:grid-cols-3">
                        <Field id="word_type" label="Word type">
                            <select
                                id="word_type"
                                className="border-input bg-card h-9 rounded-md border px-3 text-sm"
                                value={form.data.word_type}
                                onChange={(event) => change('word_type', event.target.value)}
                            >
                                {wordTypes.map(([value, name]) => (
                                    <option key={value} value={value}>
                                        {name}
                                    </option>
                                ))}
                            </select>
                        </Field>
                        <Field id="root" label="Root">
                            <Input {...arabic} placeholder="ك ت ب" {...text('root')} />
                        </Field>
                        <Field id="plural" label="Plural">
                            <Input {...arabic} {...text('plural')} />
                        </Field>
                    </div>

                    <fieldset className="grid gap-3">
                        <legend className="text-sm font-medium">Example sentences</legend>
                        {form.data.examples.map((example, at) => (
                            <div key={at} className="bg-muted grid gap-2 rounded-lg p-3">
                                <Input
                                    {...arabic}
                                    aria-label="Arabic example"
                                    placeholder="Arabic sentence"
                                    value={example.arabic}
                                    onChange={(event) => changeExample(at, 'arabic', event.target.value)}
                                />
                                <Input
                                    aria-label="Malay example"
                                    placeholder="Malay translation"
                                    value={example.malay}
                                    onChange={(event) => changeExample(at, 'malay', event.target.value)}
                                />
                                <Input
                                    aria-label="English example"
                                    placeholder="English translation"
                                    value={example.english}
                                    onChange={(event) => changeExample(at, 'english', event.target.value)}
                                />
                                <Button
                                    type="button"
                                    variant="ghost"
                                    size="sm"
                                    className="justify-self-end"
                                    onClick={() =>
                                        change(
                                            'examples',
                                            form.data.examples.filter((_, index) => index !== at),
                                        )
                                    }
                                >
                                    <Trash2 />
                                    Remove example
                                </Button>
                            </div>
                        ))}
                        {form.data.examples.length < 10 && (
                            <Button
                                type="button"
                                variant="outline"
                                size="sm"
                                className="justify-self-start"
                                onClick={() => change('examples', [...form.data.examples, blankExample])}
                            >
                                <Plus />
                                Add example
                            </Button>
                        )}
                    </fieldset>

                    <Field id="note" label="Note (optional)">
                        <Input {...text('note')} />
                    </Field>
                    <div className="flex items-center gap-2">
                        <Checkbox
                            id="hidden"
                            checked={form.data.hidden}
                            onCheckedChange={(checked) => change('hidden', checked === true)}
                        />
                        <Label htmlFor="hidden">Hide this entry (for example, a repeat)</Label>
                    </div>
                    {errors.length > 0 && (
                        <Alert variant="destructive">
                            <AlertDescription>{errors.join(' ')}</AlertDescription>
                        </Alert>
                    )}
                    <div className="flex flex-wrap gap-2">
                        <Button disabled={form.processing}>
                            <Save />
                            Save draft
                        </Button>
                        {original && (
                            <Button type="button" variant="outline" onClick={() => restore(original)}>
                                <RotateCcw />
                                Put the original text back
                            </Button>
                        )}
                    </div>
                </form>
            </CardContent>
        </Card>
    );
}
