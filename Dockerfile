# MyKamus Web: one image holding the Rust server and the Node process that renders pages for search engines.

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

# 2. The Rust server
FROM rust:1-bookworm AS server
WORKDIR /app
COPY Cargo.toml Cargo.lock build.rs ./
COPY .cargo ./.cargo
COPY database ./database
COPY src ./src
RUN cargo build --release

# 3. What runs
FROM node:24-bookworm-slim
WORKDIR /app

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates curl \
    && rm -rf /var/lib/apt/lists/*

COPY --from=server /app/target/release/mykamus-web ./mykamus-web
COPY --from=assets /app/public ./public
COPY --from=assets /app/bootstrap ./bootstrap
COPY --from=packages /app/node_modules ./node_modules
COPY package.json ./package.json
COPY resources/views ./resources/views
COPY resources/data ./resources/data
COPY docker-start.sh ./docker-start.sh
RUN chmod +x docker-start.sh && mkdir -p storage/app storage/logs

ENV APP_ENV=production \
    APP_DEBUG=false \
    LOG_CHANNEL=stderr \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=3000 \
    INERTIA_SSR=true \
    DICTIONARY_PATH=resources/data/kamus.db \
    DATABASE_URL="sqlite://storage/app/database.sqlite?mode=rwc"

# Cache and rate-limit counters live in storage/app: mount a volume there to keep them across deploys.
VOLUME /app/storage

EXPOSE 3000
HEALTHCHECK --interval=30s --timeout=5s --start-period=20s CMD curl -fs http://127.0.0.1:3000/up || exit 1

CMD ["./docker-start.sh"]
