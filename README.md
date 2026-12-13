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

## Checks

```sh
go test ./...
npm run check && npm run types:check
```

## Deploy

The `Dockerfile` builds everything. Set `APP_KEY` (`./mykamus key:generate --show`), `APP_URL` and `DATABASE_URL`;
optionally `UMAMI_SCRIPT_URL` and `UMAMI_WEBSITE_ID`. On start the container migrates and, the first time, imports
the dictionary. Back up the PostgreSQL database: it holds the corrections.
