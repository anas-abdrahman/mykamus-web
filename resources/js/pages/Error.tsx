import { Link, router, usePage } from '@inertiajs/react';

import { withLayout } from '../components/Layout';

/** What each error says: a missing page, a page this account may not open, or something that broke. */
const messages: Record<number, { title: string; text: string }> = {
    404: { title: '404', text: 'This page or word could not be found.' },
    403: {
        title: 'Not allowed',
        text: 'This account may not open this page. If it is a page for staff, sign out and sign in as an admin.',
    },
};

export default function Error({ error }: { error: { status: number; message: string } }) {
    const message = messages[error.status] ?? { title: 'Something went wrong', text: 'Please try again in a moment.' };
    const { url } = usePage();
    const staffPageRefused = error.status === 403 && url.startsWith('/admin');

    return (
        <section className="welcome">
            <h1>{message.title}</h1>
            <p>{message.text}</p>
            <Link className="more" style={{ display: 'inline-block', padding: '13px 32px' }} href="/">
                Back to search
            </Link>
            {staffPageRefused && (
                <p>
                    <button type="button" className="more" onClick={() => router.post('/admin/logout')}>
                        Sign out and sign in as an admin
                    </button>
                </p>
            )}
        </section>
    );
}

Error.layout = withLayout;
