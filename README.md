# MyKamus Web

An Arabic · Malay · English dictionary on the web, with more than 79,000 entries, a **free public API** and an admin
area where the dictionary is corrected. It is the web companion of the MyKamus Android app.

![Search](docs/images/web-search.png)

## Features

- Search in Arabic, Malay or English, with suggestions as you type and "Did you mean" for misspellings
- Entry pages with their own URL, a share picture for every word, and a sitemap for search engines
- Server-side rendering, favourites, history, and an installable app (PWA) that keeps opened words offline
- **Free public API** (`/api/v1`) with an OpenAPI 3.1 description and live documentation at `/developers`
- **Admin** (`/admin`): drafts, teacher review, publishing, history and backups

![API documentation](docs/images/web-api-docs.png)

## Built with

Go (chi, pgx, sqlc, goose) · PostgreSQL · Inertia v3 · React 19 · TypeScript · Tailwind CSS 4 · shadcn/ui · Vite

## Run it locally

You need Go 1.27+, Node.js and PostgreSQL.

```bash
createdb mykamus            # or create it in your database tool
cp .env.example .env        # set DATABASE_URL
npm install
npm run dev                 # migrates, imports the dictionary, then runs the server and Vite
go run ./cmd/mykamus admin:create
```

## Commands

```bash
go test ./cmd/... ./internal/...   # needs a test database: TEST_DATABASE_URL (default …/mykamus_go_test)
go vet ./cmd/... ./internal/...
go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1 generate   # after changing db/queries or db/migrations
npm run check                      # format + lint
npm run types:check
npm run build:ssr                  # production assets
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
| `GET /changes?after=N` | Corrections published after version N |
| `GET /openapi.json` | The machine-readable description |

## The dictionary

The words live in the `entries` table of PostgreSQL. An empty database is filled once from
`resources/data/kamus.db` (the file the Android app ships with). After that, words change only through `/admin`:
a draft, an optional teacher review, then publication. The history keeps how every entry was before.

## Deploying (Docker / Coolify)

Choose the **Dockerfile** build pack, port **3000**, add a PostgreSQL service **with backups**, and set:

```
APP_URL=https://your-domain
DATABASE_URL=postgres://user:password@host:5432/mykamus
```

The first start creates the tables and imports the dictionary. Then create the first admin inside the container:

```bash
./mykamus admin:create
```

## Licence

See [LICENSE.md](LICENSE.md).
