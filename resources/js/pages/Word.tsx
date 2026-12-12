import { Link } from '@inertiajs/react';
import { useEffect, useState } from 'react';

import AppPromo from '../components/AppPromo';
import { arabicOf } from '../components/EntryCard';
import Icon from '../components/Icon';
import { withLayout } from '../components/Layout';
import { copy, favorite, share, speak } from '../lib/actions';
import { NONE, read, useStored, write } from '../lib/storage';
import { type Entry } from '../lib/types';

function Meaning({ label, text, voice, english }: { label: string; text: string; voice: string; english?: boolean }) {
    return (
        <section className="card mean">
            <div className="mh">
                <span className="pill">{label}</span>
                <button className="icon" type="button" aria-label="Pronounce" onClick={() => speak(text, voice)}>
                    <Icon name="volume" />
                </button>
                <button className="icon" type="button" aria-label="Copy" onClick={() => copy(text)}>
                    <Icon name="copy" />
                </button>
            </div>
            <p className="t" lang={english ? 'en' : undefined} onClick={() => copy(text)}>
                {text}
            </p>
        </section>
    );
}

export default function Word({ entry }: { entry: Entry }) {
    const saved = useStored<number[]>('fav', NONE).includes(entry.id);
    const textScale = useStored<number>('textScale', 1);
    const [heartClicks, setHeartClicks] = useState(0);
    const [backUrl, setBackUrl] = useState('/');
    const meanings = [entry.malay, entry.english].filter(Boolean);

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

            <div className="hero-word" lang="ar" dir="rtl" title="Tap to copy" onClick={() => copy(arabicOf(entry))}>
                <div className="main">{entry.arabic}</div>
                {entry.form && <div className="sub">{entry.form}</div>}
            </div>

            <div className="round">
                <button
                    type="button"
                    className="well"
                    aria-label="Pronounce"
                    onClick={() => speak(entry.arabic, 'ar-SA')}
                >
                    <Icon name="volume" />
                </button>
                <button
                    key={heartClicks}
                    type="button"
                    className={`well ${heartClicks ? 'pop' : ''}`}
                    id="fav"
                    aria-pressed={saved}
                    aria-label={saved ? 'Remove from favorites' : 'Add to favorites'}
                    onClick={() => {
                        favorite(entry.id);
                        setHeartClicks(heartClicks + 1);
                    }}
                >
                    <Icon name={saved ? 'heartOn' : 'heart'} />
                </button>
            </div>

            {entry.malay && <Meaning label="Melayu" text={entry.malay} voice="ms-MY" />}
            {entry.english && <Meaning label="English" text={entry.english} voice="en-US" english />}

            <div className="pair">
                <button
                    type="button"
                    className="soft"
                    onClick={() => share(arabicOf(entry), meanings.join(' · '), location.href)}
                >
                    <Icon name="share" /> Share
                </button>
                <button type="button" className="soft" onClick={() => copy([arabicOf(entry), ...meanings].join('\n'))}>
                    <Icon name="copy" /> Copy
                </button>
            </div>

            <AppPromo place="word" />
        </article>
    );
}

Word.layout = withLayout;
