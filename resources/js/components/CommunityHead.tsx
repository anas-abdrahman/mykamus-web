import { Link, router, usePage } from '@inertiajs/react';

import { useText } from '../lib/text';
import Icon from './Icon';

export type Me = { name: string; staff: boolean; member: boolean; accepted: boolean };

/** The top of every account page: where you are, who you are, and what just happened. */
export default function CommunityHead({ title, back = '/' }: { title: string; back?: string }) {
    const props = usePage().props as { me?: Me; status?: string | null; errors?: Record<string, string> };
    const { text, locale } = useText();
    const said = (message: string) => text.server[message] ?? message;
    const problems = [...new Set(Object.values(props.errors ?? {}).map(said))];

    return (
        <>
            <div className="dhead" lang={locale}>
                <Link className="icon" href={back} aria-label={text.back}>
                    <Icon name="back" />
                </Link>
                <h1>{title}</h1>
            </div>
            <p className="who">
                {props.me ? (
                    <>
                        {text.signedInAs} <b>{props.me.name}</b>
                        <button type="button" onClick={() => router.post('/community/logout')}>
                            {text.signOut}
                        </button>
                        {props.me.member && (
                            <button
                                type="button"
                                onClick={() => {
                                    if (confirm(text.deleteAccountAsk)) router.post('/community/account/delete');
                                }}
                            >
                                {text.deleteAccount}
                            </button>
                        )}
                    </>
                ) : (
                    <Link href="/community/login">{text.signIn}</Link>
                )}
            </p>
            {props.me && !props.me.accepted && (
                <div className="card community-form">
                    <p>
                        {text.agreeBefore} <Link href="/community/terms">{text.terms}</Link>.
                    </p>
                    <button type="button" className="send" onClick={() => router.post('/community/terms')}>
                        {text.agree}
                    </button>
                </div>
            )}
            {props.status && (
                <p className="notice" role="status">
                    {said(props.status)}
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
