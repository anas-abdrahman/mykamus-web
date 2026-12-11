import { Link } from '@inertiajs/react';

import { withLayout } from '../components/Layout';

export default function Error({ error }: { error: { status: number; message: string } }) {
    const missing = error.status === 404;

    return (
        <section className="welcome">
            <h1>{missing ? '404' : 'Something went wrong'}</h1>
            <p>{missing ? 'This page or word could not be found.' : 'Please try again in a moment.'}</p>
            <Link className="more" style={{ display: 'inline-block', padding: '13px 32px' }} href="/">
                Back to search
            </Link>
        </section>
    );
}

Error.layout = withLayout;
