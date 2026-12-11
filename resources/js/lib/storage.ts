import { useSyncExternalStore } from 'react';

const listeners = new Set<() => void>();
const cache = new Map<string, { raw: string | null; value: unknown }>();

export const NONE: never[] = [];

export function read<T>(key: string, fallback: T): T {
    if (typeof window === 'undefined') return fallback;

    const raw = localStorage.getItem(key);
    const cached = cache.get(key);
    if (cached && cached.raw === raw) return cached.value as T;

    let value = fallback;
    try {
        value = raw ? (JSON.parse(raw) as T) : fallback;
    } catch {
        value = fallback;
    }

    cache.set(key, { raw, value });

    return value;
}

export function write(key: string, value: unknown) {
    localStorage.setItem(key, JSON.stringify(value));
    listeners.forEach((listener) => listener());
}

function subscribe(listener: () => void) {
    listeners.add(listener);
    window.addEventListener('storage', listener);

    return () => {
        listeners.delete(listener);
        window.removeEventListener('storage', listener);
    };
}

/** Browser-stored data (favorites, history, text size) that re-renders its readers when it changes. */
export function useStored<T>(key: string, fallback: T): T {
    return useSyncExternalStore(
        subscribe,
        () => read(key, fallback),
        () => fallback,
    );
}

export function toggleFavorite(id: number): boolean {
    const favorites = read<number[]>('fav', NONE);
    const on = !favorites.includes(id);

    write('fav', on ? [id, ...favorites] : favorites.filter((item) => item !== id));

    return on;
}
