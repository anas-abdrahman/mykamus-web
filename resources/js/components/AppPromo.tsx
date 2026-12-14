import { useEffect, useState } from 'react';

import { playStoreFrom } from '../lib/links';
import Icon from './Icon';

const hiddenUntil = 'mykamus.promo-hidden-until';
const week = 7 * 24 * 60 * 60 * 1000;

/** A small bar at the bottom inviting to the Android app. Shows after a moment, and stays away for a week once closed. */
export default function AppPromo() {
    const [shown, setShown] = useState(false);

    useEffect(() => {
        const standalone = matchMedia('(display-mode: standalone)').matches;
        const iPhone = /iPhone|iPad|iPod/i.test(navigator.userAgent);
        let until = 0;

        try {
            until = Number(localStorage.getItem(hiddenUntil)) || 0;
        } catch {
            // storage may be blocked; the bar then shows each visit
        }

        if (standalone || iPhone || Date.now() < until) return;

        const timer = setTimeout(() => setShown(true), 4000);

        return () => clearTimeout(timer);
    }, []);

    const close = () => {
        setShown(false);

        try {
            localStorage.setItem(hiddenUntil, String(Date.now() + week));
        } catch {
            // nothing to remember it with
        }
    };

    if (!shown) return null;

    return (
        <aside className="promo" aria-label="Get the Android app">
            <img src="/img/icon-192.png" alt="" width="40" height="40" />
            <span className="promo-text">
                <b>MyKamus for Android</b>
                <small>Free · offline dictionary</small>
            </span>
            <a
                className="promo-go"
                href={playStoreFrom('bar')}
                target="_blank"
                rel="noopener noreferrer"
                onClick={close}
            >
                Get
            </a>
            <button className="promo-x" type="button" aria-label="Close" onClick={close}>
                <Icon name="close" />
            </button>
        </aside>
    );
}
