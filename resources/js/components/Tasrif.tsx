import { useState } from 'react';

import { type Declension, type Tasrif, type TasrifCell, type TasrifNote } from '../lib/types';
import RootColoured, { LetterKey } from './RootColoured';

const kindNames: Record<string, string> = {
    salim: 'Sahih salim',
    mahmuz: 'Mahmuz',
    mithal: 'Mithal',
    ajwaf: 'Ajwaf',
    naqis: 'Naqis',
    mudhaaf: 'Mudha‘af',
    lafif: 'Lafif',
};

/** The persons in three groups, as sarf books set them out: the absent, the spoken to, the speaker. */
const groups: { name: string; keys: string[] }[] = [
    { name: 'Ghaib', keys: ['3ms', '3md', '3mp', '3fs', '3fd', '3fp'] },
    { name: 'Mukhatab', keys: ['2ms', '2md', '2mp', '2fs', '2fd', '2fp'] },
    { name: 'Mutakallim', keys: ['1s', '1p'] },
];

type Column = { name: string; cells: TasrifCell[] };

/** One table: a row per person, a column per form, the persons grouped. Persons no column has are left out. */
function PersonTable({ columns, root }: { columns: Column[]; root?: string }) {
    const byKey = columns.map((column) => new Map(column.cells.map((cell) => [cell.person.key, cell])));
    const personOf = (key: string) => byKey.find((cells) => cells.has(key))?.get(key)?.person.arabic;

    return (
        <div className="tasrif-scroll">
            <table lang="ar" dir="rtl">
                <thead>
                    <tr>
                        <th scope="col">الضمير</th>
                        {columns.map((column) => (
                            <th key={column.name} scope="col">
                                {column.name}
                            </th>
                        ))}
                    </tr>
                </thead>
                {groups.map((group) => {
                    const keys = group.keys.filter((key) => personOf(key));
                    if (keys.length === 0) return null;
                    return (
                        <tbody key={group.name}>
                            {keys.map((key) => (
                                <tr key={key}>
                                    <th scope="row">{personOf(key)}</th>
                                    {byKey.map((cells, index) => (
                                        <td key={columns[index].name}>
                                            <RootColoured text={cells.get(key)?.text ?? ''} root={root} />
                                        </td>
                                    ))}
                                </tr>
                            ))}
                        </tbody>
                    );
                })}
            </table>
        </div>
    );
}

/** A labelled word, Arabic large. */
function Fact({ label, text, root }: { label: string; text: string; root?: string }) {
    if (!text) return null;
    return (
        <div className="tasrif-fact">
            <span>{label}</span>
            <b lang="ar" dir="rtl">
                <RootColoured text={text} root={root} />
            </b>
        </div>
    );
}

function DeclensionTable({ active, passive, root }: { active?: Declension; passive?: Declension; root?: string }) {
    const rows = [
        ['Ism fa‘il', active],
        ['Ism maf‘ul', passive],
    ].filter((row): row is [string, Declension] => row[1] !== undefined);
    if (rows.length === 0) return null;
    const columns: [string, keyof Declension][] = [
        ['Mufrad', 'singular'],
        ['Muthanna', 'dual'],
        ['Jamak', 'plural'],
        ['Muannath', 'feminine'],
        ['Muthanna muannath', 'feminine_dual'],
        ['Jamak muannath', 'feminine_plural'],
    ];

    return (
        <>
            <h3>Singular, dual and plural</h3>
            <div className="tasrif-scroll">
                <table className="tasrif-declension">
                    <thead>
                        <tr>
                            <th scope="col"></th>
                            {rows.map(([name]) => (
                                <th key={name} scope="col">
                                    {name}
                                </th>
                            ))}
                        </tr>
                    </thead>
                    <tbody>
                        {columns.map(([name, key]) => (
                            <tr key={key}>
                                <th scope="row">{name}</th>
                                {rows.map(([rowName, forms]) => (
                                    <td key={rowName} lang="ar" dir="rtl">
                                        <RootColoured text={forms[key]} root={root} />
                                    </td>
                                ))}
                            </tr>
                        ))}
                    </tbody>
                </table>
            </div>
            <p className="tasrif-hint">
                Sound plurals only. A broken plural (such as كُتَّاب) is heard, not ruled: see the dictionary.
            </p>
        </>
    );
}

