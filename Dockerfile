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

# 2. The Go server (templates and migrations are built into it)
FROM golang:1.27-bookworm AS server
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /mykamus .

# 3. What runs
FROM node:24-bookworm-slim
WORKDIR /app

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates curl \
    && rm -rf /var/lib/apt/lists/*

COPY --from=server /mykamus ./mykamus
COPY --from=assets /app/public ./public
COPY --from=assets /app/bootstrap/ssr ./bootstrap/ssr
COPY --from=packages /app/node_modules ./node_modules
COPY package.json ./package.json
COPY resources/data ./resources/data
COPY docker-start.sh ./docker-start.sh
RUN mkdir -p storage/logs && chown -R node:node storage

# APP_KEY, APP_URL and DATABASE_URL (PostgreSQL) must be set where the container runs.
ENV APP_NAME=MyKamus \
    APP_ENV=production \
    APP_DEBUG=false \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=3000 \
    INERTIA_SSR=true

USER node
EXPOSE 3000
HEALTHCHECK --interval=30s --timeout=5s --start-period=40s CMD curl -fs http://127.0.0.1:3000/up || exit 1

CMD ["./docker-start.sh"]
