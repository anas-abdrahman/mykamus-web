# MyKamus Web

Arabic · Malay · English dictionary: <https://mykamus.mynasmah.com>. Website, free JSON API and an admin where
corrections are written, reviewed and published.

Built with [Laravel for Go](https://laravel.com/go), PostgreSQL, React 19, Inertia and Tailwind.

## Run it on your machine

You need Go 1.27+, Node 22+ and PostgreSQL.

```sh
cp .env.example .env          # then set DATABASE_URL and APP_URL
go run . key:generate
npm install
go run . migrate
go run . dictionary:import    # about 79,000 words, a few seconds
npm run dev                   # or the Dev button in EnvKit
```

Staff accounts: `go run . admin:create`, then sign in at `/admin`. For a throwaway local admin and teacher, set
`SEED_ADMIN_PASSWORD` in `.env` and run `go run . db:seed`.

## Database

PostgreSQL, one schema for each domain (`lexicon`, `translation`, `morphology`, `learning`, `ai` and so on). The SQL
is in `database/sql`: `schema` holds the migrations, `queries` the statements that `sqlc generate` turns into Go.

The database user must own its database: the first migration sets its `search_path` and installs `pg_trgm`.

## AI suggestions (optional)

With `ANTHROPIC_API_KEY` set, staff get a "Minta cadangan AI" button on the entry page that asks Claude for meanings,
word type, root, plural and examples. Each use is billed to that key, at most 200 a day. A suggestion is only shown
and recorded in `ai.suggestions`; a person copies what is right into a draft. Without the key the button is hidden.

## Community API (off by default)

`COMMUNITY_ENABLED=true` opens `/api/v1/community`: accounts and bearer tokens (`POST /accounts`, `POST /tokens`),
questions, answers, comments, articles, votes, bookmarks, groups, follows, notifications, reports and moderation,
sources, verification, proposals and reference knowledge. `routes/api.go` lists every address. There are no screens
for it yet.

The rules that must not break:

- What a viewer may read is one function in the database, `community.can_view`; lists and single reads use it.
- Members' and AI texts are `community` content. Only a proposal another editor accepted becomes `reference`.
- Published texts, reports and the audit log are never erased; the author deletes, a moderator removes.
- Deleting an account (`DELETE /account`) empties the personal data and keeps what others rely on, unsigned.

## Checks

```sh
go test ./...
npm run check && npm run types:check
```

## Deploy

The `Dockerfile` builds everything. Set `APP_KEY` (`./mykamus key:generate --show`), `APP_URL` and `DATABASE_URL`;
optionally `UMAMI_SCRIPT_URL`, `UMAMI_WEBSITE_ID` and `ANTHROPIC_API_KEY`. On start the container migrates and, the first time, imports
the dictionary. Back up the PostgreSQL database: it holds the corrections.
