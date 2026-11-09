# Wangku Backend + Web + Admin — Implementation Plan (Plan 1 dari 2)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Backend Wangku: REST API untuk Android (auth, transaksi CRUD, sync, scan AI), web fallback server-rendered (htmx), dan admin panel — satu proses Bun + Hono + SQLite.

**Architecture:** Satu proses Hono dengan tiga muka (API JSON, web HTML, admin). Logika bisnis di service layer (`src/services/`) yang dipakai bersama oleh ketiga muka; `createApp(db)` factory injeksi dependensi supaya test pakai SQLite `:memory:` dan fake AI client. Semua angka rupiah integer; tanggal struk `YYYY-MM-DD`; `updated_at` ISO UTC untuk last-write-wins.

**Tech Stack:** Bun, Hono ^4, hono/jsx, zod ^3, Tailwind ^3 (CLI), htmx 2.0 (vendored), bun:sqlite (raw SQL + migration runner sendiri), bun:test.

**Spec:** `docs/superpowers/specs/2026-11-10-wangku-design.md` — rencana ini berargumen dari spec; executor wajib baca keduanya.

**Rencana Android (Plan 2):** ditulis setelah backend selesai — konsumsi API yang sudah final di sini.

## Global Constraints

- Bahasa UI & copy: **Indonesia** (label form: "Toko"/"Dari siapa", tombol "Simpan", dst.)
- Uang: **integer rupiah** di DB dan API (tanpa sen); `tanggal` = `YYYY-MM-DD`; `created_at`/`updated_at` = ISO UTC string (`toISOString()`)
- Semua query data **selalu scoped `user_id`**; admin hanya panel manajemen, bukan data transaksi user (spec §11)
- Transaksi: soft-delete (`deleted` flag), `amount` authoritative, `source` dari pintu masuk user (spec §6)
- API key 9Router **tidak pernah dikirim ke client**; panggilan AI hanya dari server (spec §8)
- `id` semua entity: UUID v4 (server `crypto.randomUUID()` untuk web/admin; Android generate sendiri)
- Struktur repo: monorepo ringan — `backend/` (plan ini), `android/` (nanti), `docs/`, `data/`, `uploads/` (gitignored)
- TS strict; tanpa ORM (raw `bun:sqlite`); commit message konvensional (`feat:`, `test:`, `chore:`) diakhiri `Co-Authored-By: Claude Code <noreply@anthropic.com>`
- Test runner: `bun test`; setiap service/api test pakai `:memory:` via factory — tidak pernah menyentuh `data/`
- htmx & Tailwind: file statis lokal, **tanpa CDN** di halaman web

## Review Focus

1. **Ambiguitas parsing rupiah** — `"1.500.000"` = 1500000, `"19.99"` = 20 (bukan 1999), `"29.395,-"` = 29395 → test di Task 2
2. **Output AI malformed/parsial** — bukan 500: retry 1x, lalu fallback draft + warning; struk QRIS tanpa item tetap valid → test di Task 9
3. **Akses lintas user** — user A meminta id milik user B → 404, bukan data; user dinonaktifkan → 401 → test di Task 4 & 7
4. **Push stale menimpa edit baru** — op sync dengan `updated_at` lebih tua diabaikan (`status: "stale"`) → test di Task 8
5. **Transaksi terhapus bocor ke rekap** — `deleted=1` tidak pernah muncul di list, summary, maupun pull (tapi tetap keluar di pull sebagai tombstone) → test di Task 4 & 8

---

## File Structure

```
backend/
├── package.json, tsconfig.json, bunfig.toml
├── src/
│   ├── index.tsx            — entry: openDb(DATA_DIR), seed, serve
│   ├── app.tsx              — createApp({db, scan, ai, clock}) → Hono
│   ├── db/
│   │   ├── db.ts            — openDb(path), migrate(db)
│   │   ├── schema.sql       — DDL semua tabel
│   │   └── seed.ts          — admin user + kategori default
│   ├── types.ts             — TransactionJSON, DraftJSON, dsb. (tipe wire)
│   ├── lib/
│   │   ├── rupiah.ts        — parseRupiah, formatRupiah
│   │   └── auth.ts          — hashPassword, verifyPassword, createSession, getUserByToken
│   ├── services/
│   │   ├── users.ts         — createUser, setUserActive, resetPassword, changePassword
│   │   ├── transactions.ts  — upsert, softDelete, listByMonth, getById, monthSummary, listDompet
│   │   ├── categories.ts    — listPerArah, createUser, renameGlobal
│   │   └── scan.ts          — scanReceipt: temp photo, AI, validasi, retry, fallback, rate limit
│   ├── ai/
│   │   └── nine-router.ts   — impl AiClient via OpenAI-compatible fetch (config dari settings)
│   ├── routes/
│   │   ├── api.auth.ts      — POST /api/auth/login, /api/auth/change-password
│   │   ├── api.tx.ts        — /api/transactions CRUD, /api/categories, /api/dompet, /api/sync
│   │   ├── api.scan.ts      — POST /api/scan
│   │   ├── web.tsx          — login, home, form, scan, rekap, logout
│   │   ├── admin.tsx        — users, kategori, settings, APK
│   │   └── photos.ts        — GET /photo/:id
│   └── views/               — komponen hono/jsx (layout, home, form, rekap, admin)
├── tests/                   — *.test.ts (bun:test)
├── public/                  — app.css (build), htmx.min.js (vendored)
├── data/                    — wangku.sqlite (gitignored)
└── uploads/                 — foto struk (gitignored)
```

