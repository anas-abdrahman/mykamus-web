# MyKamus Web

An Arabic · Malay · English dictionary on the web, with more than 79,000 entries and a **free public API**.
It is the web companion of the MyKamus Android app.

![Search](docs/images/web-search.png)

## Features

- Search in Arabic, Malay or English, with suggestions as you type and "Did you mean" for misspellings
- Result count, paging, favourites and history
- Entry pages with their own URL, plus a sitemap for search engines
- Light theme, a splash screen and smooth transitions, matching the mobile app
- Server-side rendering, so search engines see every word page as real HTML
- Installable as an app (PWA), and words you have opened still work offline
- A share picture for every word (`/og/{slug}`), drawn on demand, for WhatsApp, Telegram, X and Facebook
- Keyboard: `/` focuses the search box, `Esc` clears it
- **Free public API** (`/api/v1`) with an OpenAPI 3.1 spec and live documentation at `/developers`

![API documentation](docs/images/web-api-docs.png)

## Built with

[Laravel for Rust](https://laravel.com/rust/docs) · Inertia v3 · React 19 · TypeScript · Vite · SQLite (the dictionary is loaded in memory)

## Run it locally

You need Rust and Node.js.

```bash
cp .env.example .env
npm install
cargo run -- key:generate   # if APP_KEY is empty
cargo run -- migrate
npm run dev                 # server, queue worker and Vite together
```

Then open the address printed by the server (`SERVER_PORT` in `.env`).

Useful commands:

```bash
cargo test            # API and page tests
npm run check         # format + lint
npm run types:check   # TypeScript
npm run build         # production assets
```

## The API

Base URL: `https://<your-host>/api/v1`. No key, no sign-up, CORS open, 120 requests per minute per IP.

| Endpoint | What it does |
| --- | --- |
| `GET /search` | Search entries (paged with `next_offset`) |
| `GET /words/{id}` | One entry |
| `GET /words?ids=1,2,3` | Several entries at once |
| `GET /suggest` | Autocomplete |
| `GET /translate` | Translate a word between the three languages |
| `GET /spellcheck` | Suggest corrections |
| `GET /random` | A random entry |
| `GET /stats` | Dictionary facts |
| `GET /openapi.json` | The machine-readable spec |

```bash
curl "https://<your-host>/api/v1/search?query=kitab&language=ms&limit=2"
```

The full guide, with a live "try it" for every endpoint, is at `/developers`.

## Correcting the dictionary

The shipped dictionary is never edited. Corrections and new words are written at `/admin`, kept in the database with their history, and applied on top of it once published. Apps fetch them from `GET /api/v1/changes?after=<version>`.

Admins add, change and publish; teachers review. Create people from the command line:

```bash
cargo run -- admin:create     # on the server: ./mykamus-web admin:create
```

The UI of the admin pages uses [shadcn/ui](https://ui.shadcn.com) components (`resources/js/components/ui`).

## Deploying

```bash
npm run build:ssr                 # browser assets and the server-rendering bundle
cargo build --release
cargo run --release -- migrate    # needed once: the rate limiter uses the database cache
node bootstrap/ssr/app.js         # keep running beside the app (port 13714)
```

Set `INERTIA_SSR=true` and `APP_URL` (used for canonical links, the sitemap and share pictures) in the production `.env`.
If the SSR process is down the site still works: pages are then rendered in the browser.

### Docker / Coolify

The repository has a `Dockerfile` (it builds the assets, the Rust binary, and runs the SSR process beside it).
In Coolify choose the **Dockerfile** build pack, port **3000**, and set these environment variables:

```
APP_KEY=...        # cargo run -- key:generate --show
APP_URL=https://your-domain
```

`APP_URL` must be the exact domain the site is served on: requests for any other host name are rejected with 400.
Mount a persistent volume at `/app/storage` to keep the cache across deploys.

The admin data lives in the database. Use PostgreSQL (add one in Coolify, and back it up) by also setting:

```
DB_CONNECTION=postgres
DATABASE_URL=postgres://user:password@host:5432/mykamus_web
```

Without these the app uses SQLite in `/app/storage`, and the corrections are lost if that volume is not mounted.

## Licence

See [LICENSE.md](LICENSE.md).
