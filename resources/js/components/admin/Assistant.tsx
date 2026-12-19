import { useHttp, usePage } from '@inertiajs/react';
import { Check, LoaderCircle, Sparkles } from 'lucide-react';
import { useState } from 'react';

import { Alert, AlertDescription } from '@/components/ui/alert';
import { Button } from '@/components/ui/button';
import type { AiSuggestion, Example, Words } from '@/lib/admin';

type Values = Partial<Pick<Words, 'malay' | 'english' | 'word_type' | 'root' | 'plural' | 'examples'>>;

type Props = {
    /** Empty while a new word is being written. */
    id: number | null;
    words: Pick<Words, 'arabic' | 'form' | 'malay' | 'english' | 'word_type' | 'root' | 'plural' | 'examples'>;
    wordTypes: string[][];
    /** Copies proposed text into the form. */
    onUse: (values: Values) => void;
};

type Question = { id: number; arabic: string; form: string; malay: string; english: string };

type Reply = { suggestion?: AiSuggestion; error?: string };

const most = 10;

function Proposal({
    label,
    value,
    current,
    arabic,
    onUse,
}: {
    label: string;
    value: string;
    current: string;
    arabic?: boolean;
    onUse: () => void;
}) {
    if (value === '') return null;

    return (
        <div className="bg-card flex items-start gap-3 rounded-lg border p-3">
            <div className="min-w-0 grow">
                <p className="text-muted-foreground text-xs font-medium">{label}</p>
                <p {...(arabic ? { lang: 'ar', dir: 'rtl', className: 'font-arabic text-xl' } : {})}>{value}</p>
            </div>
            {value === current ? (
                <span className="text-muted-foreground flex items-center gap-1 text-xs">
                    <Check className="size-3.5" />
                    Same
                </span>
            ) : (
                <Button type="button" variant="outline" size="sm" onClick={onUse}>
                    Use
                </Button>
            )}
        </div>
    );
}

/** Asks the AI what the word could say. Nothing is kept until a person copies it into the form and saves. */
export default function Assistant({ id, words, wordTypes, onUse }: Props) {
    const enabled = usePage<{ assistant?: boolean }>().props.assistant;
    const ask = useHttp<Question, Reply>({ id: 0, arabic: '', form: '', malay: '', english: '' });
    const [reply, setReply] = useState<Reply | null>(null);

    if (!enabled) return null;

    const request = () => {
        setReply(null);
        ask.transform(() => ({
            id: id ?? 0,
            arabic: words.arabic,
            form: words.form,
            malay: words.malay,
            english: words.english,
        }));
        ask.post('/admin/assist', { onSuccess: setReply }).catch(() =>
            setReply({ error: 'The AI could not be reached. Please try again.' }),
        );
    };

    const suggestion = reply?.suggestion;
    const failure = reply?.error ?? Object.values(ask.errors).join(' ');
    const useExample = (example: Example) => onUse({ examples: [...words.examples, example] });
    const added = (example: Example) => words.examples.some((one) => one.arabic === example.arabic);

    return (
        <section className="bg-secondary/60 grid gap-3 rounded-xl p-3" aria-label="AI suggestion">
            <div className="flex flex-wrap items-center gap-3">
                <Button
                    type="button"
                    variant="secondary"
                    disabled={ask.processing || words.arabic.trim() === ''}
                    onClick={request}
                >
                    {ask.processing ? <LoaderCircle className="animate-spin" /> : <Sparkles />}
                    {ask.processing ? 'The AI is thinking…' : 'Ask the AI for a suggestion'}
                </Button>
                <p className="text-muted-foreground text-xs">
                    An AI suggestion can be wrong. Check it before you use it.
                </p>
            </div>

            {failure !== '' && (
                <Alert variant="destructive">
                    <AlertDescription>{failure}</AlertDescription>
                </Alert>
            )}

            {suggestion && (
                <div className="grid gap-2" aria-live="polite">
                    {suggestion.notes !== '' && (
                        <Alert>
                            <AlertDescription>{suggestion.notes}</AlertDescription>
                        </Alert>
                    )}
                    <Proposal
                        label="Malay"
                        value={suggestion.malay}
                        current={words.malay}
                        onUse={() => onUse({ malay: suggestion.malay })}
                    />
                    <Proposal
                        label="English"
                        value={suggestion.english}
                        current={words.english}
                        onUse={() => onUse({ english: suggestion.english })}
                    />
                    <Proposal
                        label="Word type"
                        value={
                            suggestion.word_type === ''
                                ? ''
                                : (wordTypes.find(([value]) => value === suggestion.word_type)?.[1] ?? '')
                        }
                        current={wordTypes.find(([value]) => value === words.word_type)?.[1] ?? ''}
                        onUse={() => onUse({ word_type: suggestion.word_type })}
                    />
                    <Proposal
                        label="Root"
                        arabic
                        value={suggestion.root}
                        current={words.root}
                        onUse={() => onUse({ root: suggestion.root })}
                    />
                    <Proposal
                        label="Plural"
                        arabic
                        value={suggestion.plural}
                        current={words.plural}
                        onUse={() => onUse({ plural: suggestion.plural })}
                    />
                    {suggestion.examples.map((example, at) => (
                        <div key={at} className="bg-card flex items-start gap-3 rounded-lg border p-3">
                            <div className="min-w-0 grow">
                                <p className="text-muted-foreground text-xs font-medium">Example sentences</p>
                                <p lang="ar" dir="rtl" className="font-arabic text-xl">
                                    {example.arabic}
                                </p>
                                <p className="text-sm">{example.malay}</p>
                                <p className="text-muted-foreground text-sm">{example.english}</p>
                            </div>
                            <Button
                                type="button"
                                variant="outline"
                                size="sm"
                                disabled={added(example) || words.examples.length >= most}
                                onClick={() => useExample(example)}
                            >
                                {added(example) ? 'Added' : 'Add'}
                            </Button>
                        </div>
                    ))}
                </div>
            )}
        </section>
    );
}