function Notes({ notes }: { notes: TasrifNote[] }) {
    return (
        <div className="tasrif-notes">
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

type Tab = { id: string; name: string; show: boolean; body: () => React.ReactNode };

/** The conjugation of a verb: a summary, then one part at a time. Made by rules; it says so until a teacher checks. */
export default function TasrifCard({ tasrif }: { tasrif: Tasrif }) {
    const hasActive = tasrif.past.length > 0;
    const emphatic = tasrif.emphatic;
    const tabs: Tab[] = [
        {
            id: 'asas',
            name: 'Madi · Mudari‘ · Amr',
            show: hasActive,
            body: () => (
                <PersonTable
                    root={tasrif.root}
                    columns={[
                        { name: 'الماضي', cells: tasrif.past },
                        { name: 'المضارع', cells: tasrif.present },
                        { name: 'الأمر', cells: tasrif.imperative },
                    ]}
                />
            ),
        },
        {
            id: 'mood',
            name: 'Mansub · Majzum',
            show: hasActive,
            body: () => (
                <PersonTable
                    root={tasrif.root}
                    columns={[
                        { name: 'لَنْ', cells: tasrif.subjunctive },
                        { name: 'لَمْ', cells: tasrif.jussive },
                        { name: 'النهي', cells: tasrif.prohibition },
                    ]}
                />
            ),
        },
        {
            id: 'majhul',
            name: 'Majhul',
            show: tasrif.passive_past.length > 0,
            body: () => (
                <>
                    <p className="tasrif-hint">
                        Passive (majhul) only for a verb that takes an object (fi&lsquo;il muta&lsquo;addi).
                    </p>
                    <PersonTable
                        root={tasrif.root}
                        columns={[
                            { name: 'الماضي', cells: tasrif.passive_past },
                            { name: 'المضارع', cells: tasrif.passive_present },
                        ]}
                    />
                </>
            ),
        },
        {
            id: 'taukid',
            name: 'Nun Taukid',
            show: !!emphatic && emphatic.present.length > 0,
            body: () =>
                emphatic && (
                    <>
                        <p className="tasrif-hint">
                            Usually after the lam of an oath: لَيَفْعَلَنَّ. The light nun is not used for the dual or the
                            feminine plural.
                        </p>
                        <PersonTable
                            root={tasrif.root}
                            columns={[
                                { name: 'المضارع (ثقيلة)', cells: emphatic.present },
                                { name: 'المضارع (خفيفة)', cells: emphatic.present_light },
                                { name: 'الأمر (ثقيلة)', cells: emphatic.imperative },
                                { name: 'الأمر (خفيفة)', cells: emphatic.imperative_light },
                            ]}
                        />
                    </>
                ),
        },
        {
            id: 'nama',
            name: 'Nouns',
            show: true,
            body: () => (
                <>
                    <div className="tasrif-facts">
                        <Fact root={tasrif.root} label="Ism fa‘il" text={tasrif.active} />
                        <Fact root={tasrif.root} label="Ism maf‘ul" text={tasrif.passive} />
                        <Fact root={tasrif.root} label="Masdar" text={tasrif.noun} />
                        <Fact root={tasrif.root} label="Masdar mimi" text={tasrif.mimi_masdar ?? ''} />
                        <Fact root={tasrif.root} label="Ism makan / zaman" text={tasrif.place} />
                        <Fact root={tasrif.root} label="Ism marrah" text={tasrif.instance} />
                        <Fact root={tasrif.root} label="Ism hai‘ah" text={tasrif.manner} />
                        <Fact
                            label="Ism tafdil"
                            text={[tasrif.elative, tasrif.elative_feminine].filter(Boolean).join(' · ')}
                        />
                        {tasrif.wonder && (
                            <Fact
                                root={tasrif.root}
                                label="Ta‘ajjub"
                                text={`${tasrif.wonder.first} · ${tasrif.wonder.second}`}
                            />
                        )}
                    </div>
                    {!tasrif.noun && hasActive && (
                        <p className="tasrif-hint">
                            The masdar of a bare verb is heard, not ruled: see the dictionary.
                        </p>
                    )}
                    {(tasrif.elative || tasrif.wonder) && (
                        <p className="tasrif-hint">
                            Ism tafdil and ta&lsquo;ajjub only for a meaning that can be more or less.
                        </p>
                    )}
                    <DeclensionTable active={tasrif.active_forms} passive={tasrif.passive_forms} root={tasrif.root} />
                </>
            ),
        },
        {
            id: 'kenapa',
            name: 'Why?',
            show: tasrif.notes.length > 0,
            body: () => <Notes notes={tasrif.notes} />,
        },
    ];
    const shown = tabs.filter((tab) => tab.show);
    const [open, setOpen] = useState(shown[0]?.id ?? '');
    const current = shown.find((tab) => tab.id === open) ?? shown[0];

    return (
        <section className="card tasrif" lang="en">
            <header className="tasrif-head">
                <h2>Tasrif</h2>
                <div className="tasrif-chips">
                    <span>{tasrif.category}</span>
                    {tasrif.bab && (
                        <span>
                            Bab <b lang="ar">{tasrif.bab}</b>
                        </span>
                    )}
                    {tasrif.pattern && (
                        <span lang="ar" dir="rtl">
                            {tasrif.pattern}
                        </span>
                    )}
                    <span>
                        Root <b lang="ar">{tasrif.root}</b>
                    </span>
                    <span>{kindNames[tasrif.kind] ?? tasrif.kind}</span>
                </div>
                {tasrif.phrase_verb && (
                    <p className="tasrif-hint">
                        Tasrif of the verb <span lang="ar">{tasrif.phrase_verb}</span> in this phrase.
                    </p>
                )}
                {tasrif.majhul && (
                    <p className="tasrif-hint">
                        {tasrif.active_unknown
                            ? 'The dictionary gives this verb in the passive (majhul). Its bab is not known, so only the passive is shown.'
                            : 'The dictionary gives this verb in the passive (majhul), as it is mostly used so.'}
                    </p>
                )}
            </header>

            {tasrif.line && tasrif.line.length > 0 && (
                <p className="tasrif-line" lang="ar" dir="rtl" title="Tasrif istilahi">
                    {tasrif.line.map((part) => (
                        <span key={part.name} title={part.name}>
                            {part.lead && <small>{part.lead} </small>}
                            <RootColoured text={part.text} root={tasrif.root} />{' '}
                        </span>
                    ))}
                </p>
            )}

            <LetterKey />

            <nav className="tasrif-tabs" aria-label="Parts of the tasrif">
                {shown.map((tab) => (
                    <button
                        key={tab.id}
                        type="button"
                        aria-pressed={tab.id === current?.id}
                        onClick={() => setOpen(tab.id)}
                    >
                        {tab.name}
                    </button>
                ))}
            </nav>
            <div className="tasrif-body">{current?.body()}</div>

            <p className="tasrif-unchecked">Made by the rules of sarf. Not yet checked by a teacher.</p>
        </section>
    );
}
