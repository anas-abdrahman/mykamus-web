import { type ReactNode } from 'react';

import { copy } from '../lib/actions';
import Icon from './Icon';

const TOKEN = /("(?:\\.|[^"\\])*")(\s*:)?|\b(true|false|null)\b|-?\d+(?:\.\d+)?(?:[eE][+-]?\d+)?/g;

/** Colours pretty-printed JSON: keys, strings, numbers and keywords. */
export function highlightJson(text: string): ReactNode[] {
    const parts: ReactNode[] = [];
    let last = 0;

    for (const match of text.matchAll(TOKEN)) {
        const start = match.index ?? 0;
        if (start > last) parts.push(text.slice(last, start));

        const kind = match[1] ? (match[2] ? 'key' : 'str') : match[3] ? 'kw' : 'num';
        parts.push(
            <span key={start} className={`tk-${kind}`}>
                {match[1] && match[2] ? match[1] : match[0]}
            </span>,
        );
        if (match[1] && match[2]) parts.push(match[2]);

        last = start + match[0].length;
    }

    parts.push(text.slice(last));

    return parts;
}

export default function CodeBlock({ code, json = false, label }: { code: string; json?: boolean; label?: string }) {
    return (
        <div className="code">
            <div className="code-bar">
                <span>{label}</span>
                <button type="button" onClick={() => copy(code)} aria-label="Copy code">
                    <Icon name="copy" /> Copy
                </button>
            </div>
            <pre dir="ltr">
                <code>{json ? highlightJson(code) : code}</code>
            </pre>
        </div>
    );
}