---

### Task 1: Scaffold proyek, migration runner, schema

**Files:**
- Create: `backend/package.json`, `backend/tsconfig.json`, `backend/src/db/db.ts`, `backend/src/db/schema.sql`, `backend/src/db/seed.ts`, `backend/src/app.tsx`, `backend/src/index.tsx`, `backend/.gitignore` (root `.gitignore`)
- Test: `backend/tests/db.test.ts`

**Interfaces:**
- Produces: `openDb(path: string): Database` (bun:sqlite, WAL on untuk file), `migrate(db): void` (jalankan `schema.sql` idempotent — `CREATE TABLE IF NOT EXISTS`), `seed(db): {adminPassword: string}` — buat admin (`role='admin'`) **hanya jika tabel users kosong**, password random via `crypto.randomUUID().slice(0,8)` di-return untuk diprint sekali; `createApp(opts): Hono` — opts `{ db: Database, scan?, ai?, clock? }` (service scan di-inject Task 9); untuk sekarang app hanya punya `GET /healthz` → `{ok:true}`.
- Schema (`schema.sql`):

```sql
users(id TEXT PRIMARY KEY, username TEXT UNIQUE NOT NULL, password_hash TEXT NOT NULL,
      role TEXT NOT NULL CHECK(role IN('admin','user')), active INTEGER NOT NULL DEFAULT 1,
      created_at TEXT NOT NULL, updated_at TEXT NOT NULL);
sessions(id TEXT PRIMARY KEY, user_id TEXT NOT NULL REFERENCES users(id),
         created_at TEXT NOT NULL, expires_at TEXT NOT NULL);
categories(id TEXT PRIMARY KEY, user_id TEXT REFERENCES users(id), -- NULL = global/admin
           arah TEXT NOT NULL CHECK(arah IN('in','out')), nama TEXT NOT NULL,
           icon TEXT, created_at TEXT NOT NULL,
           UNIQUE(user_id, arah, nama));
transactions(id TEXT PRIMARY KEY, user_id TEXT NOT NULL REFERENCES users(id),
             arah TEXT NOT NULL CHECK(arah IN('in','out')), tanggal TEXT NOT NULL, -- YYYY-MM-DD
             amount INTEGER NOT NULL, title TEXT, kategori_id TEXT REFERENCES categories(id),
             pihak TEXT, dompet TEXT, catatan TEXT, photo TEXT REFERENCES photos(id),
             source TEXT NOT NULL CHECK(source IN('manual','scan')),
             deleted INTEGER NOT NULL DEFAULT 0,
             created_at TEXT NOT NULL, updated_at TEXT NOT NULL);
items(id TEXT PRIMARY KEY, transaction_id TEXT NOT NULL REFERENCES transactions(id) ON DELETE CASCADE,
      nama TEXT NOT NULL, qty REAL NOT NULL DEFAULT 1, unit_price INTEGER NOT NULL DEFAULT 0,
      line_total INTEGER, sort INTEGER NOT NULL DEFAULT 0);
photos(id TEXT PRIMARY KEY, user_id TEXT NOT NULL, filename TEXT NOT NULL,
       temp INTEGER NOT NULL DEFAULT 1, created_at TEXT NOT NULL);
settings(key TEXT PRIMARY KEY, value TEXT NOT NULL);
CREATE INDEX idx_tx_user_date ON transactions(user_id, tanggal);
CREATE INDEX idx_tx_updated ON transactions(user_id, updated_at);
```

- [ ] **Step 1: Init repo & scaffold**

`cd /Users/fariz/projects/fariz/Z01 && git init` lalu `bun init backend` (atau tulis `package.json` manual). `tsconfig.json`: strict, `"jsx": "react-jsx"`, `"jsxImportSource": "hono/jsx"`. Root `.gitignore`: `node_modules/`, `backend/data/`, `backend/uploads/`, `backend/public/app.css`. Commit scaffold dulu.

- [ ] **Step 2: Tulis test failing**

`tests/db.test.ts`:

```ts
import { openDb } from "../src/db/db";
Deno.test; // hapus — pakai:
import { test } from "bun:test";
test("migrate membuat semua tabel", () => {
  const db = openDb(":memory:");
  const tables = db.query("SELECT name FROM sqlite_master WHERE type='table'").all().map(r => r.name);
  for (const t of ["users","sessions","categories","transactions","items","photos","settings"])
    if (!tables.includes(t)) throw new Error("missing " + t);
});
test("migrate idempotent", () => { const db = openDb(":memory:"); openDb; migrate(db) dua kali tanpa error });
```

