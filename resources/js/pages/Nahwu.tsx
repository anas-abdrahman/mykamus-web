import { Link } from '@inertiajs/react';

import Icon from '../components/Icon';
import { withLayout } from '../components/Layout';
import { type Sentence } from '../lib/grammar';

type Props = { level: number; first_level: number; last_level: number; sentences: Sentence[] };

export default function Nahwu({ level, first_level: firstLevel, last_level: lastLevel, sentences }: Props) {
    const levels = Array.from({ length: lastLevel - firstLevel + 1 }, (_, index) => firstLevel + index);

    return (
        <section className="page nahwu">
            <div className="dhead">
                <Link className="icon" href="/" aria-label="Back">
                    <Icon name="back" />
                </Link>
                <h1>Nahwu</h1>
            </div>

            <nav className="nahwu-levels" aria-label="Levels">
                {levels.map((each) => (
                    <Link
                        key={each}
                        href={`/nahwu?level=${each}`}
                        className="chip"
                        aria-current={each === level ? 'page' : undefined}
                    >
                        Level {each}
                    </Link>
                ))}
            </nav>

            {sentences.length === 0 ? (
                <p className="count" style={{ textAlign: 'center' }}>
                    No sentences at this level yet. Teachers are checking them.
                </p>
            ) : (
                <div className="list">
                    {sentences.map((sentence) => (
                        <Link key={sentence.id} href={`/nahwu/${sentence.id}`} className="card nahwu-row">
                            <span lang="ar" dir="rtl">
                                {sentence.text}
                            </span>
                            <small>{sentence.translation_ms}</small>
                        </Link>
                    ))}
                </div>
            )}
        </section>
    );
}

Nahwu.layout = withLayout;
