import { Link, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import { arabicOf } from '../components/EntryCard';
import Icon from '../components/Icon';
import { withLayout } from '../components/Layout';
import PhraseExamples, { wordOf } from '../components/PhraseExamples';
import ReportMistake from '../components/ReportMistake';
import RootFamily, { type Family } from '../components/RootFamily';
import TasrifCard from '../components/Tasrif';
import { copy, favorite, share, speak } from '../lib/actions';
import { NONE, read, useStored, write } from '../lib/storage';
import { type Detail, type Entry, type Lang, type RelatedWord, type Sense, type Tasrif, wordTypes } from '../lib/types';

const relationNames: Record<string, string> = {
    synonym: 'Synonym',
    antonym: 'Antonym',
    feminine: 'Feminine form',
    masculine: 'Masculine form',
    plural: 'Plural',
    singular: 'Singular',
    derived: 'Derived word',
    source: 'Derived from',
    broader: 'Broader word',
    narrower: 'Narrower word',
    collocation: 'Used with',
    related: 'Related',
};

type MeaningProps = {
    label: string;
    language: Lang;
    voice: string;
    senses: string[][];
    text: string;
    /** For a word with several senses, which of them this card gives: "Meaning 1". */
    sense?: string;
};

/** The meanings of one language: a numbered line for each sense, each meaning a link to the words that share it. */
function Meanings({ label, language, voice, senses, text, sense }: MeaningProps) {
    return (
        <section className={`card meanings ${language}`} lang={language}>
            <header>
                <h2>
                    {label}
                    {sense && (
                        <small className="meaning-of" lang="en">
                            {' '}
                            · {sense}
                        </small>
                    )}
                </h2>
                <button
                    type="button"
                    className="icon"
                    aria-label={`Pronounce ${label}`}
                    onClick={() => speak(text, voice)}
                >
                    <Icon name="volume" />
                </button>
                <button type="button" className="icon" aria-label={`Copy ${label}`} onClick={() => copy(text)}>
                    <Icon name="copy" />
                </button>
            </header>
            <ol className={senses.length > 1 ? 'numbered' : undefined}>
                {senses.map((meanings, sense) => (
                    <li key={sense}>
                        {meanings.map((meaning) => (
                            <Link key={meaning} className="chip" href="/" data={{ query: meaning, language }}>
                                {meaning}
                            </Link>
                        ))}
                    </li>
                ))}
            </ol>
        </section>
    );
}

type Props = {
    entry: Entry;
    detail: Detail;
    related: RelatedWord[];
    checked: boolean;
    tasrif: Tasrif | null;
    family: Family | null;
    /** The phrases built on this word, and how many there are. */
    phrases: Entry[];
    phrase_total: number;
    /** For a phrase, the words it is built on. */
    built_on: Entry[] | null;
    /** For a word the dictionary wrote as several entries, all its senses; this page is one of them. */
    senses: Sense[] | null;
};

/** The senses of the word, numbered: this page's sense is marked, the others lead to theirs. */
function SenseIndex({ senses, current }: { senses: Sense[]; current: number }) {
    return (
        <section className="card sense-index">
            <h2>This word has {senses.length} meanings</h2>
            <ol>
                {senses.map((sense) => {
                    const meanings = [sense.malay, sense.english].filter(Boolean).join(' · ');
                    return (
                        <li key={sense.id} className={sense.id === current ? 'current' : undefined}>
                            <span className="sense-number">{sense.position}.</span>
                            {sense.id === current ? (
                                <span aria-current="page">{meanings}</span>
                            ) : (
                                <Link href={`/word/${sense.slug}`}>{meanings}</Link>
                            )}
                        </li>
                    );
                })}
            </ol>
        </section>
    );
}

export default function Word({
    entry,
    detail,
    related,
    checked,
    tasrif,
    family,
    phrases,
    phrase_total: phraseTotal,
    built_on: builtOn,
    senses,
}: Props) {
    const { community } = usePage().props as { community?: boolean };
    const saved = useStored<number[]>('fav', NONE).includes(entry.id);
    const textScale = useStored<number>('textScale', 1);
    const [heartClicks, setHeartClicks] = useState(0);
    const [backUrl, setBackUrl] = useState('/');
    const meanings = [entry.malay, entry.english].filter(Boolean);
    // On a word with several senses, the Malay and English cards give this page's sense only, and say so.
    const position = senses && senses.length > 1 ? senses.find((sense) => sense.id === entry.id)?.position : undefined;
    const senseLabel = position ? `Meaning ${position}` : undefined;
    const facts = [
        ['Type', wordTypes[detail.word_type] ?? detail.word_type],
        ['Root', detail.root],
        ['Plural', detail.plural],
    ].filter(([, value]) => value !== '');

    useEffect(() => {
        const viewed = read<number[]>('viewed', NONE).filter((id) => id !== entry.id);
        write('viewed', [entry.id, ...viewed].slice(0, 60));
        setBackUrl(sessionStorage.getItem('lastSearch') ?? '/');
    }, [entry.id]);

    const changeTextSize = (change: number) =>
        write('textScale', Math.min(1.6, Math.max(0.8, Math.round((textScale + change) * 10) / 10)));

    return (
        <article className="detail">
            <div className="dhead">
                <Link className="icon" href={backUrl} aria-label="Back">
                    <Icon name="back" />
                </Link>
                <h1>Word details</h1>
                <span className="size">
                    <button type="button" aria-label="Decrease font size" onClick={() => changeTextSize(-0.1)}>
                        A−
                    </button>
                    <button type="button" aria-label="Increase font size" onClick={() => changeTextSize(0.1)}>
                        A+
                    </button>
                </span>
            </div>

            <header className="word-hero">
                <div
                    className="word-arabic"
                    lang="ar"
                    dir="rtl"
                    title="Tap to copy"
                    onClick={() => copy(arabicOf(entry))}
                >
                    {entry.arabic}
                </div>
                {facts.length > 0 && (
                    <dl className="facts">
                        {facts.map(([name, value]) => (
                            <div key={name}>
                                <dt>{name}</dt>
                                <dd dir="auto">{value}</dd>
                            </div>
                        ))}
                    </dl>
                )}
                <div className="word-actions">
                    <button type="button" onClick={() => speak(entry.arabic, 'ar-SA')}>
                        <Icon name="volume" /> Listen
                    </button>
                    <button
                        key={heartClicks}
                        type="button"
                        className={heartClicks ? 'pop' : ''}
                        aria-pressed={saved}
                        onClick={() => {
                            favorite(entry.id);
                            setHeartClicks(heartClicks + 1);
                        }}
                    >
                        <Icon name={saved ? 'heartOn' : 'heart'} /> {saved ? 'Saved' : 'Save'}
                    </button>
                    <button type="button" onClick={() => share(arabicOf(entry), meanings.join(' · '), location.href)}>
                        <Icon name="share" /> Share
                    </button>
                    <button type="button" onClick={() => copy([arabicOf(entry), ...meanings].join('\n'))}>
                        <Icon name="copy" /> Copy
                    </button>
                </div>
            </header>

            {checked && (
                <p className="checked">
                    <Icon name="check" /> Checked by the community
                </p>
            )}

            {senses && senses.length > 1 && <SenseIndex senses={senses} current={entry.id} />}

            {detail.forms.length > 0 && (
                <section className="related">
                    <h2>Related forms</h2>
                    <div lang="ar" dir="rtl">
                        {detail.forms.map((form) => (
                            <Link key={form} className="chip" href="/" data={{ query: form, language: 'ar' }}>
                                {form}
                            </Link>
                        ))}
                    </div>
                </section>
            )}

            <div className="meaning-grid">
                {detail.malay_senses.length > 0 && (
                    <Meanings
                        label="Malay"
                        language="ms"
                        voice="ms-MY"
                        senses={detail.malay_senses}
                        text={entry.malay}
                        sense={senseLabel}
                    />
                )}
                {detail.english_senses.length > 0 && (
                    <Meanings
                        label="English"
                        language="en"
                        voice="en-US"
                        senses={detail.english_senses}
                        text={entry.english}
                        sense={senseLabel}
                    />
                )}
            </div>

            {detail.examples.length > 0 && (
                <section className="card examples">
                    <h2>Examples</h2>
                    {detail.examples.map((example, index) => (
                        <figure key={index}>
                            <p lang="ar" dir="rtl">
                                {example.arabic}
                            </p>
                            {example.malay && <figcaption lang="ms">{example.malay}</figcaption>}
                            {example.english && <figcaption lang="en">{example.english}</figcaption>}
                        </figure>
                    ))}
                </section>
            )}

            {tasrif && <TasrifCard tasrif={tasrif} />}
            {phrases.length > 0 && (
                <section className="card examples-card" id="contoh-ayat">
                    <PhraseExamples word={entry} phrases={phrases} total={phraseTotal} />
                    {phraseTotal > phrases.length && (
                        <p className="tasrif-hint">
                            {phrases.length} of {phraseTotal} phrases shown.
                        </p>
                    )}
                </section>
            )}
            {builtOn && builtOn.length > 0 && (
                <section className="card examples-card">
                    <p className="phrase-examples-title">This phrase is built on</p>
                    <div className="built-on">
                        {builtOn.map((word) => (
                            <Link key={word.id} href={`/word/${word.slug}`}>
                                <span lang="ar" dir="rtl">
                                    {wordOf(word.arabic)}
                                </span>{' '}
                                <small>{word.malay}</small>
                            </Link>
                        ))}
                    </div>
                </section>
            )}
            {family && <RootFamily family={family} current={entry.id} />}

            {related.length > 0 && (
                <section className="similar">
                    <h2>Related words</h2>
                    <div>
                        {related.map(({ relation, word }) => (
                            <Link key={`${relation}-${word.id}`} className="card" href={`/word/${word.slug}`}>
                                <span className="similar-arabic" lang="ar" dir="rtl">
                                    {[word.arabic, word.form].filter(Boolean).join(' ')}
                                </span>
                                <span>
                                    <b>{relationNames[relation] ?? 'Related'}</b> · {word.malay || word.english}
                                </span>
                            </Link>
                        ))}
                    </div>
                </section>
            )}

            {community && (
                <Link className="suggest-link" href={`/community/words/${entry.id}/suggest`}>
                    Suggest a correction
                </Link>
            )}

            <ReportMistake key={entry.id} entryId={entry.id} />
        </article>
    );
}

Word.layout = withLayout;
