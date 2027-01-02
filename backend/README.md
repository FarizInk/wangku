# Wangku backend (Laravel for Go)

Wangku's backend on Laravel for Go (`go.laravel.com` v0.3.0): the JSON API
for the Android app, the web app and admin, on SQLite. It replaced an earlier
Bun + Hono backend, whose API responses live on as the contract goldens.
Everything runs in Docker; nothing is installed on the host.

## Development

Run every command from `backend/`. Compose runs the container as
`HOST_UID:HOST_GID` (default `1000:1000`) so files it writes into the bind
mount are yours. Set them once per shell, or put them in `.env` (Compose reads
it for `${...}` substitution):

```sh
export HOST_UID=$(id -u) HOST_GID=$(id -g)
```

On Linux this is required whenever your user is not 1000. Docker Desktop on
macOS maps bind-mount ownership to your user anyway, but exporting keeps
both platforms identical.

```sh
cp .env.example .env
docker compose run --rm app laravel key:generate   # fills APP_KEY in .env
docker compose run --rm app npm ci                # fresh clone: needed before `docker compose up` (vite service)
docker compose run --rm app npm run build          # public/build (gitignored; go test reads its manifest)
docker compose run --rm app go test -count=1 ./...
docker compose run --rm app go vet ./...
docker compose run --rm app gofmt -l .
docker compose run --rm app npx svelte-check
docker compose run --rm app laravel migrate --seed # tables + admin (password printed once) + categories
docker compose up                                  # http://localhost:3000 (air reloads .go) + vite dev server on :5173 (HMR)
```

Data lives in `./data` (mounted at `/data`): `wangku.sqlite` (WAL) and
`uploads/`. The front end is Inertia + Svelte 5 in `resources/js`; run
`npm run build` again before `go test` after changing it (`docker compose up`
serves it through Vite instead, with HMR).

Framework docs for the pinned version are inside the module, e.g.
`docker compose run --rm app ls /gocache/mod/go.laravel.com@v0.3.0/docs`.
Read those, never Laravel PHP docs.

### API contract

`tests/feature/contract_test.go` replays golden request/response pairs
recorded from the retired Bun backend (`tests/feature/testdata/contract/`).
Bun is gone, so the goldens are now the contract itself: change one only on
purpose, together with the Android client. Field names, status codes and `{"error": …}`
bodies must stay byte-compatible with the Android client.

## Production

The `prod` image is distroless (`static-debian12:nonroot`): the static binary
and `public/`, running as uid 65532, which owns `/data` in the `wangku-data`
volume. It sits behind a TLS reverse proxy (e.g. Caddy) on the same host.

### The image

`.github/workflows/web-image.yml` runs gofmt, `go vet` and the tests on every
push to `main` that changes `backend/` or `VERSION`, then publishes the
`prod` image to `ghcr.io/farizink/wangku` (linux/amd64):

| Tag | When | For |
|---|---|---|
| `latest` | every such push (it moves) | following along, as the maintainer does |
| `1.2.0` (the `VERSION`) | the first push after `VERSION` changed, never again | pinning a release: it pairs with the APK `android-v1.2.0` |

Before publishing it waits (up to 30 minutes) for the release
`android-v<VERSION>`, and it refuses a `MinAndroid` above `VERSION`, so a
server never links to, or asks for, an app that isn't released.
`.github/workflows/image-cleanup.yml` deletes the untagged images `latest`
leaves behind every Monday (the newest 5 stay). The server reports its
version on `/api/version`; a build without one (dev, tests) says `dev`.

The image holds no secrets: `APP_KEY` and `APP_URL` live in
`.env.production` on the server.

One-time setup, after the first run: GitHub → your profile → Packages →
`wangku` → Package settings → Change visibility → **Public**, so the server
pulls without a login. (A package stays private by default, even for a
public repo. To keep it private, run `docker login ghcr.io` on the server
with a token that has only `read:packages`.)

### First deploy (fresh clone)

Run from `backend/`. `.env.production` (never committed) is required by
`compose.prod.yaml`, and its `APP_KEY` comes from the image, so pull the
image first:

```sh
docker pull ghcr.io/farizink/wangku
printf 'APP_KEY=%s\nAPP_URL=%s\n' \
  "$(docker run --rm ghcr.io/farizink/wangku key:generate --show)" \
  "https://wangku.example.com" > .env.production
chmod 600 .env.production
docker compose -f compose.prod.yaml up -d
docker compose -f compose.prod.yaml logs migrate   # admin password, shown once
```

