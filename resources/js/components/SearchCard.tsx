import { router } from '@inertiajs/react';
import { type FormEvent, type KeyboardEvent, useEffect, useRef, useState } from 'react';

import { NONE, read, write } from '../lib/storage';
import { toast } from '../lib/toast';
import { ARABIC, type Lang } from '../lib/types';
import Icon from './Icon';

const placeholders: Record<Lang, string> = {
    ar: 'أدخل الكلمة للبحث',
    ms: 'Masukkan perkataan',
    en: 'Insert Word to search',
};

const languageTabs: [Lang, string][] = [
    ['ar', 'Arabic'],
    ['ms', 'Malay'],
    ['en', 'English'],
];

const speechLanguages: Record<Lang, string> = { ar: 'ar-SA', ms: 'ms-MY', en: 'en-US' };

type TextPerLanguage = Partial<Record<Lang, string>>;

// each language tab remembers its own text for the session
function rememberText(language: Lang, text: string) {
    const saved = JSON.parse(sessionStorage.getItem('tabText') ?? '{}') as TextPerLanguage;
    saved[language] = text;
    sessionStorage.setItem('tabText', JSON.stringify(saved));
}

function recallText(language: Lang): string {
    const saved = JSON.parse(sessionStorage.getItem('tabText') ?? '{}') as TextPerLanguage;

    return saved[language] ?? '';
}

type SpeechRecognizer = {
    lang: string;
    interimResults: boolean;
    onresult: ((event: { results: { 0: { 0: { transcript: string } } } }) => void) | null;
    onerror: (() => void) | null;
    start: () => void;
};

function speechRecognizerClass(): (new () => SpeechRecognizer) | null {
    const browser = window as unknown as Record<string, new () => SpeechRecognizer>;

    return browser.SpeechRecognition ?? browser.webkitSpeechRecognition ?? null;
}

