import { Link } from '@inertiajs/react';
import { useState } from 'react';

import { type Entry } from '../lib/types';
import RootColoured, { LetterKey } from './RootColoured';

export type Family = { root: string; members: { label: string; mizan?: string; word: Entry }[]; total: number };

/** Members shown before "Lihat semua". */
const FIRST = 8;

type Member = Family['members'][number];

function Row({ member, current, root }: { member: Member; current: boolean; root: string }) {
    // A heard pattern says "wazan X, boleh jadi …": the kind is a guess, so it is shown apart from the mizan.
    const guess = member.label.includes('boleh jadi');
    const kind = guess ? member.label.replace(/^wazan [^,]+, /, '') : member.label.replace(/^kata kerja /, '');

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
    const verbs = family.members.filter((member) => member.label.startsWith('kata kerja'));
    const nouns = family.members.filter((member) => !member.label.startsWith('kata kerja'));
    const shownNouns = all ? nouns : nouns.slice(0, FIRST);

    return (
        <section className="card family" lang="ms">
            <h2>
                Keluarga akar <span lang="ar">{family.root}</span>
            </h2>
            {verbs.length > 0 && (
                <>
                    <h3>Kata kerja</h3>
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
                    <h3>Kata nama</h3>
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
                            {all ? 'Tunjuk sedikit' : `Lihat semua (${nouns.length})`}
                        </button>
                    )}
                </>
            )}
            <LetterKey />
            <p className="tasrif-hint">
                Jenis bertanda &ldquo;boleh jadi&rdquo; diteka daripada wazan; wazannya pasti, jenisnya belum.
            </p>
            <p className="tasrif-unchecked">Dibaca mengikut kaedah sarf. Belum disemak oleh guru.</p>
        </section>
    );
}