- [ ] **Step 3: Run test → FAIL** — Run: `cd backend && bun test tests/db.test.ts` · Expected: fail (module not found)
- [ ] **Step 4: Implement** `openDb` + `migrate` (baca `schema.sql` via `import` query, eksekusi semua statement) + `createApp` skeleton + `src/index.tsx` (serve `Bun.env.PORT ?? 3000`)
- [ ] **Step 5: Run test → PASS** — Run: `bun test tests/db.test.ts` · Expected: 2 pass. Juga `bun run src/index.tsx` + `curl localhost:3000/healthz` → `{"ok":true}`
- [ ] **Step 6: Commit** — `feat: scaffold bun+hono, sqlite migration runner, schema`

---

### Task 2: Library rupiah & angka Indonesia

**Files:**
- Create: `src/lib/rupiah.ts` · Test: `tests/rupiah.test.ts`

**Interfaces:**
- Produces: `parseRupiah(input: string | null | undefined): number | null`, `formatRupiah(n: number): string`
- Aturan parsing: strip `Rp`/spasi/`rp`/`IDR`; buang suffix `,-`; jika ada titik dengan grup **tepat 3 digit** berulang (`\d{1,3}(\.\d{3})+`) → ribuan; selain itu titik/koma = desimal → `Math.round`. Bukan angka → `null`.

- [ ] **Step 1: Test failing** — cases WAJIB:

```ts
test("rupiah", () => {
  expect(parseRupiah("29.395")).toBe(29395);
  expect(parseRupiah("1.500.000")).toBe(1500000);
  expect(parseRupiah("Rp 50.000")).toBe(50000);
  expect(parseRupiah("29.395,-")).toBe(29395);
  expect(parseRupiah("19.99")).toBe(20);        // bukan 1999 — Review Focus #1
  expect(parseRupiah("12500")).toBe(12500);
  expect(parseRupiah("abc")).toBe(null);
  expect(parseRupiah(null)).toBe(null);
  expect(formatRupiah(2450000)).toBe("Rp 2.450.000");
});
```

- [ ] **Step 2: Run → FAIL** — `bun test tests/rupiah.test.ts`
- [ ] **Step 3: Implement** sesuai aturan di Interfaces
- [ ] **Step 4: Run → PASS** — `bun test tests/rupiah.test.ts`
- [ ] **Step 5: Commit** — `feat: parser & formatter rupiah format Indonesia`

---

### Task 3: Identitas — password, session, users, seed

**Files:**
- Create: `src/lib/auth.ts`, `src/services/users.ts` · Modify: `src/db/seed.ts` · Test: `tests/auth.test.ts`

