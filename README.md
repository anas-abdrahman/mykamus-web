# MyKamus Web

Arabic · Malay · English dictionary: <https://mykamus.mynasmah.com>. Website, free JSON API and an admin where
corrections are written, reviewed and published.

Built with [Laravel for Go](https://laravel.com/go), PostgreSQL, React 19, Inertia and Tailwind.

## Run it on your machine

You need Go 1.27+, Node 22+ and PostgreSQL.

```sh
cp .env.example .env          # then set DATABASE_URL, APP_URL and SEED_ADMIN_PASSWORD
go run . key:generate
npm install
go run . migrate:fresh --seed # about half a minute
npm run dev                   # or the Dev button in EnvKit
```

`migrate:fresh --seed` builds the whole database from the project: the migrations, then the seeders in
`database/seeders`: the first admin (from the `SEED_ADMIN_*` settings), then the dictionary from
`database/data/dictionary.jsonl.gz` (already corrected) with its phrases and senses. Sign in at `/admin` with the
admin's email and password; more staff with `go run . admin:create`. Later corrections are made on the admin pages,
which keep their history.

The server starts with `migrate --force --seed` (`docker-start.sh`). Each seeder leaves alone a database that has what
it adds, so a new database is filled on its first deployment and nothing changes after that.

## Database

PostgreSQL, one schema for each domain (`lexicon`, `translation`, `morphology`, `learning`, `assistant` and so on).
The migrations are in `database/migrations`, one file for each schema with all its tables, written with the schema
builder. A change is a new migration (`go run . make:migration`), never an edit of one that has run. Each connection
sets its `search_path` to every schema (`configure` in `bootstrap/app.go`).

Queries are written with the query builder (`db.Table`, `model.Query`) in the module that owns the tables:
`modules/dictionary` for the entries, `modules/dictionary/editorial` for revisions, reports and AI suggestions, and
`modules/community` for accounts, roles and moderation. An account has one role (`admin`, `moderator` or `learner`);
`access.role_permissions` says what each may do.

## AI suggestions (optional)

With `ANTHROPIC_API_KEY` set, staff get a "Minta cadangan AI" button on the entry page that asks Claude for meanings,
word type, root, plural and examples. Each use is billed to that key, at most 200 a day. A suggestion is only shown
and recorded in `assistant.suggestions`; a person copies what is right into a draft. Without the key the button is hidden.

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
