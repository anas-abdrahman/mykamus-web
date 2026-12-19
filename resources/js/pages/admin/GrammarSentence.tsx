import { Link, router, useForm } from '@inertiajs/react';
import { useState } from 'react';

import Frame from '@/components/admin/Frame';
import { Badge } from '@/components/ui/badge';
import { Button } from '@/components/ui/button';
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card';
import { Label } from '@/components/ui/label';
import { Textarea } from '@/components/ui/textarea';
import {
    Decision,
    type IrabReview,
    type Option,
    type Options,
    Origin,
    type Sentence,
    type SentenceWord,
    sourceNames,
    statusNames,
} from '@/lib/grammar';

type Props = {
    sentence: Sentence;
    reviews: IrabReview[];
    notes: Record<number, string[]>;
    options: Options;
    approvals_to_publish: number;
    reviewer_id: number;
};

type WordIrab = Pick<SentenceWord, 'position' | 'word_type' | 'role' | 'state' | 'sign' | 'sign_kind' | 'irab_text'>;

const selectClass = 'border-input bg-background h-8 w-full rounded-md border px-2 text-sm';

function Choice({
    label,
    options,
    value,
    onChange,
    optional = true,
}: {
    label: string;
    options: Option[];
    value: string;
    onChange: (value: string) => void;
    optional?: boolean;
}) {
    return (
        <label className="grid gap-1 text-xs">
            <span className="text-muted-foreground">{label}</span>
            <select className={selectClass} value={value} onChange={(event) => onChange(event.target.value)}>
                {optional && <option value="">—</option>}
                {options.map((option) => (
                    <option key={option.value} value={option.value}>
                        {option.malay} · {option.arabic}
                    </option>
                ))}
            </select>
        </label>
    );
}

function WordEditor({
    word,
    text,
    origin,
    notes,
    options,
    onChange,
}: {
    word: WordIrab;
    text: string;
    origin: string;
    notes: string[];
    options: Options;
    onChange: (word: WordIrab) => void;
}) {
    const set = (field: keyof WordIrab) => (value: string) => onChange({ ...word, [field]: value });

    return (
        <li className="grid gap-3 border-b py-4 last:border-b-0">
            <div className="flex flex-wrap items-baseline justify-between gap-2">
                <span className="font-arabic text-2xl" lang="ar" dir="rtl">
                    {text}
                </span>
                <Badge variant="outline">{origin === Origin.Rule ? 'Engine draft' : 'Written by a teacher'}</Badge>
            </div>
            <div className="grid gap-2 sm:grid-cols-5">
                <Choice
                    label="Word type"
                    options={options.word_types}
                    value={word.word_type}
                    onChange={set('word_type')}
                    optional={false}
                />
                <Choice label="Role" options={options.roles} value={word.role} onChange={set('role')} />
                <Choice label="Case" options={options.states} value={word.state} onChange={set('state')} />
                <Choice label="Sign" options={options.signs} value={word.sign} onChange={set('sign')} />
                <Choice
                    label="Sign shown"
                    options={options.sign_kinds}
                    value={word.sign_kind}
                    onChange={set('sign_kind')}
                />
            </div>
            <label className="grid gap-1 text-xs">
                <span className="text-muted-foreground">I&rsquo;rab text</span>
                <Textarea
                    lang="ar"
                    dir="rtl"
                    className="font-arabic text-lg"
                    rows={2}
                    value={word.irab_text}
                    onChange={(event) => set('irab_text')(event.target.value)}
                />
            </label>
            {notes.length > 0 && (
                <ul className="text-muted-foreground grid gap-1 text-sm">
                    {notes.map((note) => (
                        <li key={note}>Engine: {note}</li>
                    ))}
                </ul>
            )}
        </li>
    );
}

type ReviewProps = { sentence: Sentence; reviews: IrabReview[]; reviewerId: number };

