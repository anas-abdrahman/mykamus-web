import { useEffect } from 'react';

const INTRO_MILLIS = 1500;
const FLIGHT_MILLIS = 760;
const FRAMES = 30;

/**
 * Ends the branded intro (the markup lives in the root view so it paints first): the big logo swoops along a curve to the exact
 * place of the small logo in the header, tilting on the way, while the rest fades. The header logo pops when it lands.
 */
export default function SplashFlight() {
    useEffect(() => {
        const page = document.documentElement;
        const splash = document.getElementById('splash');
        const bigLogo = document.querySelector<HTMLElement>('.sp-tile');
        const headerLogo = document.querySelector<HTMLElement>('.brand img');

        if (!page.classList.contains('splash') || !splash || !bigLogo || !headerLogo) return;

        const startedAt = (window as unknown as { splashStartedAt?: number }).splashStartedAt ?? performance.now();
        let flight: Animation | undefined;

        const land = () => {
            page.classList.remove('splash');
            headerLogo.classList.add('landed');
            splash.remove();
        };

        const fly = () => {
            const from = bigLogo.getBoundingClientRect();
            const to = headerLogo.getBoundingClientRect();
            const moveX = to.left + to.width / 2 - (from.left + from.width / 2);
            const moveY = to.top + to.height / 2 - (from.top + from.height / 2);
            const endScale = to.width / from.width;

            splash.classList.add('leaving');

            // A quadratic curve that goes up first, then across (its control point is straight above the start).
            const frames = Array.from({ length: FRAMES + 1 }, (_, step) => {
                const progress = step / FRAMES;
                const x = progress * progress * moveX;
                const y = (2 * progress * (1 - progress) + progress * progress) * moveY;
                const scale = 1 + (endScale - 1) * progress;
                const tilt = -16 * Math.sin(Math.PI * progress);

                return { transform: `translate(${x}px, ${y}px) scale(${scale}) rotate(${tilt}deg)` };
            });

            flight = bigLogo.animate(frames, { duration: FLIGHT_MILLIS, easing: 'ease-in-out', fill: 'forwards' });
            flight.onfinish = land;
        };

        const timer = setTimeout(fly, Math.max(0, INTRO_MILLIS - (performance.now() - startedAt)));

        return () => {
            clearTimeout(timer);
            flight?.cancel();
        };
    }, []);

    return null;
}