`APP_URL` is required: production answers only its host (others get `400`).
Sign in as `admin` and **change the password right away** (Admin panel →
Users → reset your own password; this browser stays signed in, other
devices and Android tokens are signed out): the generated one stays readable in the `migrate` container's logs
until you remove that container (`docker compose -f compose.prod.yaml rm -f
migrate`; the next deploy recreates it without a password, because the seeder
only creates the admin on an empty database).

Later deploys, once the "Web image" run for your push is green:

```sh
git pull   # compose.prod.yaml and scripts/ come from the checkout
docker compose -f compose.prod.yaml pull
docker compose -f compose.prod.yaml up -d
docker image prune -f   # drop the replaced image
```

To follow releases instead of every push, pin a version in the shell or in
`backend/.env` (compose reads it; `.env.production` is for the app):
`WANGKU_IMAGE=ghcr.io/farizink/wangku:1.2.0`. Rollback works the same way,
to an older version tag. Migrations only move forward, so roll back only
past versions that added none. Without GitHub (or on an arm64 server),
`WANGKU_VERSION=$(cat ../VERSION) docker compose -f compose.prod.yaml up -d
--build` builds the image on the server from the checkout.

Each `up` runs the one-shot `migrate` service first (`migrate --force
--seed`: migrations, then the idempotent seeder, which creates the admin and
default categories only on an empty database); `app` starts only after it
succeeds. `compose.prod.yaml` sets the non-secret settings: `APP_ENV=production`,
`SESSION_SECURE_COOKIE=true`, the `wangku_session` cookie,
`CACHE_STORE=memory` (one process: the login and scan rate limits reset
on restart, which is fine for ~20 users; more replicas would need
`CACHE_STORE=database`), `QUEUE_CONNECTION=sync`, and a 30 s
`stop_grace_period` above the server's 20 s `SERVER_SHUTDOWN_TIMEOUT`, so
requests finish and SQLite closes cleanly on `stop`.

### Reverse proxy and trusted proxies

```
wangku.example.com {
  reverse_proxy 127.0.0.1:3000
}
```

The app publishes only `127.0.0.1:3000`. A proxy on the host reaches it
through Docker's port forwarding, so its connections arrive from the
project network's gateway. `compose.prod.yaml` pins that network to
`172.30.250.0/24` and sets `TRUSTED_PROXIES=172.30.250.1`: only the gateway
may send `X-Forwarded-For`/`-Proto`, so `r.IP()` (the login throttle key)
is the visitor and redirects stay `https://`. Trusting the whole
`172.16.0.0/12` would also work but trusts every Docker network on the host.
If that subnet clashes with another network on the VPS, change the subnet,
gateway and `TRUSTED_PROXIES` together. A proxy running as a container on
another network needs its own address in `TRUSTED_PROXIES` (edit it in
`compose.prod.yaml`) instead.

The container healthcheck runs `/app/wangku health:check`, which GETs
`/healthz` over loopback with `APP_URL`'s Host (no shell or curl in the
image). `docker compose -f compose.prod.yaml ps` shows `(healthy)`.

### Backup and restore

`../scripts/backup.sh` (cron) writes `backup/wangku-<stamp>.sqlite` (from the
app's `db:backup` command: a `VACUUM INTO` snapshot, safe while serving) and
`backup/uploads-<stamp>.tar.gz`, keeping 14 days. Restore:

```sh
../scripts/restore.sh ../backup/wangku-<stamp>.sqlite [../backup/uploads-<stamp>.tar.gz]
```

It first saves the live database to `backup/wangku-before-restore-<stamp>.sqlite`
(path printed; `SKIP_SNAPSHOT=1` skips this when the app cannot run), then
stops `app`, copies the files into `/data` owned by uid 65532, and starts
it again. If the copy fails it says so: the app is left stopped. Together with the database it writes **empty**
`wangku.sqlite-wal` / `-shm`: a WAL left over from the old database (after a
crash, or a stop that outlived the grace period) would otherwise be replayed
onto the restored file when SQLite next opens it, silently mixing the old
database's pages into the backup.

### Memory

`scripts/rss.sh <port>` sends 200 `GET /login` to the container publishing
`<port>` and prints its memory in KB. Measured numbers are in
`../docs/superpowers/notes/2026-12-15-laravel-go-gate.md`.
