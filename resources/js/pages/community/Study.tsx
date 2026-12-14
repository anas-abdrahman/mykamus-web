import { router } from '@inertiajs/react';
import { useState } from 'react';

import CommunityHead from '../../components/CommunityHead';
import { withLayout } from '../../components/Layout';
import { read, write } from '../../lib/storage';
import { STUDY_KEY, type Records } from '../../lib/study';

type Props = { records: Records };

/**
 * Where a signed-in learner chooses to keep their practice in their account. Practice stays in the browser as before;
 * syncing sends it here and takes back what is kept, the later answer winning, so another browser can carry on.
 */
export default function Study({ records }: Props) {
    const [here, setHere] = useState(() => Object.keys(read<Records>(STUDY_KEY, {})).length);
    const [state, setState] = useState<'idle' | 'busy' | 'done' | 'failed'>('idle');
    const kept = Object.keys(records).length;

    function sync() {
        setState('busy');
        router.post(
            '/community/study',
            { records: JSON.stringify(read<Records>(STUDY_KEY, {})) },
            {
                preserveScroll: true,
                onSuccess: (page) => {
                    const merged = (page.props as unknown as Props).records;
                    write(STUDY_KEY, merged);
                    setHere(Object.keys(merged).length);
                    setState('done');
                },
                onError: () => setState('failed'),
            },
        );
    }

    return (
        <section className="page community" lang="en">
            <CommunityHead title="Keep your progress" back="/community/lists" />
            <p className="intro">
                Your practice is kept in this browser. To carry on from another phone or computer, sync it with your
                account here, then open this page on the other device and sync once more.
            </p>
            <div className="card">
                <p>
                    In this browser: <b>{here}</b> records
                    <br />
                    In your account: <b>{kept}</b> records
                </p>
                <button type="button" className="send" disabled={state === 'busy'} onClick={sync}>
                    {state === 'busy' ? 'Syncing…' : 'Sync now'}
                </button>
                <p role="status">
                    {state === 'done' && 'Done. This browser and your account now match.'}
                    {state === 'failed' && 'Could not sync. Please try again shortly.'}
                </p>
            </div>
            <p className="intro">
                When a word was answered in two places, the latest answer is kept. We keep only the progress you sync,
                and it is deleted together with your account.
            </p>
        </section>
    );
}

Study.layout = withLayout;