export default function SearchCard({ query, language }: { query: string; language: Lang }) {
    const [text, setText] = useState(query);
    const [selectedLanguage, setSelectedLanguage] = useState<Lang>(language);
    const [suggestions, setSuggestions] = useState<string[]>([]);
    const [highlighted, setHighlighted] = useState(-1);
    const [canUseVoice, setCanUseVoice] = useState(false);
    const formRef = useRef<HTMLFormElement>(null);
    const suggestionTimer = useRef<ReturnType<typeof setTimeout>>(undefined);
    const latestText = useRef(query);

    useEffect(() => {
        setText(query);
        setSelectedLanguage(language);
        setSuggestions([]);
        latestText.current = query;
        if (query) rememberText(language, query);
    }, [query, language]);

    useEffect(() => setCanUseVoice(speechRecognizerClass() !== null), []);

    useEffect(() => {
        const closeSuggestions = (event: MouseEvent) => {
            if (!formRef.current?.contains(event.target as Node)) setSuggestions([]);
        };

        document.addEventListener('click', closeSuggestions);

        return () => document.removeEventListener('click', closeSuggestions);
    }, []);

    function search(searchText: string, searchLanguage: Lang) {
        const word = searchText.trim();
        if (!word) return;

        const history = read<{ query: string; language: Lang }[]>('history', NONE).filter(
            (item) => item.query !== word,
        );
        write('history', [{ query: word, language: searchLanguage }, ...history].slice(0, 30));

        setSuggestions([]);
        // preserveState keeps the card on screen; without it the page is rebuilt and the card blinks.
        router.get('/', { query: word, language: searchLanguage }, { preserveState: true });
    }

    function changeText(newText: string) {
        const newLanguage = ARABIC.test(newText) ? 'ar' : selectedLanguage;

        setText(newText);
        setSelectedLanguage(newLanguage);
        setHighlighted(-1);
        latestText.current = newText;
        rememberText(newLanguage, newText);
        clearTimeout(suggestionTimer.current);

        suggestionTimer.current = setTimeout(() => {
            const word = newText.trim();
            if (word.length < 2) return setSuggestions([]);

            void fetch(`/api/v1/suggest?query=${encodeURIComponent(word)}&language=${newLanguage}`)
                .then((response) => response.json() as Promise<{ suggestions: string[] }>)
                .then((body) => {
                    if (latestText.current.trim() === word) setSuggestions(body.suggestions);
                });
        }, 120);
    }

    function changeLanguage(newLanguage: Lang) {
        rememberText(selectedLanguage, text.trim());
        setSelectedLanguage(newLanguage);
        setSuggestions([]);

        const rememberedText = recallText(newLanguage);

        if (rememberedText) {
            router.get('/', { query: rememberedText, language: newLanguage }, { preserveState: true });
        } else if (query) {
            router.get('/', { language: newLanguage }, { preserveState: true });
        } else {
            setText('');
            document.getElementById('query')?.focus();
        }
    }

    function onKeyDown(event: KeyboardEvent<HTMLInputElement>) {
        if (event.key === 'Escape') {
            if (suggestions.length) {
                setSuggestions([]);
            } else if (text) {
                setText('');
                rememberText(selectedLanguage, '');
            } else {
                (event.target as HTMLInputElement).blur();
            }
            return;
        }

        if ((event.key === 'ArrowDown' || event.key === 'ArrowUp') && suggestions.length) {
            event.preventDefault();
            const direction = event.key === 'ArrowDown' ? 1 : -1;
            const nextIndex = (highlighted + direction + suggestions.length) % suggestions.length;
            setHighlighted(nextIndex);
            setText(suggestions[nextIndex]);
        }
    }

    function startVoiceSearch() {
        const SpeechRecognizerClass = speechRecognizerClass();
        if (!SpeechRecognizerClass) return;

        const recognizer = new SpeechRecognizerClass();
        recognizer.lang = speechLanguages[selectedLanguage];
        recognizer.interimResults = false;
        recognizer.onresult = (event) => search(event.results[0][0].transcript, selectedLanguage);
        recognizer.onerror = () => toast('Voice search is not available');
        recognizer.start();
        toast('Listening…');
    }

    function onSubmit(event: FormEvent) {
        event.preventDefault();
        search(text, selectedLanguage);
    }

    return (
        <form className="searchcard" role="search" autoComplete="off" onSubmit={onSubmit} ref={formRef}>
            <div className="field">
                <Icon name="search" className="lead" />
                <input
                    id="query"
                    name="query"
                    type="search"
                    value={text}
                    placeholder={placeholders[selectedLanguage]}
                    enterKeyHint="search"
                    autoFocus
                    onChange={(event) => changeText(event.target.value)}
                    onKeyDown={onKeyDown}
                />
                {text && (
                    <button
                        type="button"
                        className="icon"
                        aria-label="Clear search"
                        onClick={() => {
                            setText('');
                            rememberText(selectedLanguage, '');
                            setSuggestions([]);
                            document.getElementById('query')?.focus();
                        }}
                    >
                        <Icon name="close" />
                    </button>
                )}
                {canUseVoice && (
                    <button type="button" className="icon accent" aria-label="Voice search" onClick={startVoiceSearch}>
                        <Icon name="mic" />
                    </button>
                )}
                {suggestions.length > 0 && (
                    <ul id="suggest">
                        {suggestions.map((word, index) => (
                            <li
                                key={word}
                                className={index === highlighted ? 'on' : ''}
                                onMouseDown={(event) => {
                                    event.preventDefault();
                                    setText(word);
                                    search(word, selectedLanguage);
                                }}
                            >
                                {word}
                            </li>
                        ))}
                    </ul>
                )}
            </div>
            <div className="seg" role="tablist">
                {languageTabs.map(([code, label]) => (
                    <label key={code}>
                        <input
                            type="radio"
                            name="language"
                            value={code}
                            checked={selectedLanguage === code}
                            onChange={() => changeLanguage(code)}
                        />
                        <span>{label}</span>
                    </label>
                ))}
            </div>
        </form>
    );
}
