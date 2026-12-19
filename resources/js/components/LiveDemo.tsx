import { useEffect, useState } from 'react';

import CodeBlock from './CodeBlock';
import { type Lang } from '../lib/types';

const choices: [Lang, string, string][] = [
    ['ms', 'Malay', 'kitab'],
    ['en', 'English', 'book'],
    ['ar', 'Arabic', 'كتاب'],
];

/** Type a word, see the API's real answer: the first thing a developer should feel. */
export default function LiveDemo({ baseUrl }: { baseUrl: string }) {
    const [language, setLanguage] = useState<Lang>('ms');
    const [query, setQuery] = useState('kitab');
    const [body, setBody] = useState('');
    const url = `/api/v1/search?query=${encodeURIComponent(query.trim())}&language=${language}&limit=2`;

    useEffect(() => {
        if (!query.trim()) {
            setBody('{ "message": "Type a word above." }');
            return;
        }

        const timer = setTimeout(() => {
            void fetch(url)
                .then((response) => response.json() as Promise<unknown>)
                .then((data) => setBody(JSON.stringify(data, null, 2)))
                .catch(() => setBody('{ "message": "The request could not be sent." }'));
        }, 200);

        return () => clearTimeout(timer);
    }, [url, query]);

    return (
        <div className="demo">
            <div className="demo-bar">
                <span className="live-dot" /> Live demo
                <div className="demo-langs">
                    {choices.map(([code, label, sample]) => (
                        <button
                            key={code}
                            type="button"
                            className={language === code ? 'on' : ''}
                            onClick={() => {
                                setLanguage(code);
                                setQuery(sample);
                            }}
                        >
                            {label}
                        </button>
                    ))}
                </div>
            </div>
            <div className="demo-input">
                <span dir="ltr">GET {baseUrl}/api/v1/search?query=</span>
                <input
                    value={query}
                    onChange={(event) => setQuery(event.target.value)}
                    aria-label="Word to search"
                    spellCheck={false}
                />
            </div>
            <CodeBlock code={body} json label="Response" />
        </div>
    );
}
