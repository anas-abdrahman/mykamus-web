# MyKamus Web: one image holding the Go server and the Node process that renders pages for search engines.

# 1. Browser assets and the server-rendering bundle
FROM node:24-bookworm-slim AS assets
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY tsconfig.json vite.config.ts ./
COPY resources ./resources
COPY public ./public
RUN npm run build:ssr

# 1b. The packages the page renderer needs when it runs
FROM node:24-bookworm-slim AS packages
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci --omit=dev

# 2. The Go server
FROM golang:1.27-bookworm AS server
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY db ./db
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /mykamus ./cmd/mykamus

# 3. What runs
FROM node:24-bookworm-slim
WORKDIR /app

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates curl \
    && rm -rf /var/lib/apt/lists/*

COPY --from=server /mykamus ./mykamus
COPY --from=assets /app/public ./public
COPY --from=assets /app/bootstrap ./bootstrap
COPY --from=packages /app/node_modules ./node_modules
COPY package.json ./package.json
COPY resources/views ./resources/views
COPY resources/data ./resources/data
COPY docker-start.sh ./docker-start.sh

# DATABASE_URL (PostgreSQL) and APP_URL must be set where the container runs.
ENV APP_ENV=production \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=3000 \
    INERTIA_SSR=true \
    DICTIONARY_PATH=resources/data/kamus.db

USER node
EXPOSE 3000
HEALTHCHECK --interval=30s --timeout=5s --start-period=40s CMD curl -fs http://127.0.0.1:3000/up || exit 1

CMD ["./docker-start.sh"]
