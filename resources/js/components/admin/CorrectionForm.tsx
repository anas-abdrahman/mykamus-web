import { useForm } from '@inertiajs/react';
import { RotateCcw, Save } from 'lucide-react';

import { Alert, AlertDescription } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card';
import { Checkbox } from '@/components/ui/checkbox';
import { Input } from '@/components/ui/input';
import { Label } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';
import type { Words } from '@/lib/admin';

type Props = {
    /** Where the draft is sent. */
    action: string;
    title: string;
    start: Words;
    hidden: boolean;
    note: string;
    original: Words | null;
    onDirty: (dirty: boolean) => void;
};

const fields = (words: Words) => ({
    arabic: words.arabic,
    form: words.form,
    malay: words.malay,
    english: words.english,
});

function Field({ id, label, children }: { id: string; label: string; children: React.ReactNode }) {
    return (
        <div className="grid gap-2">
            <Label htmlFor={id}>{label}</Label>
            {children}
        </div>
    );
}

export default function CorrectionForm({ action, title, start, hidden, note, original, onDirty }: Props) {
    const form = useForm({ ...fields(start), hidden, note });

    const change = (field: keyof typeof form.data, value: string | boolean) => {
        form.setData(field, value);
        onDirty(true);
    };
    const restore = (words: Words) => {
        form.setData({ ...fields(words), hidden: false, note: 'Kembali kepada asal' });
        onDirty(true);
    };
    const save = (event: React.FormEvent) => {
        event.preventDefault();
        form.post(action, { preserveScroll: true, onSuccess: () => onDirty(false) });
    };
    const text = (field: 'arabic' | 'form' | 'malay' | 'english' | 'note') => ({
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
                    <Field id="arabic" label="Arab">
                        <Input required {...arabic} {...text('arabic')} />
                    </Field>
                    <Field id="form" label="Sinonim atau bentuk (Arab)">
                        <Input {...arabic} {...text('form')} />
                    </Field>
                    <Field id="malay" label="Melayu">
                        <Textarea rows={2} {...text('malay')} />
                    </Field>
                    <Field id="english" label="English">
                        <Textarea rows={2} {...text('english')} />
                    </Field>
                    <Field id="note" label="Nota (pilihan)">
                        <Input {...text('note')} />
                    </Field>
                    <div className="flex items-center gap-2">
                        <Checkbox
                            id="hidden"
                            checked={form.data.hidden}
                            onCheckedChange={(checked) => change('hidden', checked === true)}
                        />
                        <Label htmlFor="hidden">Sembunyikan entri ini (contohnya berulang)</Label>
                    </div>
                    {errors.length > 0 && (
                        <Alert variant="destructive">
                            <AlertDescription>{errors.join(' ')}</AlertDescription>
                        </Alert>
                    )}
                    <div className="flex flex-wrap gap-2">
                        <Button disabled={form.processing}>
                            <Save />
                            Simpan draf
                        </Button>
                        {original && (
                            <Button type="button" variant="outline" onClick={() => restore(original)}>
                                <RotateCcw />
                                Isi semula teks asal
                            </Button>
                        )}
                    </div>
                </form>
            </CardContent>
        </Card>
    );
}
