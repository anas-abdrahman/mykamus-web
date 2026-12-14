import { Link, router } from '@inertiajs/react';
import type { Auth, GoogleAuthProvider } from 'firebase/auth';
import { useEffect, useRef, useState } from 'react';

import CommunityHead from '../../components/CommunityHead';
import { withLayout } from '../../components/Layout';

type Project = { projectId: string; apiKey: string; authDomain: string };

type Google = { auth: Auth; provider: GoogleAuthProvider; open: typeof import('firebase/auth') };

export default function Login({ firebase }: { firebase: Project | null }) {
    const google = useRef<Google>(null);
    const [ready, setReady] = useState(false);
    const [busy, setBusy] = useState(false);
    const [problem, setProblem] = useState('');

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
        })().catch(() => setProblem('Google sign-in could not be loaded.'));
    }, [firebase]);

    async function signIn() {
        const loaded = google.current;
        if (!loaded) return;

        setBusy(true);
        setProblem('');
        try {
            const result = await loaded.open.signInWithPopup(loaded.auth, loaded.provider);
            const token = await result.user.getIdToken();
            await loaded.open.signOut(loaded.auth);
            router.post('/community/login', { id_token: token }, { onFinish: () => setBusy(false) });
        } catch {
            setBusy(false);
            setProblem('Google sign-in was not completed.');
        }
    }

    return (
        <section className="page community">
            <CommunityHead title="Sign in" back="/community" />
            <div className="card community-form">
                {firebase ? (
                    <button type="button" className="send" disabled={!ready || busy} onClick={() => void signIn()}>
                        {busy ? 'Signing in…' : 'Continue with Google'}
                    </button>
                ) : (
                    <p>Sign-in is not set up yet.</p>
                )}
                {problem && (
                    <p className="notice problem" role="alert">
                        {problem}
                    </p>
                )}
                <small>
                    We keep your name and e-mail address. Others see only a user name made from your name. See the{' '}
                    <Link href="/privacy">privacy policy</Link> and the{' '}
                    <Link href="/community/terms">terms of use</Link>.
                </small>
            </div>
        </section>
    );
}

Login.layout = withLayout;
