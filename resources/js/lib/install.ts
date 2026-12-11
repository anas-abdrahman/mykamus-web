import { useEffect, useState } from 'react';

type InstallPrompt = Event & { prompt: () => Promise<void> };

let waiting: InstallPrompt | null = null;
const listeners = new Set<() => void>();

if (typeof window !== 'undefined') {
    // The browser offers installing once; keep the offer until the person asks for it.
    window.addEventListener('beforeinstallprompt', (event) => {
        event.preventDefault();
        waiting = event as InstallPrompt;
        listeners.forEach((listener) => listener());
    });

    window.addEventListener('appinstalled', () => {
        waiting = null;
        listeners.forEach((listener) => listener());
    });

    // Offline support works only on a secure address, and not while developing (it would keep old pages).
    if ('serviceWorker' in navigator && import.meta.env.PROD) {
        window.addEventListener('load', () => {
            void navigator.serviceWorker.register('/sw.js');
        });
    }
}

/** Whether the browser can install the website as an app now, and the function that asks the person. */
export function useInstall() {
    const [, refresh] = useState(0);

    useEffect(() => {
        const listener = () => refresh((count) => count + 1);
        listeners.add(listener);

        return () => {
            listeners.delete(listener);
        };
    }, []);

    return {
        canInstall: waiting !== null,
        install: async () => {
            const offer = waiting;
            if (!offer) return;
            waiting = null;
            listeners.forEach((listener) => listener());
            await offer.prompt();
        },
    };
}
