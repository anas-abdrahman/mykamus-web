// MyKamus service worker: the app opens offline, and words you have already opened stay readable.
const VERSION = 'v1';
const SHELL = `mykamus-shell-${VERSION}`;
const PAGES = `mykamus-pages-${VERSION}`;
const DATA = `mykamus-data-${VERSION}`;
const KEEP_PAGES = 80;
const KEEP_DATA = 120;

const PRECACHE = [
    '/offline.html',
    '/img/icon-192.png',
    '/img/icon-512.png',
    '/fonts/poppins_medium.ttf',
    '/fonts/poppins_semibold.ttf',
    '/fonts/poppins_bold.ttf',
    '/fonts/amiri_regular.ttf',
];

self.addEventListener('install', (event) => {
    event.waitUntil(
        caches
            .open(SHELL)
            .then((cache) => cache.addAll(PRECACHE))
            .then(() => self.skipWaiting()),
    );
});

self.addEventListener('activate', (event) => {
    const current = [SHELL, PAGES, DATA];

    event.waitUntil(
        caches
            .keys()
            .then((names) =>
                Promise.all(names.filter((name) => !current.includes(name)).map((name) => caches.delete(name))),
            )
            .then(() => self.clients.claim()),
    );
});

/** Keeps a cache from growing for ever: the oldest entries go first. */
async function trim(name, most) {
    const cache = await caches.open(name);
    const keys = await cache.keys();
    await Promise.all(keys.slice(0, Math.max(0, keys.length - most)).map((key) => cache.delete(key)));
}

async function networkFirst(request, cacheName, most, fallback) {
    const cache = await caches.open(cacheName);

    try {
        const response = await fetch(request);
        if (response.ok) {
            await cache.put(request, response.clone());
            void trim(cacheName, most);
        }
        return response;
    } catch {
        return (await cache.match(request)) || fallback();
    }
}

async function staleWhileRevalidate(request) {
    const cache = await caches.open(SHELL);
    const cached = await cache.match(request);
    const update = fetch(request)
        .then((response) => {
            if (response.ok) void cache.put(request, response.clone());
            return response;
        })
        .catch(() => cached);

    return cached || update;
}

self.addEventListener('fetch', (event) => {
    const { request } = event;
    const url = new URL(request.url);

    if (request.method !== 'GET' || url.origin !== self.location.origin) return;
    // Moves inside the site (Inertia) are left alone: only full page loads are saved.
    if (request.headers.has('X-Inertia')) return;

    if (request.mode === 'navigate') {
        event.respondWith(networkFirst(request, PAGES, KEEP_PAGES, () => caches.match('/offline.html')));
    } else if (
        url.pathname.startsWith('/build/') ||
        url.pathname.startsWith('/fonts/') ||
        url.pathname.startsWith('/img/')
    ) {
        event.respondWith(staleWhileRevalidate(request));
    } else if (url.pathname === '/api/v1/words' || url.pathname.startsWith('/api/v1/words/')) {
        event.respondWith(
            networkFirst(
                request,
                DATA,
                KEEP_DATA,
                () =>
                    new Response('{"message":"Offline"}', {
                        status: 503,
                        headers: { 'content-type': 'application/json' },
                    }),
            ),
        );
    }
});
