# Wangku — backend + web + admin

Pencatat keuangan pribadi: Android (offline-first, Kotlin+Compose — repo terpisah/rencana 2) + web fallback + admin, semuanya satu proses **Bun + Hono + SQLite**.

## Struktur repo

```
backend/    — server: API JSON (untuk Android), web fallback, admin panel
  src/       — app, routes, services, views (hono/jsx), db
  data/      — wangku.sqlite (gitignored)
  uploads/   — foto struk + APK (gitignored)
  public/    — app.css (build tailwind), htmx.min.js (vendored)
docs/        — spec & plan (docs/superpowers/)
scripts/     — backup.sh
```

## Dev

```bash
cd backend
bun install
bun run css        # build tailwind (sekali; atau `bun run css --watch` saat styling)
bun run dev        # server dengan watch di http://localhost:3000
bun test           # seluruh test (WAJIB dari folder backend/ — lihat catatan)
```

Saat pertama jalan, server membuat akun **admin** dengan password random — **dicetak sekali di konsol**. Login di `/login`, ganti password di panel admin.

> **Catatan test**: jalankan `bun test` selalu dari dalam `backend/`. Dari root repo, bun memakai tsconfig root (tidak ada) dan JSX salah resolve ke runtime React.

## Env

| Var | Default | Keterangan |
|---|---|---|
| `DATA_DIR` | `./data` | Lokasi SQLite + `uploads/` |
| `PORT` | `3000` | Port server |

## Panel admin (`/admin`, khusus role admin)

- **Pengguna**: buat user (username + password awal), nonaktifkan/aktifkan, reset password. Tidak ada self-signup.
- **Kategori global**: tambah/rename (rename berlaku ke rekap transaksi lama).
- **Pengaturan AI (9Router)**: base URL, model, API key. Key tidak pernah dirender balik ke halaman; kosongkan input untuk mempertahankan.
- **APK**: upload `wangku.apk` → user unduh dari `/unduh`.

## Deploy VPS (ringkas)

1. VPS Ubuntu kecil, install `unzip` + [Bun](https://bun.sh) + `sqlite3` + Caddy.
2. Clone repo, `cd backend && bun install && bun run css`.
3. Jalankan via systemd (file contoh `backend/wangku.service`):
   ```bash
   sudo cp backend/wangku.service /etc/systemd/system/
   sudo systemctl enable --now wangku
   ```
4. Caddy (reverse proxy + HTTPS otomatis):
   ```
   wangku.example.com {
     reverse_proxy 127.0.0.1:3000
   }
   ```
5. Backup: cron `scripts/backup.sh` (contoh di header file).

### Restore backup

```bash
systemctl stop wangku
cp backup/wangku-<tanggal>.sqlite data/wangku.sqlite
tar -xzf backup/uploads-<tanggal>.tar.gz -C data/
systemctl start wangku
```

## Catatan untuk aplikasi Android (rencana 2)

- **Kompresi foto di client sebelum upload**: target < 1 MB (mis. JPEG quality 70, max dimensi ~1600px) — batas server 10 MB, tapi kecil = scan cepat (kriteria < 30 dtk termasuk latency 9Router — ukur saat integrasi).
- **Sync**: `GET /api/sync/pull?since=<iso>` (serverTime jadi `since` berikutnya) + `POST /api/sync/push` (ops upsert/delete, LWW per record via `updated_at`, tombstone `deleted`). Maksimal 500 ops/push.
- **Foto offline**: simpan transaksi dengan `photo=null` dulu → setelah foto ter-upload lewat `/api/scan` (dapat `photoId`), update transaksi dengan `photo=photoId`.

## Catatan kecil

- **Auto-sum form**: saat menambah rincian item, kolom jumlah terisi otomatis Σ item — sekali user mengedit jumlah manual, auto-sum berhenti (flag `data-manual`). Ini perilaku JS browser, tidak di-unit-test.
- **Htmx** vendored di `public/htmx.min.js` — tanpa CDN.
- **Struk**: `amount` = total struk (authoritative), items murni rincian; `sum(items)` boleh beda dari amount (diskon/PPN).
