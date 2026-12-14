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
        <section className="page community" lang="ms">
            <CommunityHead title="Simpan kemajuan" back="/community/lists" />
            <p className="intro">
                Kemajuan latihan anda disimpan dalam pelayar ini. Jika anda mahu menyambungnya di telefon atau komputer
                lain, selaraskan dengan akaun anda di sini, kemudian buka halaman ini di peranti lain dan selaraskan
                sekali lagi.
            </p>
            <div className="card">
                <p>
                    Dalam pelayar ini: <b>{here}</b> rekod
                    <br />
                    Dalam akaun anda: <b>{kept}</b> rekod
                </p>
                <button type="button" className="send" disabled={state === 'busy'} onClick={sync}>
                    {state === 'busy' ? 'Sedang menyelaraskan…' : 'Selaraskan sekarang'}
                </button>
                <p role="status">
                    {state === 'done' && 'Siap. Pelayar ini dan akaun anda kini sama.'}
                    {state === 'failed' && 'Tidak dapat diselaraskan. Cuba lagi sebentar lagi.'}
                </p>
            </div>
            <p className="intro">
                Jika satu perkataan dijawab di dua tempat, jawapan yang terkini disimpan. Kami hanya menyimpan kemajuan
                yang anda selaraskan, dan ia dipadam bersama akaun anda.
            </p>
        </section>
    );
}

Study.layout = withLayout;
