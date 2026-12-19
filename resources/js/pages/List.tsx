import { Link } from '@inertiajs/react';
import { useCallback, useEffect, useState } from 'react';

import Icon from '../components/Icon';
import { withLayout } from '../components/Layout';
import { forms, rightSpelling, spellingChoices } from '../lib/imla';
import { accepted, choices, judge, label, levels, shuffled, type Verdict } from '../lib/quiz';
import { speakAloud } from '../lib/speech';
import { read, write } from '../lib/storage';
import {
    clearlyHeard,
    isDue,
    mastered,
    olderWords,
    progressOf,
    record,
    stamped,
    STUDY_KEY,
    today,
    type Proof,
    type Records,
} from '../lib/study';
import { textFor } from '../lib/text';
import { toast } from '../lib/toast';
import { type Entry } from '../lib/types';

type Props = {
    list: { code: string; owner: string; title: string; description: string };
    words: Entry[];
};

// A shared list is always in Malay.
const text = textFor('ms');

type Listening = {
    lang: string;
    maxAlternatives: number;
    onresult: (event: { results: ArrayLike<ArrayLike<{ transcript: string; confidence: number }>> }) => void;
    onerror: () => void;
    onend: () => void;
    start: () => void;
};

/** The browser's speech recognition, where it has one. */
function recogniser(): (new () => Listening) | undefined {
    if (typeof window === 'undefined') return undefined;
    const browser = window as unknown as Record<string, new () => Listening>;

    return browser.SpeechRecognition ?? browser.webkitSpeechRecognition;
}

/** What the browser thinks it heard, and how sure it is. */
type Heard = { text: string; confidence: number };

const saved = () => read<Records>(STUDY_KEY, {});

/** A typed or spoken answer. */
function Written({
    spelling,
    listening,
    onListening,
    onAnswer,
    onHeard,
}: {
    spelling: boolean;
    listening: boolean;
    onListening: (listening: boolean) => void;
    onAnswer: (typed: string) => void;
    onHeard: (guesses: Heard[]) => void;
}) {
    const [typed, setTyped] = useState('');
    const [problem, setProblem] = useState(false);
    const Recogniser = recogniser();

    function say() {
        if (!Recogniser) return;
        const speech = new Recogniser();
        speech.lang = 'ms-MY';
        speech.maxAlternatives = 5;
        speech.onresult = (event) =>
            onHeard(
                Array.from(event.results[0], (result) => ({
                    text: result.transcript,
                    confidence: result.confidence,
                })),
            );
        speech.onerror = () => setProblem(true);
        speech.onend = () => onListening(false);
        setProblem(false);
        onListening(true);
        speech.start();
    }

    return (
        <form
            className="community-form written"
            onSubmit={(event) => {
                event.preventDefault();
                if (typed.trim()) onAnswer(typed);
            }}
        >
            <label>
                <span>{spelling ? text.writeArabic : text.typeMeaning}</span>
                <input
                    autoFocus
                    autoComplete="off"
                    autoCorrect="off"
                    spellCheck={false}
                    lang={spelling ? 'ar' : undefined}
                    dir={spelling ? 'rtl' : undefined}
                    value={typed}
                    onChange={(event) => setTyped(event.target.value)}
                />
            </label>
            {problem && <p role="alert">{text.notHeard}</p>}
            <div className="practice-answers">
                {Recogniser && !spelling && (
                    <button type="button" className="soft" onClick={say} disabled={listening}>
                        {listening ? text.listening : text.speak}
                    </button>
                )}
                <button type="submit" className="send">
                    {text.check}
                </button>
            </div>
        </form>
    );
}

type Given = { text: string; verdict: Verdict };

// About one quiz question in three asks for the spelling, when the word allows it.
const SPELLING_ONE_IN = 3;

type Asked = { spelling: boolean; options: string[]; answer: string };

// A spelling due for review is asked when the meaning is not also due; otherwise about one question in three.
function asksSpelling(card: Entry) {
    const records = saved();
    const spelling = progressOf(records, card.id, 'spelling');
    const spellingDue = !!spelling && isDue(spelling, today());

    return (
        (spellingDue && !isDue(progressOf(records, card.id, 'meaning'), today())) ||
        Math.floor(Math.random() * SPELLING_ONE_IN) === 0
    );
}

