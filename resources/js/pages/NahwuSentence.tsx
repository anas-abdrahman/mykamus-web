import { Link } from '@inertiajs/react';
import { useState } from 'react';

import Icon from '../components/Icon';
import { withLayout } from '../components/Layout';
import { type Option, type Sentence, type SentenceWord } from '../lib/grammar';

type Names = {
    word_type: Option;
    role: Option;
    state: Option;
    sign: Option;
    sign_kind: Option;
    reason: string;
};

type Word = SentenceWord & { names: Names };

type Props = { sentence: Sentence; words: Word[] };

/** The i'rab of the word a learner chose: its names in Malay and Arabic, why, and the full i'rab text. */
function IrabCard({ word }: { word: Word }) {
    const { names } = word;
    const facts = [
        { label: 'Word type', name: names.word_type },
        { label: 'Role', name: names.role },
        { label: 'Case', name: names.state },
        { label: 'Sign', name: names.sign },
        { label: 'Sign shown', name: names.sign_kind },
    ].filter((fact) => fact.name.malay);

    return (
        <article className="card nahwu-card" aria-live="polite">
            <h2 lang="ar" dir="rtl" data-role={word.role}>
                {word.text}
            </h2>
            <dl>
                {facts.map((fact) => (
                    <div key={fact.label}>
                        <dt>{fact.label}</dt>
                        <dd>
                            {fact.name.malay} <span lang="ar">{fact.name.arabic}</span>
                        </dd>
                    </div>
                ))}
            </dl>
            {names.reason && <p>{names.reason}.</p>}
            {word.irab_text && (
                <p className="nahwu-irab" lang="ar" dir="rtl">
                    {word.irab_text}
                </p>
            )}
            <Link href={`/?query=${encodeURIComponent(word.text)}`} className="nahwu-lookup">
                Look up in the dictionary <Icon name="next" />
            </Link>
        </article>
    );
}

export default function NahwuSentence({ sentence, words }: Props) {
    const [chosen, setChosen] = useState(0);

    return (
        <section className="page nahwu">
            <div className="dhead">
                <Link className="icon" href={`/nahwu?level=${sentence.level}`} aria-label="Back">
                    <Icon name="back" />
                </Link>
                <h1>Level {sentence.level}</h1>
            </div>

            <p className="nahwu-sentence" lang="ar" dir="rtl">
                {words.map((word, index) => (
                    <button
                        key={word.position}
                        type="button"
                        data-role={word.role}
                        aria-pressed={index === chosen}
                        onClick={() => setChosen(index)}
                    >
                        {word.text}
                    </button>
                ))}
            </p>
            <p className="nahwu-translation">{sentence.translation_ms}</p>
            {sentence.translation_en && <p className="nahwu-translation">{sentence.translation_en}</p>}

            {words[chosen] && <IrabCard word={words[chosen]} />}
        </section>
    );
}

NahwuSentence.layout = withLayout;
