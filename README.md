# Wangku

A private personal finance tracker: an offline-first Android app (Kotlin +
Compose, side-loaded APK) plus a web fallback and an admin panel, all served
by one backend on **Laravel for Go + SQLite**, deployed with Docker Compose.

## Repository layout

```
backend/     Laravel for Go backend: JSON API (Android), web app, admin — see backend/README.md
android/     Android client (see android/README-ANDROID.md)
design/      Galaxy design language — the source of truth for look & feel
docs/        specs, plans and notes (docs/superpowers/)
scripts/     backup.sh, restore.sh
```

## Development

Everything runs in containers; nothing is installed on the host.

```bash
cd backend
export HOST_UID=$(id -u) HOST_GID=$(id -g)
cp .env.example .env
docker compose run --rm app laravel key:generate
docker compose run --rm app npm ci && docker compose run --rm app npm run build
docker compose run --rm app go test -count=1 ./...
docker compose run --rm app laravel migrate --seed   # admin password printed once
docker compose up            # http://localhost:3000
```

Details (seeding, CSS, framework docs, contract goldens) are in
`backend/README.md`.

## Configuration

| Var | Default | Notes |
|---|---|---|
| `DATA_DIR` | `./data` (`/data` in containers) | `wangku.sqlite` (WAL) + `uploads/` |
| `DATABASE_URL` | — | `sqlite:///data/wangku.sqlite` |
| `APP_KEY` | — | `key:generate`; cookie/session encryption |
| `APP_URL` | `http://localhost:3000` | production answers only this host (others `400`) |
| `TRUSTED_PROXIES` | empty | reverse proxy address/CIDR trusted for `X-Forwarded-*` (production: pinned network gateway, set in `compose.prod.yaml`) |
| `SESSION_SECURE_COOKIE` | https-only when the request is https | `true` in production |
| `SERVER_PORT` | `3000` | |

## Admin panel (`/admin`, admin role only)

- **Users**: create a user (username + initial password), deactivate /
  activate, reset password (8 characters or more). No self-signup.
- **Global categories**: add / rename (a rename applies to past transactions
  in the recap).
- **AI settings (9Router)**: base URL, model, API key. The key is never
  rendered back; leave the field empty to keep it.

On the first deploy the seeder creates an **admin** with a random password,
printed once (`docker compose -f compose.prod.yaml logs migrate`). Change it
in the admin panel right after the first sign-in, then
`docker compose -f compose.prod.yaml rm -f migrate` drops the log.

## API surface

JSON under `/api`, `Authorization: Bearer <token>` (from `/api/auth/login`).
Guests get `401 {"error":"unauthorized"}`; every error the app answers
itself is `{"error": "<message>"}`. Errors the framework answers before a
handler runs (`404` unknown route, `405`, `413` body too large, `503` route
timeout) keep the framework's own JSON shape. Field names are Indonesian and contractual
(`nama`, `arah`, `tanggal`, `pihak`, `dompet`, `kategori_id`, `catatan`,
`serverTime`, …) — renaming them breaks the Android client.

| Method | Path | |
|---|---|---|
| POST | `/api/auth/login` | `{username, password}` → `{token, user}` |
| POST | `/api/auth/change-password` | revokes the user's other tokens |
| GET / POST | `/api/transactions` | list a month (`?month=YYYY-MM`) / upsert (LWW, `stale`) |
| GET / DELETE | `/api/transactions/{id}` | |
| GET / POST | `/api/categories` | categories of `?arah` (`out`/`in`) / add one |
| GET | `/api/dompet` | distinct wallets |
| POST | `/api/scan` | receipt photo → prefill (`photoId`, `metode_bayar`, …) |
| GET | `/api/sync/pull?since=<iso>` | changes since; `serverTime` is the next `since` |
| POST | `/api/sync/push` | ≤ 500 upsert/delete ops, LWW on `updated_at`, tombstones |
| GET | `/photo/{id}` | receipt photo (bearer or web session) |
| GET | `/api/version` | `{version, min_android, apk_url}`, no token |
| GET | `/healthz` | `{"ok":true}`, no session |

The app sends `X-Wangku-Version: <its VERSION>` with every request; one
older than the server's `min_android` (or not `MAJOR.MINOR.PATCH`) gets
`426 {"error":"update_required","min_android":"…"}` on every route but
`/api/version`. Requests without the header pass (apps before 1.1.0).

API timestamps are `YYYY-MM-DDTHH:mm:ss.sssZ` (UTC). Transaction
`created_at`/`updated_at` are client-owned strings, compared as strings
(server wins a tie).

## Deploy (VPS)

1. Small Linux VPS with Docker (Compose v2) and a TLS reverse proxy (Caddy):
   ```
   wangku.example.com {
     reverse_proxy 127.0.0.1:3000
   }
   ```
2. Clone the repo and follow `backend/README.md` → "First deploy": pull
   the image GitHub Actions publishes (`ghcr.io/farizink/wangku`), write
   `backend/.env.production` (`APP_KEY` from the image, `APP_URL`), then
   `docker compose -f compose.prod.yaml up -d`. Change the printed admin
   password right after the first sign-in. Later deploys: `git pull`, then
   `docker compose -f compose.prod.yaml pull` and `… up -d`. `latest`
   follows every push; `WANGKU_IMAGE=ghcr.io/farizink/wangku:<version>`
   pins a release (see "Versions").
   Each `up` migrates and seeds (idempotent) before the app serves. Data
   lives in the `wangku-data` volume; the container restarts
   `unless-stopped` and has a `/healthz` healthcheck.
3. Backups: cron `scripts/backup.sh` (example in its header) →
   `backup/wangku-<stamp>.sqlite` + `backup/uploads-<stamp>.tar.gz`, 14 days
   kept. Restore: `scripts/restore.sh <wangku-*.sqlite> [uploads-*.tar.gz]`
   (see `backend/README.md` → "Backup and restore").

## Versions

One number for the whole repo: the root `VERSION` (`MAJOR.MINOR.PATCH`).
Raising it releases the APK `android-v<VERSION>` and the image tag
`<VERSION>`; pushes that leave it alone only move the image's `latest`.
When to raise which part: `CLAUDE.md` "Versioning". The server reports its
version and the oldest app it works with (`/api/version`); the app checks
it on every open (Home banner for a newer app, lock screen when either side
is too old; `android/README-ANDROID.md` "The version check").

## Notes for the Android app

- **Compress photos on the client before upload**: aim for < 1 MB (e.g.
  JPEG quality 70, max ~1600 px) — small photos scan faster.
- **Sync**: `GET /api/sync/pull?since=<iso>` + `POST /api/sync/push` (upsert
  / delete ops, per-record LWW via `updated_at`, `deleted` tombstones), at
  most 500 ops per push.
- **Offline photos**: save the transaction with `photo=null` first; once the
  photo is uploaded through `/api/scan` (returns `photoId`), update the
  transaction with `photo=photoId`.

## Small notes

- **Form auto-sum**: adding item rows fills the amount with Σ items; once the
  user edits the amount by hand, auto-sum stops (the `manual` flag in
  `Slip.svelte`). Browser-side, not unit-tested.
- **Front end**: Inertia + Svelte 5 in `backend/resources/js`, built by Vite
  into `backend/public/build` (gitignored) — no CDN.
- **Receipts**: `amount` is the receipt total (authoritative); items are
  detail only, and `sum(items)` may differ (discounts, VAT).