function ask(card: Entry, words: Entry[], count: number): Asked {
    const word = forms(card.arabic)[0];
    if (word && label(card) && asksSpelling(card)) {
        const options = count ? spellingChoices(word, [...forms(card.arabic), ...forms(card.form)], count) : [];
        if (options) return { spelling: true, options, answer: word };
    }

    return { spelling: false, options: count ? (choices(card, words, count) ?? []) : [], answer: label(card) };
}

function speak(word: string) {
    const spoken = speakAloud(word, 'ar-SA');
    if (spoken === 'unsupported') toast(text.noSpeech);
    if (spoken === 'no-voice') toast(text.noArabicVoice);
}

/** Counts down while the page is in front and the student is not speaking; calls onEnd once at zero. */
function useCountdown(seconds: number, running: boolean, onEnd: () => void) {
    const [left, setLeft] = useState(seconds);

    useEffect(() => {
        if (!running) return;
        const timer = setInterval(() => {
            if (!document.hidden) setLeft((now) => Math.max(now - 1, 0));
        }, 1000);

        return () => clearInterval(timer);
    }, [running]);

    useEffect(() => {
        if (left === 0 && running) onEnd();
    }, [left, running, onEnd]);

    return left;
}

/** A quiz question: pick among the choices, or type or say the answer. */
function Question({
    card,
    words,
    count,
    seconds,
    onJudged,
    onNext,
}: {
    card: Entry;
    words: Entry[];
    count: number;
    seconds: number;
    onJudged: (spelling: boolean, correct: boolean, proof: Proof) => void;
    onNext: (known: boolean) => void;
}) {
    const [asked] = useState(() => ask(card, words, count));
    const [given, setGiven] = useState<Given | null>(null);
    const { spelling, options, answer } = asked;
    const [listening, setListening] = useState(false);
    const settle = useCallback(
        (result: Given, proof: Proof, keep = true) => {
            setGiven(result);
            if (keep) onJudged(spelling, result.verdict !== 'wrong', proof);
        },
        [onJudged, spelling],
    );
    // No answer in time counts as wrong.
    const timeUp = useCallback(() => settle({ text: '', verdict: 'wrong' }, 'recognition'), [settle]);
    const left = useCountdown(seconds, given === null && !listening, timeUp);

    function verdictOf(answered: string): Verdict {
        if (!spelling) return judge(answered, accepted(card));

        return rightSpelling(answered, [...forms(card.arabic), ...forms(card.form)]) ? 'right' : 'wrong';
    }

    // The best of the browser's guesses counts, but it only proves recall when it was clearly heard.
    function heard(guesses: Heard[]) {
        const order: Verdict[] = ['right', 'close', 'wrong'];
        const judged = guesses.map((guess, index) => ({ ...guess, index, verdict: verdictOf(guess.text) }));
        judged.sort((a, b) => order.indexOf(a.verdict) - order.indexOf(b.verdict));
        const best = judged[0];
        if (!best) return;
        const clear = clearlyHeard(best.index, best.confidence);
        // A browser that misheard must not take a word's progress away.
        const keep = best.verdict !== 'wrong' || clearlyHeard(0, guesses[0].confidence);
        settle(best, clear ? 'recall' : 'self', keep);
    }

    return (
        <>
            {!given && (
                <p className={`countdown${left <= 5 ? ' ending' : ''}`} role="timer">
                    {text.seconds(left)}
                </p>
            )}
            {spelling ? (
                <>
                    <p className="ask">{count ? text.whichSpelling : text.listenAndWrite}</p>
                    <p>
                        <b>{label(card)}</b>
                    </p>
                    {(count === 0 || given) && (
                        <button type="button" className="soft" onClick={() => speak(answer)}>
                            {text.listen}
                        </button>
                    )}
                </>
            ) : (
                <p className="practice-word" lang="ar" dir="rtl">
                    {card.arabic}
                </p>
            )}
            {options.map((option, index) => (
                <button
                    key={option}
                    type="button"
                    className={`choice${given && option === answer ? ' right' : ''}${
                        given && option === given.text && given.verdict === 'wrong' ? ' wrong' : ''
                    }`}
                    disabled={given !== null}
                    onClick={() =>
                        settle({ text: option, verdict: option === answer ? 'right' : 'wrong' }, 'recognition')
                    }
                >
                    <b>{'ABC'[index]}</b>
                    <span lang={spelling ? 'ar' : undefined} dir={spelling ? 'rtl' : undefined}>
                        {option}
                    </span>
                </button>
            ))}
            {count === 0 && !given && (
                <Written
                    spelling={spelling}
                    listening={listening}
                    onListening={setListening}
                    onAnswer={(typed) => settle({ text: typed, verdict: verdictOf(typed) }, 'recall')}
                    onHeard={heard}
                />
            )}
            {given && (
                <>
                    <p className={`verdict ${given.verdict}`} role="status">
                        {given.verdict === 'right' && text.right}
                        {given.verdict === 'close' && text.close}
                        {given.verdict === 'wrong' && (given.text === '' ? text.timeUp : text.wrong)}
                    </p>
                    {count === 0 && (
                        <p>
                            {given.text !== '' && `${text.yourAnswer} “${given.text}”. `}
                            {text.rightAnswer} <b dir="auto">{spelling ? answer : accepted(card).join(', ')}</b>
                        </p>
                    )}
                    <button type="button" className="send" autoFocus onClick={() => onNext(given.verdict !== 'wrong')}>
                        {text.next}
                    </button>
                </>
            )}
        </>
    );
}

