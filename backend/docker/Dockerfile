# syntax=docker/dockerfile:1

# ---------------------------------------------------------------------------
# dev: Go + Node + Laravel CLI. Source is bind-mounted at /app by compose.yaml.
# ---------------------------------------------------------------------------
FROM golang:1.27 AS dev

COPY --from=node:24-bookworm-slim /usr/local/bin/node /usr/local/bin/node
COPY --from=node:24-bookworm-slim /usr/local/lib/node_modules /usr/local/lib/node_modules
RUN ln -s ../lib/node_modules/npm/bin/npm-cli.js /usr/local/bin/npm \
 && ln -s ../lib/node_modules/npm/bin/npx-cli.js /usr/local/bin/npx

RUN apt-get update \
 && apt-get install -y --no-install-recommends xz-utils \
 && rm -rf /var/lib/apt/lists/* \
 && curl -fsSL https://laravel.com/install.sh \
      | LARAVEL_CLI_UNMANAGED_INSTALL=/usr/local/bin sh

# Caches and HOME are world-writable so the container can run as the host
# user (compose `user:`); named volumes inherit these permissions.
ENV HOME=/home/dev \
    GOMODCACHE=/gocache/mod \
    GOCACHE=/gocache/build \
    GOFLAGS=-buildvcs=false
RUN mkdir -p /home/dev /gocache/mod /gocache/build \
 && chmod 1777 /home/dev /gocache /gocache/mod /gocache/build

WORKDIR /app

# ---------------------------------------------------------------------------
# build: compile the static binary and the Vite build.
# ---------------------------------------------------------------------------
FROM dev AS build
# The repo's VERSION (web-image.yml passes it); the server reports it on
# /api/version. Without it the build says "dev".
ARG WANGKU_VERSION=dev
COPY go.mod go.sum ./
RUN go mod download
COPY package.json package-lock.json ./
RUN npm ci
COPY . .
RUN npm run build \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -X app/version.Current=${WANGKU_VERSION}" -o /out/wangku . \
 && mkdir -p /out/public /out/data \
 && cp -r public/. /out/public/

# ---------------------------------------------------------------------------
# prod: minimal runtime — static binary + public/, nothing else.
# ---------------------------------------------------------------------------
FROM gcr.io/distroless/static-debian12:nonroot AS prod
WORKDIR /app
COPY --from=build /out/wangku /app/wangku
COPY --from=build /out/public /app/public
COPY --from=build --chown=nonroot:nonroot /out/data /data
ENV APP_ENV=production \
    APP_DEBUG=false \
    APP_BASE_PATH=/app \
    SERVER_HOST=0.0.0.0 \
    SERVER_PORT=3000 \
    DATA_DIR=/data
EXPOSE 3000
VOLUME /data
ENTRYPOINT ["/app/wangku"]