function ReviewBox({ sentence, reviews, reviewerId }: ReviewProps) {
    const [note, setNote] = useState(reviews.find((review) => review.reviewer_id === reviewerId)?.note ?? '');
    const decide = (decision: string) =>
        router.post(`/admin/grammar/${sentence.id}/review`, { decision, note }, { preserveScroll: true });

    return (
        <Card>
            <CardHeader>
                <CardTitle>Review</CardTitle>
                <CardDescription>
                    Approve when every word&rsquo;s i&rsquo;rab is right. Reject with a note to say what is wrong.
                </CardDescription>
            </CardHeader>
            <CardContent className="grid gap-4">
                {reviews.length > 0 && (
                    <ul className="grid gap-2 text-sm">
                        {reviews.map((review) => (
                            <li key={review.reviewer_id} className="flex flex-wrap gap-2">
                                <Badge variant={review.decision === Decision.Approve ? 'default' : 'destructive'}>
                                    {review.decision === Decision.Approve ? 'Approved' : 'Rejected'}
                                </Badge>
                                <span className="font-medium">{review.reviewer_name}</span>
                                {review.note && <span className="text-muted-foreground">{review.note}</span>}
                            </li>
                        ))}
                    </ul>
                )}
                <div className="grid gap-2">
                    <Label htmlFor="note">Note (optional)</Label>
                    <Textarea id="note" rows={2} value={note} onChange={(event) => setNote(event.target.value)} />
                </div>
                <div className="flex gap-2">
                    <Button type="button" onClick={() => decide(Decision.Approve)}>
                        Approve
                    </Button>
                    <Button type="button" variant="outline" onClick={() => decide(Decision.Reject)}>
                        Reject
                    </Button>
                </div>
            </CardContent>
        </Card>
    );
}

export default function GrammarSentence({
    sentence,
    reviews,
    notes,
    options,
    approvals_to_publish: approvalsToPublish,
    reviewer_id: reviewerId,
}: Props) {
    const form = useForm<{ words: WordIrab[] }>({
        words: sentence.words.map(({ position, word_type, role, state, sign, sign_kind, irab_text }) => ({
            position,
            word_type,
            role,
            state,
            sign,
            sign_kind,
            irab_text,
        })),
    });
    const errors = Object.values(form.errors);

    return (
        <Frame>
            <Card>
                <CardHeader>
                    <p className="text-sm">
                        <Link href="/admin/grammar" className="underline">
                            All sentences
                        </Link>
                    </p>
                    <CardTitle className="font-arabic text-3xl leading-relaxed" lang="ar" dir="rtl">
                        {sentence.text}
                    </CardTitle>
                    <CardDescription className="grid gap-1">
                        <span>{sentence.translation_ms}</span>
                        {sentence.translation_en && <span>{sentence.translation_en}</span>}
                    </CardDescription>
                    <p className="flex flex-wrap gap-2 pt-1">
                        <Badge>{statusNames[sentence.review_status] ?? sentence.review_status}</Badge>
                        <Badge variant="secondary">Level {sentence.level}</Badge>
                        <Badge variant="outline">{sourceNames[sentence.source] ?? sentence.source}</Badge>
                        <Badge variant="outline">
                            {sentence.approvals}/{approvalsToPublish} approvals
                        </Badge>
                    </p>
                </CardHeader>
                <CardContent>
                    <form
                        onSubmit={(event) => {
                            event.preventDefault();
                            form.post(`/admin/grammar/${sentence.id}/irab`, { preserveScroll: true });
                        }}
                    >
                        <ol>
                            {form.data.words.map((word, index) => (
                                <WordEditor
                                    key={word.position}
                                    word={word}
                                    text={sentence.words[index].text}
                                    origin={sentence.words[index].origin}
                                    notes={notes[word.position] ?? []}
                                    options={options}
                                    onChange={(changed) =>
                                        form.setData(
                                            'words',
                                            form.data.words.map((each, at) => (at === index ? changed : each)),
                                        )
                                    }
                                />
                            ))}
                        </ol>
                        {errors.length > 0 && (
                            <ul className="text-destructive grid gap-1 py-2 text-sm">
                                {errors.map((error) => (
                                    <li key={error}>{error}</li>
                                ))}
                            </ul>
                        )}
                        <div className="flex items-center gap-3 pt-4">
                            <Button type="submit" disabled={form.processing || !form.isDirty}>
                                Save i&rsquo;rab
                            </Button>
                            <span className="text-muted-foreground text-sm">
                                Saving clears the approvals; the sentence waits for review again.
                            </span>
                        </div>
                    </form>
                </CardContent>
            </Card>
            <ReviewBox sentence={sentence} reviews={reviews} reviewerId={reviewerId} />
        </Frame>
    );
}