/**
 * One round of the class's words and a few older ones. A word answered wrongly comes back before the round ends. What
 * the student knows is kept in this browser only.
 */
function Practice({ lesson, older, onClose }: { lesson: Entry[]; older: Entry[]; onClose: () => void }) {
    const [words] = useState(() => [...older, ...lesson]);
    // A choice level needs enough different meanings in the list to make wrong answers from.
    const allowed = levels.filter(
        (level) => level.choices === 0 || words.every((word) => choices(word, words, level.choices) !== null),
    );
    const [level, setLevel] = useState(() => allowed.find((one) => one.id === 'easy') ?? allowed[0]);
    const [queue, setQueue] = useState(() => [...shuffled(older), ...shuffled(lesson)]);
    const [turn, setTurn] = useState(0);
    const [open, setOpen] = useState(false);
    const card = queue[0];
    const id = card?.id;

    const keep = useCallback(
        (spelling: boolean, correct: boolean, proof: Proof) => {
            if (id === undefined) return;
            const skill = spelling ? 'spelling' : 'meaning';
            write(STUDY_KEY, stamped(record(saved(), id, skill, correct, proof), id, skill));
        },
        [id],
    );

    // The flashcards are the student's own word for it.
    function flashcard(known: boolean) {
        keep(false, known, 'self');
        answer(known);
    }

    function answer(known: boolean) {
        setQueue(known ? queue.slice(1) : [...queue.slice(1), card]);
        setOpen(false);
        setTurn(turn + 1);
    }

    if (!card) {
        const records = saved();
        const ids = lesson.map((word) => word.id);

        return (
            <div className="card community-form practice">
                <p>{text.wellDone(words.length)}</p>
                <p>
                    <b>{text.masteredMeaning(mastered(records, ids, 'meaning'), ids.length)}</b>
                    <br />
                    <b>{text.masteredSpelling(mastered(records, ids, 'spelling'), ids.length)}</b>
                </p>
                <small>
                    {text.masteryRule} {text.keptHere}
                </small>
                <button type="button" className="send" onClick={() => setQueue(shuffled(words))}>
                    {text.again}
                </button>
                <button type="button" className="soft" onClick={onClose}>
                    {text.backToList}
                </button>
            </div>
        );
    }

    return (
        <div className="card community-form practice">
            <nav className="tabs">
                {levels.map((one) => (
                    <button
                        key={one.id}
                        type="button"
                        aria-pressed={level.id === one.id}
                        disabled={!allowed.includes(one)}
                        onClick={() => {
                            setLevel(one);
                            setOpen(false);
                        }}
                    >
                        {text.levels[one.id]}
                    </button>
                ))}
            </nav>
            <progress max={words.length} value={words.length - queue.length} />
            {older.some((word) => word.id === card.id) && <small>{text.older}</small>}
            {level.id === 'cards' && (
                <>
                    <p className="practice-word" lang="ar" dir="rtl">
                        {card.arabic}
                    </p>
                    <button type="button" className="soft" onClick={() => speak(card.arabic)}>
                        {text.listen}
                    </button>
                </>
            )}
            {level.id !== 'cards' ? (
                <Question
                    key={`${turn}-${level.id}`}
                    card={card}
                    words={words}
                    count={level.choices}
                    seconds={level.seconds}
                    onJudged={keep}
                    onNext={answer}
                />
            ) : open ? (
                <>
                    <p>
                        <b>{card.malay}</b>
                        <br />
                        {card.english}
                    </p>
                    <div className="practice-answers">
                        <button type="button" className="soft" onClick={() => flashcard(false)}>
                            {text.notYet}
                        </button>
                        <button type="button" className="send" onClick={() => flashcard(true)}>
                            {text.known}
                        </button>
                    </div>
                </>
            ) : (
                <button type="button" className="send" onClick={() => setOpen(true)}>
                    {text.showAnswer}
                </button>
            )}
            <button type="button" className="soft" onClick={onClose}>
                {text.stop}
            </button>
        </div>
    );
}

