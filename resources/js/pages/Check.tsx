import { Link } from '@inertiajs/react';
import { type FormEvent, useState } from 'react';

import Icon from '../components/Icon';
import { withLayout } from '../components/Layout';

type Language = 'ms' | 'en' | 'ar';
type Kind = 'mistake' | 'note';
type EngineName = 'spelling' | 'syntax' | 'nahwu' | 'balaghah';

type Finding = {
    span: { start: number; end: number };
    kind: Kind;
    rule: string;
    explanation: string;
    suggestion?: string;
    confidence: 'certain' | 'likely' | 'unknown';
    engine: EngineName;
};

type Checked = { language: Language; text: string; findings: Finding[] };

type Props = { most_characters: number };

const MISTAKE: Kind = 'mistake';
const ARABIC: Language = 'ar';
const LIKELY = 'likely';
const TOO_MANY_REQUESTS = 429;

/** The languages a text in Latin letters can be read in; a text in Arabic letters is always read as Arabic. */
const latinLanguages: { code: Language; name: string }[] = [
    { code: 'ms', name: 'Malay' },
    { code: 'en', name: 'English' },
];

const languageNames: Record<Language, string> = { ms: 'Malay', en: 'English', ar: 'Arabic' };

const engineNames: Record<EngineName, string> = {
    spelling: 'Spelling',
    syntax: 'Grammar',
    nahwu: 'Nahwu',
    balaghah: 'Balaghah',
};

const arabicLetters = /\p{Script=Arabic}/u;

/** The part of the text a finding is about. Spans count characters, not UTF-16 units. */
function partOf(characters: string[], finding: Finding): string {
    return characters.slice(finding.span.start, finding.span.end).join('');
}

/** The text, with the mistakes marked and the chosen finding lit. */
function MarkedText({ checked, chosen }: { checked: Checked; chosen: Finding | null }) {
    const characters = Array.from(checked.text);
    const mistaken = new Array<boolean>(characters.length).fill(false);
    checked.findings
        .filter((finding) => finding.kind === MISTAKE)
        .forEach((finding) => mistaken.fill(true, finding.span.start, finding.span.end));
    const lit = (index: number) => chosen !== null && index >= chosen.span.start && index < chosen.span.end;

    const pieces: { text: string; mistaken: boolean; lit: boolean }[] = [];
    characters.forEach((character, index) => {
        const last = pieces[pieces.length - 1];
        if (last && last.mistaken === mistaken[index] && last.lit === lit(index)) {
            last.text += character;
        } else {
            pieces.push({ text: character, mistaken: mistaken[index], lit: lit(index) });
        }
    });

    const arabic = checked.language === ARABIC;
    return (
        <p className="card check-text" lang={checked.language} dir={arabic ? 'rtl' : 'ltr'}>
            {pieces.map((piece, index) => (
                <span
                    key={index}
                    className={[piece.mistaken && 'check-mistake', piece.lit && 'check-lit'].filter(Boolean).join(' ')}
                >
                    {piece.text}
                </span>
            ))}
        </p>
    );
}

function FindingRow({
    finding,
    characters,
    language,
    chosen,
    onChoose,
}: {
    finding: Finding;
    characters: string[];
    language: Language;
    chosen: boolean;
    onChoose: () => void;
}) {
    const part = partOf(characters, finding);
    return (
        <li>
            <button
                type="button"
                className={`card check-finding ${finding.kind}`}
                aria-pressed={chosen}
                onClick={onChoose}
            >
                <span className="check-heading">
                    <span className="check-engine">{engineNames[finding.engine]}</span>
                    {finding.confidence === LIKELY && <span className="check-likely">likely</span>}
                </span>
                <span className="check-part" dir={language === ARABIC ? 'rtl' : 'ltr'}>
                    <span lang={language} dir="auto">
                        {part}
                    </span>
                    {finding.suggestion && (
                        <>
                            <Icon name="next" />
                            <b lang={language} dir="auto">
                                {finding.suggestion}
                            </b>
                        </>
                    )}
                </span>
                <span className="check-explanation" lang="ms">
                    {finding.explanation}
                </span>
            </button>
        </li>
    );
}

