import { Link, router, usePage } from '@inertiajs/react';

import Icon from './Icon';

export type Me = { name: string; staff: boolean; member: boolean; accepted: boolean };

/** The top of every community page: where you are, who you are, and what just happened. */
export default function CommunityHead({ title, back = '/' }: { title: string; back?: string }) {
    const props = usePage().props as { me?: Me; status?: string | null; errors?: Record<string, string> };
    const problems = [...new Set(Object.values(props.errors ?? {}))];

    return (
        <>
            <div className="dhead">
                <Link className="icon" href={back} aria-label="Back">
                    <Icon name="back" />
                </Link>
                <h1>{title}</h1>
            </div>
            <p className="who">
                {props.me ? (
                    <>
                        Signed in as <b>{props.me.name}</b>
                        <button type="button" onClick={() => router.post('/community/logout')}>
                            Sign out
                        </button>
                        {props.me.member && (
                            <button
                                type="button"
                                onClick={() => {
                                    if (confirm('Delete your account? This cannot be undone.'))
                                        router.post('/community/account/delete');
                                }}
                            >
                                Delete account
                            </button>
                        )}
                    </>
                ) : (
                    <Link href="/community/login">Sign in</Link>
                )}
            </p>
            {props.me && !props.me.accepted && (
                <div className="card community-form">
                    <p>
                        To suggest or vote, please read and agree to the{' '}
                        <Link href="/community/terms">terms of use</Link>.
                    </p>
                    <button type="button" className="send" onClick={() => router.post('/community/terms')}>
                        I agree
                    </button>
                </div>
            )}
            {props.status && (
                <p className="notice" role="status">
                    {props.status}
                </p>
            )}
            {problems.length > 0 && (
                <p className="notice problem" role="alert">
                    {problems.join(' ')}
                </p>
            )}
        </>
    );
}
