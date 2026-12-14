import { Link } from '@inertiajs/react';
import { useState } from 'react';

import { type Entry } from '../lib/types';
import RootColoured, { LetterKey } from './RootColoured';

export type Family = { root: string; members: { label: string; mizan?: string; word: Entry }[]; total: number };

/** Members shown before "See all". */
const FIRST = 8;

type Member = Family['members'][number];

function Row({ member, current, root }: { member: Member; current: boolean; root: string }) {
    // A heard pattern says "pattern X, possibly …": the kind is a guess, so it is shown apart from the mizan.
    const guess = member.label.includes('possibly');
    const kind = guess ? member.label.replace(/^pattern [^,]+, /, '') : member.label.replace(/^verb, /, '');

    return (
        <li aria-current={current || undefined}>
            <Link href={`/word/${member.word.slug}`}>
                <span className="family-word" lang="ar" dir="rtl">
                    <RootColoured text={member.word.arabic} root={root} />
                </span>
                <span className="family-meaning">{member.word.malay}</span>
                <span className="family-tags">
                    {member.mizan && (
                        <span className="family-mizan" lang="ar" dir="rtl">
                            {member.mizan}
                        </span>
                    )}
                    <span className={guess ? 'family-kind guess' : 'family-kind'}>{kind}</span>
                </span>
            </Link>
        </li>
    );
}

/** The dictionary words of one root: its verbs, then the nouns made from them. */
export default function RootFamily({ family, current }: { family: Family; current: number }) {
    const [all, setAll] = useState(false);
    const verbs = family.members.filter((member) => member.label.startsWith('verb'));
    const nouns = family.members.filter((member) => !member.label.startsWith('verb'));
    const shownNouns = all ? nouns : nouns.slice(0, FIRST);

    return (
        <section className="card family" lang="en">
            <h2>
                Word family of the root <span lang="ar">{family.root}</span>
            </h2>
            {verbs.length > 0 && (
                <>
                    <h3>Verbs</h3>
                    <ul>
                        {verbs.map((member) => (
                            <Row
                                key={member.word.id}
                                member={member}
                                current={member.word.id === current}
                                root={family.root}
                            />
                        ))}
                    </ul>
                </>
            )}
            {nouns.length > 0 && (
                <>
                    <h3>Nouns</h3>
                    <ul>
                        {shownNouns.map((member) => (
                            <Row
                                key={member.word.id}
                                member={member}
                                current={member.word.id === current}
                                root={family.root}
                            />
                        ))}
                    </ul>
                    {nouns.length > FIRST && (
                        <button type="button" className="family-more" onClick={() => setAll(!all)}>
                            {all ? 'Show fewer' : `See all (${nouns.length})`}
                        </button>
                    )}
                </>
            )}
            <LetterKey />
            <p className="tasrif-hint">
                A kind marked &ldquo;possibly&rdquo; is read from the pattern: the pattern is certain, the kind is not.
            </p>
            <p className="tasrif-unchecked">Read by the rules of sarf. Not yet checked by a teacher.</p>
        </section>
    );
}
