import { Link, router, usePage } from '@inertiajs/react';

import CommunityHead, { type Me } from '../../components/CommunityHead';
import { withLayout } from '../../components/Layout';
import { wordTypes } from '../../lib/types';

type Content = {
    arabic: string;
    malay: string;
    english: string;
    word_type: string;
    root: string;
    plural: string;
};

type Suggestion = {
    id: number;
    entry_id: number;
    slug: string;
    author: string;
    content: Content;
    previous: Content;
    note: string;
    status: string;
    score: number;
    my_vote: number;
    mine: boolean;
    locked: boolean;
    hidden: boolean;
    reports: string;
};

type Props = {
    items: Suggestion[];
    tab: string;
    page: number;
    more: boolean;
    supported: number;
    disputed: number;
    blocked: { handle: string }[];
};

const reasons = [
    ['spam', 'Spam or advertising'],
    ['abuse', 'Rude or abusive'],
    ['wrong', 'Deliberately wrong'],
    ['copyright', 'Copied from a protected work'],
    ['other', 'Something else'],
];

const fields: [keyof Content, string][] = [
    ['arabic', 'Arabic'],
    ['malay', 'Malay'],
    ['english', 'English'],
    ['word_type', 'Type'],
    ['root', 'Root'],
    ['plural', 'Plural'],
];

const tabs = [
    ['pending', 'Waiting'],
    ['approved', 'Approved'],
    ['rejected', 'Rejected'],
];

function send(url: string, data: Record<string, boolean | string> = {}) {
    router.post(url, data, { preserveScroll: true });
}

type Flags = { supported: number; disputed: number };

/** What the votes say, to help an admin choose what to check first. */
const flag = (score: number, { supported, disputed }: Flags) =>
    score >= supported ? ' · Widely supported' : score <= disputed ? ' · Disputed' : '';

function Item({ item, flags, me }: { item: Suggestion; flags: Flags; me?: Me }) {
    const changed = fields.filter(([key]) => item.content[key] !== item.previous[key]);
    const shown = (key: keyof Content, value: string) =>
        value === '' ? '(empty)' : key === 'word_type' ? (wordTypes[value] ?? value) : value;

    return (
        <article className="card suggestion">
            <header>
                <Link lang="ar" dir="rtl" href={item.slug ? `/word/${item.slug}` : '/community'}>
                    {item.previous.arabic}
                </Link>
                <span>by {item.author}</span>
            </header>
            <dl>
                {changed.map(([key, name]) => (
                    <div key={key}>
                        <dt>{name}</dt>
                        <dd>
                            <del dir="auto">{shown(key, item.previous[key])}</del>
                            <ins dir="auto">{shown(key, item.content[key])}</ins>
                        </dd>
                    </div>
                ))}
            </dl>
            {item.note && <p className="why">“{item.note}”</p>}
            {item.reports && (
                <p className="notice problem">
                    Reported: {item.reports}
                    {item.hidden && ' (hidden from others)'}
                </p>
            )}
            <footer>
                {item.status === 'pending' && (
                    <span className="score">
                        Votes: {item.score}
                        {flag(item.score, flags)}
                    </span>
                )}
                {item.status === 'pending' && me && !item.mine && !item.locked && (
                    <>
                        <button
                            type="button"
                            aria-pressed={item.my_vote === 1}
                            onClick={() => send(`/community/suggestions/${item.id}/vote`, { agree: true })}
                        >
                            Agree
                        </button>
                        <button
                            type="button"
                            aria-pressed={item.my_vote === -1}
                            onClick={() => send(`/community/suggestions/${item.id}/vote`, { agree: false })}
                        >
                            Disagree
                        </button>
                    </>
                )}
                {item.mine && <span>Your suggestion</span>}
                {me?.staff && (
                    <span className="moderate">
                        {item.status === 'pending' && (
                            <>
                                <button type="button" onClick={() => send(`/community/suggestions/${item.id}/approve`)}>
                                    Approve
                                </button>
                                <button type="button" onClick={() => send(`/community/suggestions/${item.id}/reject`)}>
                                    Reject
                                </button>
                            </>
                        )}
                        {item.reports && (
                            <button type="button" onClick={() => send(`/community/suggestions/${item.id}/dismiss`)}>
                                Keep
                            </button>
                        )}
                        <button type="button" onClick={() => send(`/community/suggestions/${item.id}/remove`)}>
                            Remove
                        </button>
                        {item.author !== 'admin' && !item.mine && (
                            <button
                                type="button"
                                onClick={() => {
                                    if (confirm(`Stop ${item.author} from writing for 30 days?`))
                                        send('/community/suspend', { handle: item.author });
                                }}
                            >
                                Suspend author
                            </button>
                        )}
                        {item.status === 'approved' && (
                            <button type="button" onClick={() => send(`/community/suggestions/${item.id}/undo`)}>
                                Undo
                            </button>
                        )}
                        <button
                            type="button"
                            onClick={() => send(`/community/words/${item.entry_id}/lock`, { locked: !item.locked })}
                        >
                            {item.locked ? 'Unlock word' : 'Lock word'}
                        </button>
                    </span>
                )}
            </footer>
            {me?.member && !item.mine && (
                <details className="safety">
                    <summary>Report or block</summary>
                    <div>
                        {reasons.map(([reason, label]) => (
                            <button
                                key={reason}
                                type="button"
                                onClick={() => send(`/community/suggestions/${item.id}/report`, { reason })}
                            >
                                {label}
                            </button>
                        ))}
                        <button
                            type="button"
                            onClick={() => {
                                if (confirm(`Hide everything ${item.author} writes?`))
                                    send(`/community/suggestions/${item.id}/block`);
                            }}
                        >
                            Block {item.author}
                        </button>
                    </div>
                </details>
            )}
        </article>
    );
}

export default function Index({ items, tab, page, more, supported, disputed, blocked }: Props) {
    const { me } = usePage().props as { me?: Me };

    return (
        <section className="page community">
            <CommunityHead title="Community" />
            <p className="intro">
                Anyone can suggest a correction from a word’s page. Votes help an admin choose what to check first; only
                an admin changes the dictionary.
            </p>
            <p className="intro">
                <Link href="/community/lists">Make a word list and share it</Link>.
            </p>
            <nav className="tabs">
                {[...tabs, ...(me?.staff ? [['reported', 'Reported']] : [])].map(([value, label]) => (
                    <Link
                        key={value}
                        href={`/community?status=${value}`}
                        aria-current={tab === value ? 'page' : undefined}
                    >
                        {label}
                    </Link>
                ))}
            </nav>
            {items.length === 0 && <p className="intro">Nothing here yet.</p>}
            {items.map((item) => (
                <Item key={item.id} item={item} flags={{ supported, disputed }} me={me} />
            ))}
            {blocked.length > 0 && (
                <div className="intro blocked">
                    Blocked:{' '}
                    {blocked.map(({ handle }) => (
                        <button key={handle} type="button" onClick={() => send('/community/unblock', { handle })}>
                            {handle} (unblock)
                        </button>
                    ))}
                </div>
            )}
            <p className="intro">
                <Link href="/community/terms">Terms of use</Link>
            </p>
            {(page > 1 || more) && (
                <nav className="tabs">
                    {page > 1 && <Link href={`/community?status=${tab}&page=${page - 1}`}>Newer</Link>}
                    {more && <Link href={`/community?status=${tab}&page=${page + 1}`}>Older</Link>}
                </nav>
            )}
        </section>
    );
}

Index.layout = withLayout;
