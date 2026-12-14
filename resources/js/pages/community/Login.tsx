import { Link, router, usePage } from '@inertiajs/react';
import type { Auth, GoogleAuthProvider } from 'firebase/auth';
import { useEffect, useRef, useState } from 'react';

import CommunityHead from '../../components/CommunityHead';
import { withLayout } from '../../components/Layout';
import { useText } from '../../lib/text';

type Project = { projectId: string; apiKey: string; authDomain: string };

type Google = { auth: Auth; provider: GoogleAuthProvider; open: typeof import('firebase/auth') };

export default function Login({ firebase }: { firebase: Project | null }) {
    const google = useRef<Google>(null);
    const [ready, setReady] = useState(false);
    const [busy, setBusy] = useState(false);
    const [problem, setProblem] = useState<'googleNotLoaded' | 'googleNotDone' | null>(null);
    const { text, locale } = useText();
    const { community } = usePage().props as { community?: boolean };

    // The library is loaded only on this page, and before the click: browsers block a window that opens late.
    useEffect(() => {
        if (!firebase) return;

        void (async () => {
            const [{ initializeApp, getApps }, open] = await Promise.all([
                import('firebase/app'),
                import('firebase/auth'),
            ]);
            const app = getApps()[0] ?? initializeApp(firebase);
            const auth = open.getAuth(app);
            // Our own session is what keeps someone signed in; the browser keeps nothing of Google's.
            await open.setPersistence(auth, open.inMemoryPersistence);
            google.current = { auth, open, provider: new open.GoogleAuthProvider() };
            setReady(true);
        })().catch(() => setProblem('googleNotLoaded'));
    }, [firebase]);

    async function signIn() {
        const loaded = google.current;
        if (!loaded) return;

        setBusy(true);
        setProblem(null);
        try {
            const result = await loaded.open.signInWithPopup(loaded.auth, loaded.provider);
            const token = await result.user.getIdToken();
            await loaded.open.signOut(loaded.auth);
            router.post('/community/login', { id_token: token }, { onFinish: () => setBusy(false) });
        } catch {
            setBusy(false);
            setProblem('googleNotDone');
        }
    }

    return (
        <section className="page community" lang={locale}>
            <CommunityHead title={text.signIn} back={community ? '/community' : '/'} />
            <div className="card community-form">
                {firebase ? (
                    <button type="button" className="send" disabled={!ready || busy} onClick={() => void signIn()}>
                        {busy ? text.signingIn : text.continueGoogle}
                    </button>
                ) : (
                    <p>{text.signInNotReady}</p>
                )}
                {problem && (
                    <p className="notice problem" role="alert">
                        {text[problem]}
                    </p>
                )}
                <small>
                    {text.keptBefore} <Link href="/privacy">{text.privacy}</Link> {text.and}{' '}
                    <Link href="/community/terms">{text.terms}</Link>.
                </small>
            </div>
        </section>
    );
}

Login.layout = withLayout;
