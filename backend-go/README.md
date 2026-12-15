# Wangku backend (Laravel for Go)

The Laravel for Go rewrite of `../backend` (Bun + Hono), serving the same API,
web app and admin from the same SQLite database. Everything runs in Docker;
nothing is installed on the host.

## Development

```sh
cp .env.example .env
docker compose run --rm app laravel key:generate   # fills APP_KEY in .env
docker compose run --rm app npm ci
docker compose run --rm app npm run css
docker compose run --rm app go test ./...
docker compose up                                  # http://localhost:3000, reloads on change
```

On Linux, export `HOST_UID=$(id -u) HOST_GID=$(id -g)` so files created in the
container stay yours. Data lives in `./data` (mounted at `/data`).

## Production

```sh
docker compose -f compose.prod.yaml up -d --build
```

Put `APP_KEY` (generate with `docker run --rm wangku-go key:generate --show`)
and `APP_URL` (the public URL — other hosts get `400`) in `.env.production`.
Data lives in the `wangku-data` volume at `/data`.

`scripts/rss.sh <port>` sends 200 `GET /login` and prints the container's
memory in KB.
