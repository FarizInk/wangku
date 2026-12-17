# Wangku backend (Laravel for Go)

The Laravel for Go (`go.laravel.com` v0.3.0) rewrite of `../backend` (Bun +
Hono): the same JSON API for the Android app, web app and admin, on SQLite.
Everything runs in Docker; nothing is installed on the host. `../backend`
stays the reference (and the source of the API contract goldens) until it is
deleted.

## Development

Run every command from `backend-go/`. Compose runs the container as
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
docker compose run --rm app npm ci
docker compose run --rm app npm run css            # public/app.css (gitignored; tests GET it)
docker compose run --rm app go test -count=1 ./...
docker compose run --rm app go vet ./...
docker compose run --rm app gofmt -l .
docker compose run --rm app laravel migrate        # then: laravel db:seed (prints the admin password once)
docker compose up                                  # http://localhost:3000, reloads on .go changes (air)
```

Data lives in `./data` (mounted at `/data`): `wangku.sqlite` (WAL) and
`uploads/`. Rebuild CSS after any change to classes in `resources/views` or
`handlers/web` (`npm run css`).

Framework docs for the pinned version are inside the module, e.g.
`docker compose run --rm app ls /gocache/mod/go.laravel.com@v0.3.0/docs`.
Read those, never Laravel PHP docs.

### API contract

`tests/feature/contract_test.go` replays golden request/response pairs
recorded from the Bun backend (`tests/feature/testdata/contract/`,
`scripts/record-contract.sh`). Field names, status codes and `{"error": …}`
bodies must stay byte-compatible with the Android client.

## Production

The `prod` image is distroless (`static-debian12:nonroot`): the static binary
and `public/`, running as uid 65532, which owns `/data` in the `wangku-data`
volume. It sits behind a TLS reverse proxy (e.g. Caddy) on the same host.

1. Create `.env.production` (never committed) next to `compose.prod.yaml`:

   ```ini
   APP_KEY=base64:...                    # docker run --rm wangku-go key:generate --show
   APP_URL=https://wangku.example.com    # required: other Host headers get 400
   TRUSTED_PROXIES=172.16.0.0/12         # who may send X-Forwarded-*
   ```

   `TRUSTED_PROXIES` is the proxy's address as the container sees it. A
   proxy on the host reaching the published port `127.0.0.1:3000` arrives
   from the Docker bridge gateway (in `172.16.0.0/12`); a proxy container on
   the same network arrives from its container IP. Without it, every visitor
   shares the proxy's IP in the login throttle and redirects say `http://`.

2. Start it:

   ```sh
   docker compose -f compose.prod.yaml up -d --build
   docker compose -f compose.prod.yaml logs migrate   # first deploy: admin password, shown once
   ```

   Each `up` runs the one-shot `migrate` service first
   (`migrate --force --seed`: migrations, then the idempotent seeder, which
   creates the admin and default categories only on an empty database); `app`
   starts only after it succeeds. `compose.prod.yaml` sets the non-secret
   settings: `APP_ENV=production`, `SESSION_SECURE_COOKIE=true`, the
   `wangku_session` cookie, `CACHE_STORE=memory`, `QUEUE_CONNECTION=sync`.

3. Reverse proxy, e.g. Caddy:

   ```
   wangku.example.com {
     reverse_proxy 127.0.0.1:3000
   }
   ```

The container healthcheck runs `/app/wangku health:check`, which GETs
`/healthz` over loopback with `APP_URL`'s Host (no shell or curl in the
image). `docker compose -f compose.prod.yaml ps` shows `(healthy)`.

### Backup and restore

`../scripts/backup.sh` (cron) writes `backup/wangku-<stamp>.sqlite` (from the
app's `db:backup` command: a `VACUUM INTO` snapshot, safe while serving) and
`backup/uploads-<stamp>.tar.gz`, keeping 14 days. Restore:

```sh
docker compose -f compose.prod.yaml stop app
# the file must be owned by the image's nonroot user (65532)
tar --owner=65532 --group=65532 --numeric-owner -C backup/ \
    --transform 's/.*/wangku.sqlite/' -cf - wangku-<stamp>.sqlite \
  | docker compose -f compose.prod.yaml cp -a - app:/data
tar --owner=65532 --group=65532 --numeric-owner -C <unpacked uploads parent> -cf - uploads \
  | docker compose -f compose.prod.yaml cp -a - app:/data
docker compose -f compose.prod.yaml start app
```

(GNU tar flags; on macOS use `--uid 65532 --gid 65532 --no-xattrs` and
rename the snapshot first.)

### Memory

`scripts/rss.sh <port>` sends 200 `GET /login` to the container publishing
`<port>` and prints its memory in KB. Measured numbers are in
`../docs/superpowers/notes/2026-12-15-laravel-go-gate.md`.
