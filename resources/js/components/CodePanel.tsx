import { useEffect, useState } from 'react';

import CodeBlock from './CodeBlock';
import { type Result } from './TryIt';

export const snippetLanguages = ['cURL', 'JavaScript', 'Python', 'Kotlin'] as const;
export type SnippetLanguage = (typeof snippetLanguages)[number];

export function snippetsFor(baseUrl: string, url: string): Record<SnippetLanguage, string> {
    const full = `${baseUrl}${url}`;

    return {
        cURL: `curl "${full}"`,
        JavaScript: `const response = await fetch("${full}");\nconst data = await response.json();\n\nconsole.log(data);`,
        Python: `import requests\n\ndata = requests.get("${full}").json()\n\nprint(data)`,
        Kotlin: `val request = Request.Builder()\n    .url("${full}")\n    .build()\n\nval json = OkHttpClient().newCall(request).execute().use { it.body!!.string() }`,
    };
}

type Props = { baseUrl: string; url: string; example: string; live: Result | null };

/** The sticky panel beside an endpoint: ready-to-paste code for the request, and the response (example, then the real one). */
export default function CodePanel({ baseUrl, url, example, live }: Props) {
    const [language, setLanguage] = useState<SnippetLanguage>('cURL');
    const [view, setView] = useState<'example' | 'live'>('example');
    const code = snippetsFor(baseUrl, url);

    useEffect(() => {
        if (live) setView('live');
    }, [live]);

    return (
        <div className="panel">
            <div className="panel-tabs" role="tablist">
                {snippetLanguages.map((name) => (
                    <button
                        key={name}
                        type="button"
                        className={language === name ? 'on' : ''}
                        onClick={() => setLanguage(name)}
                    >
                        {name}
                    </button>
                ))}
            </div>
            <CodeBlock code={code[language]} label="Request" />

            <div className="panel-tabs response-tabs" role="tablist">
                <button type="button" className={view === 'example' ? 'on' : ''} onClick={() => setView('example')}>
                    Example response
                </button>
                <button
                    type="button"
                    className={view === 'live' ? 'on' : ''}
                    disabled={!live}
                    onClick={() => setView('live')}
                >
                    Live response
                </button>
                {view === 'live' && live && (
                    <span className="status-chip">
                        <b className={live.status >= 200 && live.status < 300 ? 'ok' : 'bad'}>
                            {live.status || 'Error'}
                        </b>
                        {live.milliseconds} ms
                        {live.remaining && ` · ${live.remaining} left`}
                    </span>
                )}
            </div>
            <CodeBlock
                code={view === 'live' && live ? live.body : example}
                json
                label={view === 'live' ? 'Live' : '200 OK'}
            />
        </div>
    );
}
