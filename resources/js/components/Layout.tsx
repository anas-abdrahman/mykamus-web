import { Link, router, usePage } from '@inertiajs/react';
import { type ReactNode, useEffect, useRef, useState } from 'react';

import { useInstall } from '../lib/install';
import { playStore, repository } from '../lib/links';
import { useStored } from '../lib/storage';
import { onToast } from '../lib/toast';
import AppPromo from './AppPromo';
import Icon from './Icon';
import SplashFlight from './SplashFlight';

// The public pages' look. The admin pages bring their own (css/admin.css).
import '../../css/app.css';

export default function Layout({ children, wide = false }: { children: ReactNode; wide?: boolean }) {
    const [message, setMessage] = useState('');
    const [visible, setVisible] = useState(false);
    const menuRef = useRef<HTMLDetailsElement>(null);
    const textScale = useStored<number>('textScale', 1);
    const { canInstall, install } = useInstall();
    const page = usePage();
    const { community, wordLists } = page.props as { community?: boolean; wordLists?: boolean };

    useEffect(() => {
        let timer: ReturnType<typeof setTimeout>;

        const stop = onToast((text) => {
            setMessage(text);
            setVisible(true);
            clearTimeout(timer);
            timer = setTimeout(() => setVisible(false), 1600);
        });

        return () => {
            stop();
            clearTimeout(timer);
        };
    }, []);

    useEffect(() => {
        document.documentElement.style.setProperty('--ts', String(textScale));
    }, [textScale]);

    // press / anywhere to start searching
    useEffect(() => {
        const onKey = (event: KeyboardEvent) => {
            const tagName = (event.target as HTMLElement).tagName;
            if (
                event.key !== '/' ||
                event.metaKey ||
                event.ctrlKey ||
                event.altKey ||
                tagName === 'INPUT' ||
                tagName === 'TEXTAREA'
            )
                return;

            event.preventDefault();
            const searchField = document.getElementById('query') as HTMLInputElement | null;

            if (searchField) {
                searchField.focus();
                searchField.select();
            } else {
                router.visit('/');
            }
        };

        document.addEventListener('keydown', onKey);

        return () => document.removeEventListener('keydown', onKey);
    }, []);

    // The menu closes when you press anywhere outside it, or Esc.
    useEffect(() => {
        const closeOutside = (event: PointerEvent) => {
            if (menuRef.current?.open && !menuRef.current.contains(event.target as Node)) menuRef.current.open = false;
        };
        const closeOnEscape = (event: KeyboardEvent) => {
            if (event.key === 'Escape' && menuRef.current?.open) {
                menuRef.current.open = false;
                menuRef.current.querySelector('summary')?.focus();
            }
        };

        document.addEventListener('pointerdown', closeOutside);
        document.addEventListener('keydown', closeOnEscape);

        return () => {
            document.removeEventListener('pointerdown', closeOutside);
            document.removeEventListener('keydown', closeOnEscape);
        };
    }, []);

    const closeMenu = () => {
        if (menuRef.current) menuRef.current.open = false;
    };

    return (
        <>
            <SplashFlight />
            <header className={`bar ${wide ? 'wide' : ''}`}>
                <details className="menu" ref={menuRef}>
                    <summary aria-label="Open menu">
                        <Icon name="menu" />
                    </summary>
                    <nav onClick={closeMenu}>
                        <Link href="/favorites">
                            <Icon name="heart" /> Favorites
                        </Link>
                        <Link href="/favorites?tab=history">
                            <Icon name="history" /> History
                        </Link>
                        <Link href="/check">
                            <Icon name="check" /> Check a sentence
                        </Link>
                        {community && (
                            <Link href="/community">
                                <Icon name="check" /> Community
                            </Link>
                        )}
                        {wordLists && (
                            <Link href="/community/lists">
                                <Icon name="check" /> Word lists
                            </Link>
                        )}
                        {wordLists && (
                            <Link href="/community/study">
                                <Icon name="history" /> Keep your progress
                            </Link>
                        )}
                        <Link href="/developers">
                            <Icon name="code" /> API for developers
                        </Link>
                        {canInstall && (
                            <button type="button" onClick={() => void install()}>
                                <Icon name="download" /> Install app
                            </button>
                        )}
                        <Link href="/about">
                            <Icon name="info" /> About
                        </Link>
                    </nav>
                </details>
                <Link className="brand" href="/">
                    <img src="/img/icon-512.png" alt="" width="34" height="34" />
                    <span>MyKamus</span>
                </Link>
            </header>
            <main className={wide ? 'wide' : ''}>{children}</main>
            <footer className="foot">
                <nav className="foot-links" aria-label="More">
                    <Link href="/developers">API</Link>
                    <Link href="/about">About</Link>
                    <Link href="/privacy">Privacy</Link>
                    <a href={playStore} target="_blank" rel="noopener noreferrer">
                        Android app
                    </a>
                    <a href={repository} target="_blank" rel="noopener noreferrer">
                        GitHub
                    </a>
                </nav>
                <p>© MyNasmah · Arabic · Malay · English dictionary</p>
            </footer>
            {/* The banner would sit on top of the forms' buttons. */}
            {!/^\/(community|list\/)/.test(page.url) && <AppPromo />}
            <div id="toast" role="status" className={visible ? 'on' : ''}>
                {message}
            </div>
        </>
    );
}

export const withLayout = (page: ReactNode) => <Layout>{page}</Layout>;

export const withWideLayout = (page: ReactNode) => <Layout wide>{page}</Layout>;