**Interfaces:**
- Produces:
  - `hashPassword(plain: string): Promise<string>` (Bun.password, argon2id) / `verifyPassword(plain, hash): Promise<boolean>`
  - `createSession(db, userId): string` — token = `crypto.randomUUID()` hex ×2 (64 char), expires 180 hari; `getUserBySession(db, token): User | null` (cek `expires_at` + `users.active=1`; user nonaktif → null — Review Focus #3)
  - `User = {id, username, role, active}` (tanpa hash di tipe yang beredar)
  - `createUser(db, {username, password, role}): Promise<User>` (username unik, throw kalau ada)
  - `setUserActive(db, id, active)`, `resetPassword(db, id, newPassword)`, `changePassword(db, id, old, new): boolean` (false kalau old salah)
  - `seed(db)` sekarang juga insert **kategori global**: `out`: Makan, Transport, Tagihan, Belanja, Hiburan, Kesehatan, Lainnya; `in`: Gaji, Freelance, Hadiah, Lainnya
- Consumes: Task 1 (`openDb`, schema)

- [ ] **Step 1: Test failing** — cases: hash→verify roundtrip; verify salah → false; createSession→getUserBySession roundtrip; token kedaluwarsa (insert manual `expires_at` lampau) → null; **user active=0 → null**; createUser duplicate username → throw; changePassword wrong old → false; seed 2× → admin tetap 1, kategori 11; seed return adminPassword non-kosong
- [ ] **Step 2: Run → FAIL** — `bun test tests/auth.test.ts`
- [ ] **Step 3: Implement** `auth.ts` + `users.ts` + update `seed.ts`
- [ ] **Step 4: Run → PASS**
- [ ] **Step 5: Commit** — `feat: auth (argon2+session), users service, seed admin & kategori`

---

### Task 4: Service transaksi

**Files:**
- Create: `src/types.ts`, `src/services/transactions.ts` · Test: `tests/transactions.test.ts`

**Interfaces:**
- Produces (tipe wire — semua service return bentuk ini, API pass-through):

```ts
type ItemJSON = { nama: string; qty: number; unit_price: number; line_total: number | null };
type TransactionJSON = {
  id: string; arah: "in" | "out"; tanggal: string; amount: number;
  title: string | null; kategori_id: string | null; pihak: string | null;
  dompet: string | null; catatan: string | null; photo: string | null;
  source: "manual" | "scan"; deleted: boolean;
  created_at: string; updated_at: string; items: ItemJSON[];
};
type TxInput = Omit<TransactionJSON, "created_at" | "updated_at" | "deleted">; // id wajib dari client
```

- Fungsi: `upsertTx(db, userId, input: TxInput): "applied" | "stale"` — insert atau update; **LWW: jika row ada dan `input.updated_at`… ** — catatan: TxInput tidak punya updated_at? **Punya**: tambahkan `updated_at: string` ke TxInput (client Android yang set saat menyimpan; web set `new Date().toISOString()`); LWW: jika row ada dan `stored.updated_at >= input.updated_at` → `"stale"` tanpa menulis; selain itu tulis row + replace `items` (delete all + insert, `sort` = index)
  - `softDeleteTx(db, userId, id, updatedAt): "applied" | "stale"` — set `deleted=1` LWW
  - `getTx(db, userId, id): TransactionJSON | null` — **null kalau bukan milik user**, termasuk yang deleted (butuh untuk edit tombstone di Android)
  - `listByMonth(db, userId, month): TransactionJSON[]` — `tanggal LIKE 'YYYY-MM%'`, `deleted=0`, urut tanggal desc lalu created_at desc
  - `monthSummary(db, userId, month): {keluar: number; masuk: number}` — **deleted=0 excluded** (Review Focus #5)
  - `listDompet(db, userId): string[]` — `SELECT DISTINCT dompet` user sendiri, deleted=0
  - `changedSince(db, userId, sinceIso): TransactionJSON[]` — `updated_at > since`, **termasuk deleted** (tombstone)
- [ ] **Step 1: Test failing** — cases: upsert insert→read back (items, semua field); upsert update (items replace); **upsert dengan updated_at lebih tua → "stale", data tak berubah**; **getTx user lain → null**; listByMonth user lain → kosong; softDelete → getTx masih ada (deleted), listByMonth kosong, summary nol; **changedSince mengembalikan tombstone deleted**; listDompet distinct; transaksi 31 Des 2026 muncul di month `2026-12` (bukan 2027) — string compare, no timezone math
- [ ] **Step 2: Run → FAIL** — `bun test tests/transactions.test.ts`
- [ ] **Step 3: Implement** (row → TransactionJSON mapper; semua WHERE selalu `user_id = ?`)
- [ ] **Step 4: Run → PASS**
- [ ] **Step 5: Commit** — `feat: transaction service (upsert LWW, soft delete, month list/summary, dompet)`

---

### Task 5: Service kategori

**Files:**
- Create: `src/services/categories.ts` · Test: `tests/categories.test.ts`

**Interfaces:**
- Produces: `Category = {id, arah, nama, icon: string|null, mine: boolean}`;
  `listCategories(db, userId, arah): Category[]` — global (`user_id IS NULL`) + milik user, urut nama; `createUserCategory(db, userId, {arah, nama}): Category` (throw kalau duplikat dengan global/milik sendiri); `renameGlobalCategory(db, id, nama)` (hanya global — user_id IS NOT NULL → throw); `deleteCategory(db, userId, id)` (hanya milik user; global → throw). **Rename global tidak menyentuh transactions** (kategori_id tetap) — efek rekap ikut otomatis karena join by id (spec §6).
- [ ] **Step 1: Test failing** — list merge global+user; createUserCategory duplikat nama global → throw; renameGlobal mengubah list; rename kategori user → throw; delete user category ok, delete global → throw
- [ ] **Step 2: Run → FAIL** · **Step 3: Implement** · **Step 4: Run → PASS** (per task sebelumnya)
- [ ] **Step 5: Commit** — `feat: category service (global+user merge, rename, ownership rules)`

---

### Task 6: API auth routes & middleware

**Files:**
- Create: `src/routes/api.auth.ts` · Modify: `src/app.tsx` (pasang middleware + route) · Test: `tests/api.auth.test.ts`

**Interfaces:**
- Consumes: Task 3 (`createSession`, `getUserBySession`, `changePassword`)
- Produces (pola yang dipakai semua route API):
  - Middleware bearer: header `Authorization: Bearer <token>` → `c.set('user', User)`; invalid/missing → `401 {"error":"unauthorized"}`. Semua route `/api/*` kecuali `/api/auth/login` memakainya.
  - `POST /api/auth/login` body `{username, password}` → `200 {token, user:{id, username, role}}` | `401 {"error":"invalid"}`
  - `POST /api/auth/change-password` body `{oldPassword, newPassword}` → `204` | `400`
  - Test helper: `mkApp()` = `openDb(':memory:')` + `seed` + `createApp({db})`; `login(app, 'admin', pw)` → token; `req(app, path, {token, method, json})` → Response
- [ ] **Step 1: Test failing** — login benar → 200 + token; login salah → 401; route proteksi tanpa token → 401; **token user yang kemudian dinonaktifkan → 401** (Review Focus #3); change-password sukses + login dengan password baru
- [ ] **Step 2: Run → FAIL** · **Step 3: Implement** (middleware + routes, zod untuk body) · **Step 4: Run → PASS**
- [ ] **Step 5: Commit** — `feat: api auth (bearer middleware, login, change password)`

---

### Task 7: REST transaksi/kategori/dompet

**Files:**
- Create: `src/routes/api.tx.ts` · Modify: `src/app.tsx` · Test: `tests/api.tx.test.ts`

**Interfaces:**
- Consumes: Task 4 (`upsertTx`, `getTx`, `listByMonth`, `monthSummary`, `softDeleteTx`, `listDompet`), Task 5, Task 6 pattern (`mkApp`, `req`)
- Produces:
  - `GET /api/transactions?month=YYYY-MM` → `{transactions: TransactionJSON[], summary: {keluar, masuk}}`
  - `POST /api/transactions` body TxInput → `{transaction: TransactionJSON}` (upsert, 200 juga untuk update — client Android pakai ini untuk push per-record; **catat status stale di response: `{transaction, stale: boolean}`**)
  - `GET /api/transactions/:id` → `{transaction}` | 404 (termasuk milik user lain — Review Focus #3)
  - `DELETE /api/transactions/:id` body `{updated_at}` → `{stale: boolean}` (soft delete)
  - `GET /api/categories?arah=in|out` → `{categories}`; `POST /api/categories` body `{arah, nama}` → `{category}`
  - `GET /api/dompet` → `{dompet: string[]}`
  - Validasi zod: `amount` int ≥ 0, `tanggal` regex `^\d{4}-\d{2}-\d{2}$`, `arah`/`source` enum, `items[].qty` number > 0, `unit_price` int ≥ 0; invalid → `400 {"error": "<field>: <pesan>"}`
- [ ] **Step 1: Test failing** — happy path CRUD via HTTP; id user lain → 404; tanpa auth → 401; body invalid (amount negatif, tanggal "kemarin") → 400; kategori user dibuat dua kali nama sama → 400
- [ ] **Step 2: Run → FAIL** · **Step 3: Implement** · **Step 4: Run → PASS**
- [ ] **Step 5: Commit** — `feat: rest endpoints transaksi, kategori, dompet`

---

### Task 8: Sync pull/push (Android offline)

**Files:**
- Modify: `src/routes/api.tx.ts` · Test: `tests/api.sync.test.ts`

**Interfaces:**
- Produces:
  - `GET /api/sync/pull?since=<iso>&limit=500` → `{transactions: TransactionJSON[], serverTime: <iso>}` — `changedSince` user; tanpa `since` → semua row (first sync). `serverTime` = clock sekarang, client pakai sebagai `since` berikutnya.
  - `POST /api/sync/push` body `{ops: Array<{op:"upsert", transaction: TxInput} | {op:"delete", id, updated_at}>}` → `{results: Array<{id, status:"applied"|"stale"}>, serverTime}` — iterasi ops via service (LWW per record); max 500 ops → 400
- [ ] **Step 1: Test failing** — push 2 upsert + 1 delete → applied semua, pull mengembalikan 3 (2 hidup + 1 tombstone deleted); **push dengan updated_at tua vs row baru → "stale"** (Review Focus #4); pull sejak serverTime kedua → hanya yang berubah; limit > 500 → 400
- [ ] **Step 2: Run → FAIL** · **Step 3: Implement** · **Step 4: Run → PASS**
- [ ] **Step 5: Commit** — `feat: sync pull/push dengan last-write-wins & tombstone`

---

### Task 9: AI client 9Router + service scan

**Files:**
- Create: `src/ai/nine-router.ts`, `src/services/scan.ts` · Test: `tests/scan.test.ts`

**Interfaces:**
- Produces:
  ```ts
  type RawReceipt = { merchant: string|null; tanggal: string|null; total: number|null;
                      metode_bayar: string|null; items: {nama:string; qty:number; unit_price:number; line_total:number|null}[] };
  type AiClient = { extract(photo: Buffer, mime: string): Promise<RawReceipt | null> }; // null = gagal
  type ScanResult = { draft: RawReceipt & {arah: "out"}; photoId: string; warnings: string[] };
  class NineRouterAi implements AiClient // reads settings ai_base_url/ai_api_key/ai_model
  scanReceipt(ctx: {db, userId, photo: Buffer, mime, ai: AiClient, now: Date}): Promise<ScanResult>
  ```
  - `scanReceipt` menyimpan foto ke `photos` (temp=1, file `uploads/<id>.<ext>`), cek settings: **belum dikonfigurasi → ScanResult draft kosong + warning `"AI belum dikonfigurasi"` (bukan error)**; rate limit **20 scan/jam/user** (in-memory `Map<userId,{count,windowStart}>`, window ganti tiap jam, injectable `now`) → warning `"Terlalu banyak scan, coba lagi nanti"` + tetap return draft+photoId
  - Panggil AI, validasi zod `RawReceipt`; **gagal → retry 1x → masih gagal → draft kosong + warning `"AI gagal membaca struk"`** (Review Focus #2 — jangan pernah throw ke caller)
  - `scanReceipt` juga jalankan **sweep**: hapus foto temp > 24 jam (file + row) — pakai `now`
  - Prompt (exact copy, dipasang di `NineRouterAi`):
    > "Kamu parser struk Indonesia. Baca foto struk dan jawab HANYA JSON valid tanpa markdown: {"merchant":string|null,"tanggal":"YYYY-MM-DD"|null,"total":number|null,"metode_bayar":string|null,"items":[{"nama":string,"qty":number,"unit_price":number,"line_total":number|null}]}. total = TOTAL struk termasuk diskon/PPN/pembulatan, dalam rupiah utuh tanpa titik. items = [] kalau struk tidak punya rincian (struk QRIS/e-wallet/transfer). metode_bayar contoh: TUNAI/QRIS/GOPAY/DANA/DEBIT. Field tidak ada → null. Jangan mengarang nilai."
  - Request: OpenAI-compatible `POST <ai_base_url>/chat/completions`, `messages` dengan content text prompt + image_url `data:<mime>;base64,<photo>`, timeout 25s (AbortController), response di-strip markdown fence lalu JSON.parse
- [ ] **Step 1: Test failing** — fake AiClient sukses → draft sesuai + photoId + temp file ada; **fake throw/garbage 2× → fallback draft kosong + warning, TIDAK throw**; fake gagal 1x sukses 1x → sukses (retry); settings kosong → warning konfigurasi; rate limit jam penuh → warning ke-21; sweep: insert photo temp `created_at` 25 jam lalu → file+row hilang; foto temp segar tetap ada
- [ ] **Step 2: Run → FAIL** · **Step 3: Implement** · **Step 4: Run → PASS**
- [ ] **Step 5: Commit** — `feat: scan service (9router client, retry, fallback, rate limit, ttl sweep)`

---

### Task 10: Endpoint scan + penyajian foto

**Files:**
- Create: `src/routes/api.scan.ts`, `src/routes/photos.ts` · Modify: `src/app.tsx`, `src/services/transactions.ts` · Test: `tests/api.scan.test.ts`

**Interfaces:**
- Consumes: Task 9 (`scanReceipt`), Task 4
- Produces:
  - `POST /api/scan` multipart field `photo` → `{draft, photoId, warnings}`; >10MB → 400
  - Saat simpan transaksi (upsert) dengan `photo: photoId`: **validasi photo milik user** lalu `temp=0`; photoId invalid → 400
  - `GET /photo/:id` → stream file | 404 (auth wajib; **id milik user lain → 404** — Review Focus #3; mime dari extension, `Content-Disposition inline`)
- [ ] **Step 1: Test failing** — scan via `app.request` dengan FormData foto fake → 200 draft; simpan transaksi dengan photoId → GET /photo/:id 200 owner, **404 user lain**; photoId orang lain di upsert → 400
- [ ] **Step 2: Run → FAIL** · **Step 3: Implement** · **Step 4: Run → PASS**
- [ ] **Step 5: Commit** — `feat: scan & photo endpoints (temp→permanent, auth-scoped serving)`

---

### Task 11: Web shell — layout, login, sesi cookie

**Files:**
- Create: `src/views/layout.tsx`, `src/routes/web.tsx` (login/logout dulu), `src/styles.css`, `public/htmx.min.js` · Modify: `src/app.tsx` · Test: `tests/web.auth.test.ts`

**Interfaces:**
- Produces: `Layout({title, user?, children})` — html dasar + `<script src="/htmx.min.js">` + `<link href="/app.css">`; middleware web session: cookie `wangku_session` (HttpOnly, SameSite=Lax, expiry 30 hari) → sama sessions table; web route tanpa login → redirect `/login`.
  - `GET /login` (halaman form), `POST /login` (form-encoded; benar → cookie + redirect `/`; salah → tampil error "Username atau password salah"), `POST /logout` → hapus session row + redirect login.
  - htmx: `curl -L https://unpkg.com/htmx.org@2.0.4/dist/htmx.min.js -o backend/public/htmx.min.js`
  - Tailwind: `bun add -d tailwindcss@^3` + script `"css": "tailwindcss -w -i src/styles.css -o public/app.css"` (`styles.css`: `@tailwind base/components/utilities` minimal); build sekali `bun run css`
- [ ] **Step 1: Test failing** — GET / tanpa login → 302 ke /login; POST /login benar → 302 ke / + Set-Cookie; salah → 200 berisi "salah"; dengan cookie → GET / 200 (sementara halaman kosong "Wangku"); logout → / kembali 302
- [ ] **Step 2: Run → FAIL** · **Step 3: Implement** · **Step 4: Run → PASS**
- [ ] **Step 5: Commit** — `feat: web shell (layout, tailwind, htmx, login session cookie)`

---

### Task 12: Web home — summary bulan + list per hari + navigasi bulan

**Files:**
- Create: `src/views/home.tsx` · Modify: `src/routes/web.tsx` · Test: `tests/web.home.test.ts`

**Interfaces:**
- Consumes: Task 4 (`listByMonth`, `monthSummary`)
- Produces: `GET /?month=YYYY-MM` (default bulan sekarang, pakai clock inject) — header `‹ NOVEMBER 2026 ›` link ke `?month=2026-10` / `?month=2026-12` (**Dec 2026 → Jan 2027 benar**), angka besar keluar/masuk (formatRupiah), list grup per hari (`tanggal` sama) label "Hari ini"/"Kemarin"/tanggal, tiap baris: title fallback (`title → pihak → kategori` — spec §16.12; cari nama kategori via join di view query), jumlah, badge arah; link edit `GET /trx/:id/edit`; tombol hapus `POST /trx/:id/delete` (htmx confirm + hapus baris); tombol `+` (FAB/link "Catat") → `/baru`.
- [ ] **Step 1: Test failing** — login + isi 3 transaksi (2 hari beda, 1 deleted) via service → GET / berisi `Rp` angka summary benar, **angka transaksi deleted TIDAK muncul**, grup 2 hari muncul (substring tanggal), link bulan prev/next benar (termasuk 2026-12 → 2027-01), title fallback: transaksi tanpa title/pihak tapi ada kategori → nama kategori muncul
- [ ] **Step 2: Run → FAIL** · **Step 3: Implement** · **Step 4: Run → PASS**
- [ ] **Step 5: Commit** — `feat: web home (month nav, summary, per-day list, delete)`

---

### Task 13: Web form — satu form, create/edit, rincian opsional

**Files:**
- Create: `src/views/form.tsx` · Modify: `src/routes/web.tsx` · Test: `tests/web.form.test.ts`

**Interfaces:**
- Consumes: Task 4 (`upsertTx`, `getTx`), Task 5 (`listCategories`), Task 10 (photo attach)
- Produces: `GET /baru` (form kosong, arah=out, source=manual) dan `GET /trx/:id/edit` (form terisi) — **satu partial yang sama** (spec §7): toggle arah (radio masuk/keluar, ubah label "Toko"↔"Dari siapa"), tanggal (input date), amount, kategori (select dari listCategories per arah + opsi "Lainnya" + input tambah baru), pihak, dompet (input + `<datalist>` dari listDompet), title, catatan, items repeater (nama/qty/unit_price, tombol "Tambah item" htmx append row), foto (existing photo preview bila ada). Submit `POST /trx` / `POST /trx/:id` (form-encoded, items encoded `items[0][nama]` dst., server parse manual) → redirect `/` ; validasi server sama dengan API (400 halaman error sederhana).
  - **Auto-sum amount**: inline `<script>` kecil — saat qty/harga item berubah, set `amount` = Σ `line_total ?? qty*unit_price` **hanya jika user belum edit amount manual** (flag `data-manual`). Tidak di-unit-test (JS browser); sebut di README.
- [ ] **Step 1: Test failing** — GET /baru berisi label "Toko" & tombol "Simpan"; toggle arah "in" → label "Dari siapa" (substring "Dari siapa" ada di markup kedua state — cek via kedua render partial); POST /trx dengan form items → db row + items benar + redirect; POST /trx/:id edit amount → berubah; edit transaksi user lain → 404
- [ ] **Step 2: Run → FAIL** · **Step 3: Implement** · **Step 4: Run → PASS**
- [ ] **Step 5: Commit** — `feat: web transaction form (dual purpose create/edit, items repeater, auto-sum)`

---

### Task 14: Web scan & rekap

**Files:**
- Create: `src/views/scan.tsx`, `src/views/rekap.tsx` · Modify: `src/routes/web.tsx` · Test: `tests/web.scanrekap.test.ts`

**Interfaces:**
- Consumes: Task 9/10 (`scanReceipt`), Task 5
- Produces: `GET /scan` — halaman upload foto → `POST /scan-upload` (htmx) → respons = **partial form Task 13 terisi draft** (merchant→pihak, total→amount, tanggal, metode_bayar→dompet, items, arah default out, source=scan, hidden photoId) + warnings list; submit form → jalur POST /trx biasa dengan `source=scan` & photo → foto jadi permanen (Task 10). `GET /rekap?month=` — tabel pengeluaran per kategori (nama, jumlah, %) + pemasukan per kategori + tren 6 bulan terakhir (mini tabel angka keluar/bulan — tanpa library chart).
- [ ] **Step 1: Test failing** — POST /scan-upload dengan fake AiClient (inject via createApp opts) → HTML berisi nilai draft (pihak, amount) + warnings; AI gagal → form kosong + warning muncul (fallback, bukan 500) — Review Focus #2; GET /rekap dengan data → angka kategori benar, transaksi deleted excluded
- [ ] **Step 2: Run → FAIL** · **Step 3: Implement** · **Step 4: Run → PASS**
- [ ] **Step 5: Commit** — `feat: web scan prefill & rekap kategori + tren`

---

### Task 15: Admin panel

**Files:**
- Create: `src/views/admin.tsx`, `src/routes/admin.tsx` · Test: `tests/admin.test.ts`

**Interfaces:**
- Consumes: Task 3 (`createUser`, `setUserActive`, `resetPassword`), Task 5 (`renameGlobalCategory`), Task 9 (settings), Task 6 pattern
- Produces: middleware `/admin/*` → role admin else 403; `GET /admin` (ringkasan: jumlah user, jumlah transaksi 30 hari, jumlah scan 30 hari — agregat ringan saja, spec §11); `GET /admin/users` + `POST /admin/users` (username+password → user baru) + `POST /admin/users/:id/disable|enable` + `POST /admin/users/:id/reset-password` (password baru ditampilkan sekali); `GET /admin/kategori` + `POST /admin/kategori` (tambah global) + `POST /admin/kategori/:id` (rename global); `GET /admin/settings` (base URL, model terlihat; **api key: input kosong = biarkan, isi = ganti; tidak pernah dirender balik**) + `POST /admin/settings`; `GET /unduh` (halaman unduh APK, requires login) + `POST /admin/apk` (upload file, simpan `uploads/apk/wangku.apk`, tulis `settings apk_filename`), `GET /unduh/apk` → stream.
- [ ] **Step 1: Test failing** — non-admin → 403; buat user via POST → login user baru bisa; disable → login 401; reset password → login password baru; rename kategori global → list API berubah; settings: set 3 key → `db` berisi (get via settings read), halaman **tidak berisi nilai api key** (assert substring key tidak ada di HTML); upload apk → GET /unduh/apk 200
- [ ] **Step 2: Run → FAIL** · **Step 3: Implement** · **Step 4: Run → PASS**
- [ ] **Step 5: Commit** — `feat: admin panel (users, kategori, ai settings, apk upload)`

---

### Task 16: Deploy, backup, README

**Files:**
- Create: `README.md`, `scripts/backup.sh`, `backend/ecosystem.config.json` (atau unit systemd — pilih satu, catat di README) · Modify: `src/index.tsx` (print admin password saat seed pertama, DATA_DIR env)

**Interfaces:**
- Produces: README (id-ID): cara jalankan dev (`bun run dev` + `bun run css`), env (`DATA_DIR`, `PORT`), deploy VPS (build, reverse proxy contoh Caddy/nginx, HTTPS), restore backup, ganti password admin, kompresi foto di client Android (catatan Plan 2), auto-sum note, struktur repo. `scripts/backup.sh`: `sqlite3 data/wangku.sqlite ".backup backup/wangku-$(date +%F).sqlite"` + tar `uploads/` (excluding temp), cron contoh. `DATA_DIR` default `./data` (Task 1 sudah) — pastikan `uploads/` mengikuti DATA_DIR juga.
- [ ] **Step 1: Verifikasi** — `bun test` semua file pass; `bun run src/index.tsx` dari folder bersih (`DATA_DIR=/tmp/wangku-test`) → print admin password, `curl /healthz` ok; jalankan `bash scripts/backup.sh` → file backup ada; restore ke DB baru → app jalan
- [ ] **Step 2: Commit** — `chore: deploy docs, backup script, data dir config`

---

## Self-Review (hasil pemeriksaan)

- **Spec coverage**: §5 stack ✓ (T1), §6 data model ✓ (T1 schema, T4-5 service), §7 form 3 pintu ✓ (T13, T14), §8 pipeline scan ✓ (T9-10, spike latency = catatan Plan 2/Android: ukur di device nyata), §9 home/navigasi bulan/rekap/detail ✓ (T12-14), §10 sync ✓ (T8), §11 auth/scoping ✓ (T3, T6, review focus #3), §12 deploy/backup/APK ✓ (T15-16), §9 admin ✓ (T15). Web fallback scan ✓ (T14). Password lifecycle ✓ (T3, T15). Foto offline queue — client-side (Plan 2), server contract `photo` di TxInput ✓.
- **Proportion**: rencana ≈ 2× spec — wajar untuk 16 task bertest penuh; tidak men-transkrip body (setiap langkah tinggal 1 implementasi wajar).
- **Type consistency**: `TransactionJSON`/`TxInput` dipakai lintas T4→T7→T8→T12-14 ✓; `ScanResult`/`AiClient` T9→T10→T14 ✓; `mkApp`/`req` T6→T7-8, T10-15 ✓.
- **Review Focus** ke-5 semuanya punya test di task pemiliknya ✓.
