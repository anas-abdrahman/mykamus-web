import { Link, usePage } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import { arabicOf } from '../components/EntryCard';
import Icon from '../components/Icon';
import { withLayout } from '../components/Layout';
import ReportMistake from '../components/ReportMistake';
import { copy, favorite, share, speak } from '../lib/actions';
import { NONE, read, useStored, write } from '../lib/storage';
import {
    type Detail,
    type Entry,
    type Lang,
    type RelatedWord,
    type Declension,
    type Tasrif,
    type TasrifNote,
    wordTypes,
} from '../lib/types';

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
};

/** The meanings of one language: a numbered line for each sense, each meaning a link to the words that share it. */
function Meanings({ label, language, voice, senses, text }: MeaningProps) {
    return (
        <section className={`card meanings ${language}`} lang={language}>
            <header>
                <h2>{label}</h2>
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

const forms = [
    '',
    'I',
    'II',
    'III',
    'IV',
    'V',
    'VI',
    'VII',
    'VIII',
    'IX',
    'X',
    'I (four letters)',
    'II (four letters)',
    'IV (four letters)',
    'XI',
];

const kinds: Record<string, string> = {
    salim: 'sound (sahih salim)',
    mahmuz: 'with hamza (mahmuz)',
    mithal: 'first letter weak (mithal)',
    ajwaf: 'middle letter weak (ajwaf)',
    naqis: 'last letter weak (naqis)',
    mudhaaf: 'doubled (mudha\u2018af)',
    lafif: 'two weak letters (lafif)',
};

/** Why the verb is conjugated as it is, rule by rule, in Malay, with examples from its own table. */
function Notes({ notes }: { notes: TasrifNote[] }) {
    return (
        <div className="tasrif-notes" lang="ms">
            <h3>Kenapa begini?</h3>
            {notes.map((note) => (
                <details key={note.rule}>
                    <summary>{note.rule}</summary>
                    <p>{note.text}</p>
                    {note.examples.length > 0 && (
                        <p className="tasrif-examples" lang="ar" dir="rtl">
                            {note.examples.map((example, index) => (
                                <span key={index}>
                                    {example.before ? `${example.before} ← ${example.after}` : example.after}
                                </span>
                            ))}
                        </p>
                    )}
                </details>
            ))}
        </div>
    );
}

/** Ism fa'il and ism maf'ul for one, two and many, men and women. Broken plurals are heard, so they are not made. */
function ParticipleTable({ active, passive }: { active?: Declension; passive?: Declension }) {
    const rows = [
        ['اسم الفاعل', active],
        ['اسم المفعول', passive],
    ].filter((row): row is [string, Declension] => row[1] !== undefined);
    if (rows.length === 0) return null;

    return (
        <>
            <p className="tasrif-about">
                Participles for one, two and many (sound plurals; a broken plural such as كُتَّاب is in the dictionary).
            </p>
            <div className="tasrif-scroll">
                <table lang="ar" dir="rtl">
                    <thead>
                        <tr>
                            <th scope="col"></th>
                            <th scope="col">المفرد</th>
                            <th scope="col">المثنى</th>
                            <th scope="col">الجمع</th>
                            <th scope="col">المؤنث</th>
                            <th scope="col">مثنى المؤنث</th>
                            <th scope="col">جمع المؤنث</th>
                        </tr>
                    </thead>
                    <tbody>
                        {rows.map(([name, forms]) => (
                            <tr key={name}>
                                <th scope="row">{name}</th>
                                <td>{forms.singular}</td>
                                <td>{forms.dual}</td>
                                <td>{forms.plural}</td>
                                <td>{forms.feminine}</td>
                                <td>{forms.feminine_dual}</td>
                                <td>{forms.feminine_plural}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </>
    );
}

/** The present and the imperative with the emphatic nun: heavy (thaqilah) and light (khafifah). */
function EmphaticTable({ emphatic }: { emphatic: NonNullable<Tasrif['emphatic']> }) {
    const light = new Map(emphatic.present_light.map((cell) => [cell.person.key, cell.text]));
    const imperative = new Map(emphatic.imperative.map((cell) => [cell.person.key, cell.text]));
    const imperativeLight = new Map(emphatic.imperative_light.map((cell) => [cell.person.key, cell.text]));

    return (
        <>
            <p className="tasrif-about">With the emphatic nun (nun taukid), as after the lam of an oath: لَـ…</p>
            <div className="tasrif-scroll">
                <table lang="ar" dir="rtl">
                    <thead>
                        <tr>
                            <th scope="col">الضمير</th>
                            <th scope="col">المضارع (الثقيلة)</th>
                            <th scope="col">المضارع (الخفيفة)</th>
                            <th scope="col">الأمر (الثقيلة)</th>
                            <th scope="col">الأمر (الخفيفة)</th>
                        </tr>
                    </thead>
                    <tbody>
                        {emphatic.present.map((cell) => (
                            <tr key={cell.person.key}>
                                <th scope="row">{cell.person.arabic}</th>
                                <td>{cell.text}</td>
                                <td>{light.get(cell.person.key) ?? ''}</td>
                                <td>{imperative.get(cell.person.key) ?? ''}</td>
                                <td>{imperativeLight.get(cell.person.key) ?? ''}</td>
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
        </>
    );
}

/** The conjugation of a verb. It is made by rules and says so until a teacher has checked them. */
function Conjugation({ tasrif }: { tasrif: Tasrif }) {
    const imperative = new Map(tasrif.imperative.map((cell) => [cell.person.key, cell.text]));
    const prohibition = new Map(tasrif.prohibition.map((cell) => [cell.person.key, cell.text]));
    const nouns = [
        ['Ism fa\u2018il', tasrif.active],
        ['Ism maf\u2018ul', tasrif.passive],
        ['Masdar', tasrif.noun],
        ['Ism makan / zaman', tasrif.place],
        ['Masdar mimi', tasrif.mimi_masdar ?? ''],
        ['Ism marrah', tasrif.instance],
        ['Ism hay\u2019ah', tasrif.manner],
        ['Ism tafdil', [tasrif.elative, tasrif.elative_feminine].filter(Boolean).join(' / ')],
    ].filter(([, text]) => text !== '');

    return (
        <section className="card tasrif">
            <h2>Tasrif</h2>
            {tasrif.phrase_verb && (
                <p className="tasrif-about">
                    Of the verb{' '}
                    <span lang="ar" dir="rtl">
                        {tasrif.phrase_verb}
                    </span>{' '}
                    in this phrase.
                </p>
            )}
            <p className="tasrif-about">
                Form {forms[tasrif.form]} · {kinds[tasrif.kind] ?? tasrif.kind} · root{' '}
                <span lang="ar">{tasrif.root}</span>
            </p>
            {tasrif.pattern && (
                <p className="tasrif-about">
                    Wazan:{' '}
                    <span lang="ar" dir="rtl">
                        {tasrif.pattern}
                    </span>
                </p>
            )}
            {tasrif.majhul && (
                <p className="tasrif-about">
                    {tasrif.active_unknown
                        ? 'The dictionary writes this verb in the passive (majhul). Its active forms depend on its bab, which the passive does not show, so only the passive is given.'
                        : 'The dictionary writes this verb in the passive (majhul), as it is mostly used so. Its active forms are given too.'}
                </p>
            )}
            <p className="tasrif-unchecked">Made by the rules of sarf. Not yet checked by a teacher.</p>
            {tasrif.line && tasrif.line.length > 0 && (
                <div className="tasrif-line" lang="ar" dir="rtl">
                    <h3 lang="ms" dir="ltr">
                        Tasrif istilahi
                    </h3>
                    <p>
                        {tasrif.line.map((part) => (
                            <span key={part.name} title={part.name}>
                                {part.lead && <small>{part.lead} </small>}
                                {part.text}{' '}
                            </span>
                        ))}
                    </p>
                </div>
            )}
            {tasrif.past.length > 0 && (
                <>
                    <div className="tasrif-scroll">
                        <table lang="ar" dir="rtl">
                            <thead>
                                <tr>
                                    <th scope="col">الضمير</th>
                                    <th scope="col">الماضي</th>
                                    <th scope="col">المضارع</th>
                                    <th scope="col">الأمر</th>
                                </tr>
                            </thead>
                            <tbody>
                                {tasrif.past.map((cell, index) => (
                                    <tr key={cell.person.key}>
                                        <th scope="row">{cell.person.arabic}</th>
                                        <td>{cell.text}</td>
                                        <td>{tasrif.present[index]?.text}</td>
                                        <td>{imperative.get(cell.person.key) ?? ''}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                    <div className="tasrif-scroll">
                        <table lang="ar" dir="rtl">
                            <thead>
                                <tr>
                                    <th scope="col">الضمير</th>
                                    <th scope="col">لَنْ (المنصوب)</th>
                                    <th scope="col">لَمْ (المجزوم)</th>
                                    <th scope="col">النهي</th>
                                </tr>
                            </thead>
                            <tbody>
                                {tasrif.subjunctive.map((cell, index) => (
                                    <tr key={cell.person.key}>
                                        <th scope="row">{cell.person.arabic}</th>
                                        <td>{cell.text}</td>
                                        <td>{tasrif.jussive[index]?.text}</td>
                                        <td>{prohibition.get(cell.person.key) ?? ''}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                </>
            )}
            {tasrif.passive_past.length > 0 && (
                <>
                    <p className="tasrif-about">
                        Passive (majhul): only for a verb that takes an object (fi&lsquo;il muta&lsquo;addi).
                    </p>
                    <div className="tasrif-scroll">
                        <table lang="ar" dir="rtl">
                            <thead>
                                <tr>
                                    <th scope="col">الضمير</th>
                                    <th scope="col">الماضي المجهول</th>
                                    <th scope="col">المضارع المجهول</th>
                                </tr>
                            </thead>
                            <tbody>
                                {tasrif.passive_past.map((cell, index) => (
                                    <tr key={cell.person.key}>
                                        <th scope="row">{cell.person.arabic}</th>
                                        <td>{cell.text}</td>
                                        <td>{tasrif.passive_present[index]?.text}</td>
                                    </tr>
                                ))}
                            </tbody>
                        </table>
                    </div>
                </>
            )}
            <ParticipleTable active={tasrif.active_forms} passive={tasrif.passive_forms} />
            {tasrif.wonder && (
                <p className="tasrif-about">
                    Fi&lsquo;il ta&lsquo;ajjub (how much it is so), only for a meaning that can be more or less:{' '}
                    <span lang="ar" dir="rtl">
                        {tasrif.wonder.first} · {tasrif.wonder.second}
                    </span>
                </p>
            )}
            {tasrif.emphatic && tasrif.emphatic.present.length > 0 && <EmphaticTable emphatic={tasrif.emphatic} />}
            <dl className="tasrif-nouns">
                {nouns.map(([name, text]) => (
                    <div key={name}>
                        <dt>{name}</dt>
                        <dd lang="ar" dir="rtl">
                            {text}
                        </dd>
                    </div>
                ))}
            </dl>
            {!tasrif.active_unknown && (
                <p className="tasrif-about">
                    Ism tafdil is said only of a meaning that can be more or less. For a verb that takes no object, the
                    ism maf{'\u2018'}ul is used only with a preposition, as in <span lang="ar">مَجْلُوسٌ عَلَيْهِ</span>.
                </p>
            )}
            {tasrif.notes.length > 0 && <Notes notes={tasrif.notes} />}
        </section>
    );
}

type Family = { root: string; members: { label: string; mizan?: string; word: Entry }[]; total: number };

type Props = {
    entry: Entry;
    detail: Detail;
    related: RelatedWord[];
    checked: boolean;
    tasrif: Tasrif | null;
    family: Family | null;
};

/** The dictionary words of the same root, verbs by form first, as the rules of sarf read them. */
function RootFamily({ family, current }: { family: Family; current: number }) {
    return (
        <section className="card family" lang="ms">
            <h2>
                Keluarga akar <span lang="ar">{family.root}</span>
            </h2>
            <ul>
                {family.members.map((member) => (
                    <li key={member.word.id} aria-current={member.word.id === current || undefined}>
                        <Link href={`/word/${member.word.slug}`}>
                            <span lang="ar" dir="rtl">
                                {member.word.arabic}
                            </span>
                            <small>
                                {member.mizan && (
                                    <>
                                        <span lang="ar" dir="rtl">
                                            {member.mizan}
                                        </span>{' '}
                                        ·{' '}
                                    </>
                                )}
                                {member.label} · {member.word.malay}
                            </small>
                        </Link>
                    </li>
                ))}
            </ul>
            {family.total > family.members.length && (
                <p className="tasrif-about">
                    {family.members.length} daripada {family.total} perkataan ditunjukkan.
                </p>
            )}
            <p className="tasrif-unchecked">Dibaca mengikut kaedah sarf. Belum disemak oleh guru.</p>
        </section>
    );
}

export default function Word({ entry, detail, related, checked, tasrif, family }: Props) {
    const { community } = usePage().props as { community?: boolean };
    const saved = useStored<number[]>('fav', NONE).includes(entry.id);
    const textScale = useStored<number>('textScale', 1);
    const [heartClicks, setHeartClicks] = useState(0);
    const [backUrl, setBackUrl] = useState('/');
    const meanings = [entry.malay, entry.english].filter(Boolean);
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
                        label="Melayu"
                        language="ms"
                        voice="ms-MY"
                        senses={detail.malay_senses}
                        text={entry.malay}
                    />
                )}
                {detail.english_senses.length > 0 && (
                    <Meanings
                        label="English"
                        language="en"
                        voice="en-US"
                        senses={detail.english_senses}
                        text={entry.english}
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

            {tasrif && <Conjugation tasrif={tasrif} />}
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