function Report({ code }: { code: string }) {
    const [answer, setAnswer] = useState('');

    async function send(reason: string) {
        try {
            const response = await fetch(`/list/${code}/report`, {
                method: 'POST',
                headers: { 'Content-Type': 'application/json', Accept: 'application/json' },
                body: JSON.stringify({ reason }),
            });
            setAnswer(response.ok ? text.reportSent : text.wait);
        } catch {
            setAnswer(text.offline);
        }
    }

    if (answer) {
        return (
            <p className="report-done" role="status">
                {answer}
            </p>
        );
    }

    return (
        <details className="safety">
            <summary>{text.reportList}</summary>
            <div>
                {Object.entries(text.reasons).map(([reason, label]) => (
                    <button key={reason} type="button" className="soft" onClick={() => void send(reason)}>
                        {label}
                    </button>
                ))}
            </div>
        </details>
    );
}

/** A few words practised before, to ask again with this lesson. Without them the lesson still works. */
async function olderThan(lesson: Entry[]): Promise<Entry[]> {
    const ids = olderWords(
        saved(),
        lesson.map((word) => word.id),
    );
    if (ids.length === 0) return [];
    try {
        const response = await fetch(`/api/v1/words?ids=${ids.join(',')}`);
        const body = (await response.json()) as { results?: Entry[] };

        return body.results ?? [];
    } catch {
        return [];
    }
}

export default function List({ list, words }: Props) {
    // The older words of the round being practised; null while the list is shown.
    const [older, setOlder] = useState<Entry[] | null>(null);

    return (
        <section className="page community" lang="ms">
            <div className="dhead">
                <Link className="icon" href="/" aria-label={text.back}>
                    <Icon name="back" />
                </Link>
                <h1>{list.title}</h1>
            </div>
            <p className="intro">
                {text.listBy(list.owner)}
                {list.description && ` ${list.description}`}
            </p>

            {older ? (
                <Practice lesson={words} older={older} onClose={() => setOlder(null)} />
            ) : (
                <>
                    {words.length === 0 ? (
                        <p className="intro">{text.noWords}</p>
                    ) : (
                        <button
                            type="button"
                            className="send wide"
                            onClick={() => void olderThan(words).then(setOlder)}
                        >
                            {text.practise(words.length)}
                        </button>
                    )}
                    {words.map((entry) => (
                        <Link key={entry.id} className="card word-row" href={`/word/${entry.slug}`}>
                            <span lang="ar" dir="rtl">
                                {entry.arabic}
                            </span>
                            <small>{[entry.malay, entry.english].filter(Boolean).join(' · ')}</small>
                        </Link>
                    ))}
                </>
            )}
            <Report code={list.code} />
        </section>
    );
}

List.layout = withLayout;