export default function Check({ most_characters: mostCharacters }: Props) {
    const [text, setText] = useState('');
    const [language, setLanguage] = useState<Language>('ms');
    const [checked, setChecked] = useState<Checked | null>(null);
    const [chosen, setChosen] = useState<Finding | null>(null);
    const [problem, setProblem] = useState('');
    const [checking, setChecking] = useState(false);

    const writesArabic = arabicLetters.test(text);

    async function check(event: FormEvent) {
        event.preventDefault();
        setChecking(true);
        setProblem('');
        try {
            const response = await fetch('/check', {
                method: 'POST',
                headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
                body: JSON.stringify({ text, language }),
            });
            if (response.status === TOO_MANY_REQUESTS) {
                setProblem('Please wait a minute and try again.');
                return;
            }
            const body = (await response.json()) as Checked & { message?: string };
            if (!response.ok) {
                setProblem(body.message ?? 'Something went wrong.');
                return;
            }
            setChecked(body);
            setChosen(null);
        } catch {
            setProblem('You seem to be offline. Please try again later.');
        } finally {
            setChecking(false);
        }
    }

    const characters = checked ? Array.from(checked.text) : [];
    const byPlace = (first: Finding, second: Finding) => first.span.start - second.span.start;
    const mistakes = checked ? checked.findings.filter((finding) => finding.kind === MISTAKE).sort(byPlace) : [];
    const notes = checked ? checked.findings.filter((finding) => finding.kind !== MISTAKE).sort(byPlace) : [];

    const rows = (findings: Finding[]) => (
        <ul className="check-findings">
            {findings.map((finding, index) => (
                <FindingRow
                    key={`${finding.engine}-${finding.rule}-${finding.span.start}-${index}`}
                    finding={finding}
                    characters={characters}
                    language={checked?.language ?? language}
                    chosen={chosen === finding}
                    onChoose={() => setChosen(chosen === finding ? null : finding)}
                />
            ))}
        </ul>
    );

    return (
        <section className="page check">
            <div className="dhead">
                <Link className="icon" href="/" aria-label="Back">
                    <Icon name="back" />
                </Link>
                <h1>Check a sentence</h1>
            </div>

            <form className="card check-form" onSubmit={(event) => void check(event)}>
                <label htmlFor="check-text">Write a sentence in Malay, English or Arabic</label>
                <textarea
                    id="check-text"
                    required
                    rows={4}
                    maxLength={mostCharacters}
                    value={text}
                    dir="auto"
                    placeholder="For example: Dia lebih besar dari saya."
                    onChange={(event) => setText(event.target.value)}
                />
                <div className="check-actions">
                    {writesArabic ? (
                        <span className="chip" aria-current="true">
                            Arabic
                        </span>
                    ) : (
                        <div className="check-languages" role="radiogroup" aria-label="Language">
                            {latinLanguages.map((each) => (
                                <button
                                    key={each.code}
                                    type="button"
                                    role="radio"
                                    className="chip"
                                    aria-checked={language === each.code}
                                    onClick={() => setLanguage(each.code)}
                                >
                                    {each.name}
                                </button>
                            ))}
                        </div>
                    )}
                    <button type="submit" className="send" disabled={checking || text.trim() === ''}>
                        {checking ? 'Checking…' : 'Check'}
                    </button>
                </div>
                {problem && (
                    <p className="check-problem" role="alert">
                        {problem}
                    </p>
                )}
            </form>

            {checked && (
                <div className="check-result" aria-live="polite">
                    <MarkedText checked={checked} chosen={chosen} />

                    <h2>Corrections</h2>
                    {mistakes.length === 0 ? (
                        <p className="count check-none">
                            <Icon name="check" /> No mistakes found in this {languageNames[checked.language]} text.
                        </p>
                    ) : (
                        rows(mistakes)
                    )}

                    {notes.length > 0 && (
                        <>
                            <h2>{checked.language === ARABIC ? 'Styles (balaghah)' : 'Notes'}</h2>
                            {rows(notes)}
                        </>
                    )}
                </div>
            )}

            <p className="count check-preview">
                <Icon name="info" /> A preview: the engines work offline from written rules, and teachers are still
                checking them. A sentence they cannot read is not wrong.
            </p>
        </section>
    );
}

Check.layout = withLayout;
