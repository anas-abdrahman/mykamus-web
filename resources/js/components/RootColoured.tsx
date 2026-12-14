import { Fragment } from 'react';

import { JOINER, joinsNext, rootRuns } from '../lib/rootLetters';

const titles = {
    root: 'Root letter',
    added: 'Added letter',
    changed: 'Root letter that changed (weak letter)',
};

/** One word with its root letters in red and its added letters in green; one not of the root is shown plain. */
function Word({ word, root }: { word: string; root: string }) {
    const runs = rootRuns(word, root);
    if (!runs) return <>{word}</>;

    return (
        <>
            {runs.map((run, index) => {
                // A zero-width joiner on both sides of a change of colour keeps the letters joined.
                const joined = index > 0 && joinsNext(runs[index - 1].text);
                const joinsAfter = index < runs.length - 1 && joinsNext(run.text);
                return (
                    <span key={index} className={`letter-${run.kind}`} title={titles[run.kind]}>
                        {joined && JOINER}
                        {run.text}
                        {joinsAfter && JOINER}
                    </span>
                );
            })}
        </>
    );
}

/** Text whose words of the root are coloured letter by letter (لَا تَكْتُبْ colours تَكْتُبْ only). */
export default function RootColoured({ text, root }: { text: string; root?: string }) {
    if (!root || !text) return <>{text}</>;
    const words = text.split(/(\s+)/);

    return (
        <>
            {words.map((word, index) =>
                /^\s*$/.test(word) ? (
                    <Fragment key={index}>{word}</Fragment>
                ) : (
                    <Word key={index} word={word} root={root} />
                ),
            )}
        </>
    );
}

/** The key to the colours. */
export function LetterKey() {
    return (
        <p className="letter-key">
            <span className="letter-root">Red</span>: root letters · <span className="letter-added">Green</span>: added
            letters · <span className="letter-changed">Underlined</span>: a root letter that changed
        </p>
    );
}
