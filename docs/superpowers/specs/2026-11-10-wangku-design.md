# Wangku — Desain Produk & Sistem v1

Tanggal: 2026-11-10 · Status: final (menunggu persetujuan pemilik)

## 1. Intent — kenapa aplikasi ini ada

Wangku adalah aplikasi **pencatat keuangan pribadi berbasis server**, untuk kalangan kecil (kenalan pemilik, < ~20 orang), tidak dipublikasikan ke Play Store. Fokus utamanya: **kecepatan dan intuitif** — mencatat transaksi harusnya < 10 detik, dan membuka aplikasi harus langsung menjawab "bulan ini sudah keluar berapa".

Kekuatan pembeda (power): **foto struk → OCR + AI → form terisi otomatis**. Struk apa pun (minimarket, QRIS, e-wallet, warung), bukan khusus belanja rumah tangga. Input manual tetap first-class karena banyak transaksi tidak punya struk.

Sifat **general purpose**: mencatat pemasukan dan pengeluaran, bukan hanya belanja. Nama dan model data tidak mengunci ke "pengeluaran pribadi" — kalau nanti dipakai banyak orang, jalur kolaborasi (kas bersama) tetap terbuka, tapi itu bukan v1.

## 2. Goals v1

- Mencatat pemasukan & pengeluaran, general purpose
- **Satu form transaksi** dengan dua pintu: manual (kosong) & scan struk (AI pre-fill) — di mata user keduanya sama
- Scan struk: user **selalu review** hasil AI sebelum tersimpan (form = layar review)
- **Edit & hapus transaksi** — masuk v1 (hasil AI kadang salah baca; salah input pasti terjadi)
- Home menjawab instan "bulan ini keluar berapa", dengan **navigasi bulan** untuk melihat bulan-bulan sebelumnya
- Rekap per kategori + tren bulanan (halaman terpisah, bukan home)
- Android app (Kotlin + Compose, APK side-load, offline-first) + web fallback + admin panel
- Multi-user kecil; data tiap user terisolasi; akun dibuat manual oleh admin

## 3. Non-goals v1

- Play Store / App Store / iOS
- Kolaborasi / kas bersama / sharing antar user
- Saldo otomatis per dompet — v1: dompet/metode bayar cukup **field label biasa** (jalur upgrade ke entitas ber-saldo tetap mulus karena field sudah ada)
- Budget / target nabung
- Multi-currency — IDR saja
- Bank sync / import statement
- Offline penuh di web (web fallback = online)

## 4. Anti-goals (gagal walau secara teknis jalan)

- Input yang lambat/berlangkah banyak — kalau mencatat manual butuh > ~10 detik dari buka app, ini gagal
- Dua mental model input (user harus belajar "cara scan" berbeda dari "cara manual")
- AI menyimpan transaksi tanpa review user
- Salah input tidak bisa dibenerin (karena itu edit/hapus masuk v1)
- Total rekap yang tidak cocok dengan struk fisik — total ≠ jumlah item karena diskon/PPN/pembulatan harus ditangani dengan benar (lihat §6)
- Admin panel yang memberatkan — pemilik harus bisa memprovision akun baru < 1 menit

## 5. Komponen sistem & stack

```
Android (Kotlin + Compose, offline-first, local DB)
        │  REST + JSON, auth token
        ▼
Backend Wangku ── satu proses Bun + Hono ──┬── Web fallback (server-rendered JSX + htmx)
        │                                   ├── Admin panel (sama proses, role admin)
        │                                   └── REST API untuk Android
        ├── SQLite (satu file) + folder foto struk
        └── AI proxy → 9Router (URL milik pemilik) untuk OCR + parsing struk
```

| Bagian | Pilihan | Kenapa |
|---|---|---|
| Android | **Kotlin + Jetpack Compose** | APK kecil (~3–6 MB minified), performa native, feel intuitive. Distribusi APK langsung. Desain: M3 di-re-theme + komponen kustom untuk bagian yang sering dilihat (level 1–3, bukan full custom design system) |
| Web + API + Admin | **Hono + hono/jsx + htmx + Tailwind** | Server-rendered ala Blade (cocok dengan insting Laravel pemilik), satu proses, footprint kecil. Portabel: jalan di Bun, bisa turun ke Node |
| Runtime | **Bun** | Startup instan, satu binary toolchain. Hono portable jadi bukan lock-in |
| Database | **SQLite** | Skala kecil, backup = copy file, zero-ops |
| AI/OCR | **9Router via URL** (milik pemilik) | Dipanggil **dari server**, bukan dari device — API key tidak pernah masuk APK |
| Auth | Token bearer (Android) + session cookie (web) | User sedikit; akun dibuat manual di admin. *(my call)* |
| Hosting | VPS kecil + reverse proxy + HTTPS | *(my call, default)* |
| Distribusi APK | Halaman unduhan di server | *(my call)* |

**Posisi web fallback** (keputusan pemilik): web adalah **jalur darurat** — dipakai kalau Android tidak di tangan, bukan alat kerja rutin. Konsekuensi: sinkronisasi Android boleh sederhana (§10), dan web tidak perlu dioptimalkan untuk input cepat massal.

## 6. Data model

Satu jenis record dengan **arah**; sub-item opsional.

**Transaction**
| Field | Wajib? | Catatan |
|---|---|---|
| `id` | ✓ | UUID client-generated (biar offline-first & sync gampang) |
| `user_id` | ✓ | Isolasi data per user; semua query selalu scoped |
| `arah` | ✓ | `in` (pemasukan) / `out` (pengeluaran) |
| `tanggal` | ✓ | |
| `amount` | ✓ | **Authoritative** — satu-satunya sumber untuk rekap/analitik. Tidak pernah auto-derived |
| `title` | – | Opsional. Display fallback: `title → pihak → kategori` |
| `kategori_id` | – | FK ke tabel Category. Daftar kategori **per arah** (keluar: makan, transport, tagihan…; masuk: gaji, freelance…). Default "Lainnya". Kategori adalah relasi, bukan string bebas — rename kategori oleh admin berlaku juga ke transaksi lama. User bisa menambah kategori sendiri langsung dari picker form. *(my call: opsional demi kecepatan input)* |
| `pihak` | – | Generalisasi "toko": label-nya kondisional per arah — keluar = "Toko", masuk = "Dari siapa". Opsional |
| `dompet` | – | Label bebas (Tunai/GoPay/BCA/…), input free-text dengan saran dari riwayat user sendiri. Bukan entitas ber-saldo di v1 |
| `catatan` | – | Panjang, opsional. **Beda peran dari title** — baru terlihat di detail |
| `photo` | – | Foto struk, opsional, disimpan di filesystem server; di device hidup sebagai file lokal sampai sync |
| `source` | ✓ | `manual` / `scan` — ditentukan oleh **pintu yang dipakai user**, bukan hasil akhirnya: buka form kosong = `manual`; masuk lewat pintu foto struk = `scan` (meski AI gagal dan user mengisi manual dengan foto terlampir). Statistik admin jujur menghitung pemakaian fitur scan. *(my call)* |
| `deleted` | – | Soft-delete/tombstone untuk sync delete antar device |
| `created_at` / `updated_at` | ✓ | `updated_at` diperlukan untuk last-write-wins (§10) |
| `items[]` | – | Lihat bawah |

**TransactionItem** (0..n, opsional, murni rincian)
| Field | Catatan |
|---|---|
| `nama` | Nama item ter-normalisasi hasil AI ("AQUA BOTL 600ML" → "Aqua 600ml") |
| `qty` | |
| `unit_price` | |
| `line_total` | Nullable: dari struk kalau ada; kalau tidak, `qty × unit_price`. Di struk, `line_total` bisa ≠ `qty × unit_price` (diskon baris) |

**Category**
| Field | Catatan |
|---|---|
| `id`, `user_id` | Kategori global (admin) vs kategori user — keduanya di tabel sama; kategori admin dipakai bersama, kategori user miliknya sendiri |
| `arah` | `in` / `out` — daftar kategori berbeda per arah |
| `nama` | |
| `icon/warna` | Opsional, untuk UI *(my call: nice-to-have, bisa jatuh ke builder)* |

**Aturan penting:**

1. `amount` = total struk (sudah termasuk diskon/PPN/pembulatan), **bukan** jumlah item. Ini sumber kebenaran rekap.
2. `sum(items)` boleh ≠ `amount` — di UI cukup hint halus ("rincian tidak jumlah ke total"), **tidak memblok**. Mismatch kadang disengaja.
3. Scan struk menghasilkan items **kalau strukturnya ada** — struk belanja (minimarket/warung) punya baris item; struk QRIS/e-wallet/transfer sering tidak punya, dan itu valid (items 0..n, tetap transaksi sah).
4. Tidak ada kategori per item di v1 (dulu sempat diusulkan; ditunda demi kesederhanaan). *(my call)*

## 7. Form transaksi — satu form, dua pintu, tiga peran

```
FORM TRANSAKSI (satu-satunya tempat input)
├── arah (toggle) · tanggal · amount · kategori · pihak · dompet · title · catatan
└── [rincian opsional, expandable] items: nama · qty · harga satuan

Pintu 1: buka form kosong → isi manual → simpan
Pintu 2: foto struk → AI isi form otomatis → form-nya jadi layar review → edit bila perlu → simpan
Pintu 3: tap transaksi (dari list) → form terisi data lama → edit → simpan
```

- Tidak ada layar review terpisah: form yang terisi AI **adalah** review screen. Prinsip "user review dulu" terpenuhi otomatis.
- Hasil AI selalu bisa ditimpa bebas oleh user sebelum simpan.
- `amount` di-auto-sum dari items sebagai **default** saat user menambah items manual — tetap bisa ditimpa.
- **Hapus**: dari detail transaksi, dengan konfirmasi. Soft-delete + tombstone (§10).
- Form edit = form yang sama (reuse), bukan layar terpisah.

## 8. Pipeline scan struk (server-side)

1. Client upload foto (multipart) → backend simpan file sementara.
2. Backend panggil 9Router (base URL + key + model dari admin settings) dengan foto + prompt parsing → JSON terstruktur:
   `{ merchant, tanggal, total, metode_bayar, items: [{nama, qty, unit_price, line_total}] }`
3. Normalisasi di server: nama item disederhanakan, format angka Indonesia (titik ribuan, `2x12.500`) diparse ke integer rupiah.
4. Draf dikirim balik ke client → prefill form (pintu 2) → user simpan sebagai transaksi biasa (`source=scan`, foto dilampirkan).

**Mapping hasil AI → field transaksi** *(my call)*:
- `merchant` → `pihak` (bukan title — title tetap kosong, fallback display akan menunjukkan pihak)
- `tanggal` → `tanggal`
- `total` → `amount`
- `metode_bayar` → `dompet` (free-text, dinormalisasi ke kapital konsisten)
- `items[]` → `items[]` (kalau struk tidak punya baris item → kosong, tidak error)
- **`arah` tidak dideteksi AI** — default `out` saat scan (mayoritas struk yang difoto = belanja/pengeluaran), tapi toggle arah tetap terlihat di form jadi user bisa ubah untuk struk pembayaran yang diterima. *(my call)*

Ketahanan:

- **Kalau AI gagal / parsing error**: form manual terbuka dengan foto tetap terlampir — bukan dead-end. *(my call: wajib ada)*
- API key 9Router tidak pernah dikirim ke device.
- Rate limit ringan di endpoint scan (guard biaya AI). *(my call)*
- Parsing contract (schema JSON di atas) dijaga dengan unit test; angka Rupiah & format Indonesia juga di-unit-test.
- Output LLM non-deterministik → validasi schema + satu retry terbatas + fallback ke form manual adalah desain eksplisit, bukan kebetalan. *(my call)*
- **Foto saat offline**: user bisa simpan transaksi dengan foto saat offline — transaksi + foto masuk antrian sync (outbox), foto di-upload saat online; record tetap tersimpan lokal dengan referensi file lokal.
- **File sementara draft scan**: di-tag dengan TTL panjang (mis. 24 jam) dan diikat ke draft, tidak di-cleanup sebelum user selesai review. *(my call)*
- **Spike di awal proyek**: ukur latency nyata 9Router (upload foto + vision model) — kriteria "scan < 30 detik" harus dibuktikan, bukan diasumsikan. Kalau lambat: kompresi foto agresif / pilihan model / UX loading yang jujur.

Konteks riset: struk Indonesia strukturnya konsisten (header toko → item `NAMAXQTY xHARGA` → subtotal/PPN/total → tunai/kembali). Referensi: dataset CORD (clovaai/cord), parser struk Indonesia open-source (regex `1x9500`, separator ribuan titik).

## 9. Layar & output

**Home (Android & web):**
```
‹ NOVEMBER ›          ← navigasi bulan: panah/swipe ganti bulan
Rp 2.450.000   keluar bulan ini   ← angka besar, jawaban instan
Rp 5.100.000   masuk              ← kecil, konteks

[list transaksi bulan yang sedang dibuka, grup per hari]
   → tap = detail → edit (form) / hapus (konfirmasi)
[ + ]  tombol input selalu dalam jangkauan jempol
```

- Navigasi bulan **di home** (keputusan pemilik): bulan berjalan jadi default; panah/swipe membuka bulan sebelumnya; angka besar + list mengikuti bulan yang dibuka. Tidak perlu halaman riwayat terpisah.
- Grup transaksi per hari, urut terbaru dulu.

**Rekap (halaman terpisah):** pengeluaran per kategori (dan pemasukan per kategori), tren bulanan sederhana. Tidak ada di home.

**Detail transaksi:** semua field + items + foto struk (zoom). Aksi: edit, hapus.

**Web fallback:** fungsi jalurnya identik dengan Android (list, navigasi bulan, form + scan via upload foto, edit/hapus, rekap) — server-rendered htmx. Karena posisinya jalur darurat, tidak perlu dioptimalkan lebih dari itu.

**Admin panel** (server-rendered, role admin):
- User management: buat user (username + password awal disetel admin), nonaktifkan user, reset password, reset token — provisioning manual < 1 menit
- User bisa ganti password sendiri dari web/app; lupa password → admin reset. Tidak ada self-signup, tidak ada alur email reset. *(my call)*
- Kelola daftar kategori global (per arah); kategori user dikelola user sendiri di picker form
- Settings 9Router: base URL, API key, model
- Statistik ringan opsional (jumlah transaksi, pemakaian scan per user)

## 10. Sync Android (offline-first)

- Local DB (Room **atau** SQLDelight — pilih satu, konsisten; diserahkan ke builder) sebagai primary store di device.
- Transaksi dibuat offline dengan UUID client-generated, masuk outbox queue, sync ke API saat online.
- Operasi yang di-sync: **create, update, delete** — delete = soft-delete + tombstone (§6), supaya perangkat lain tahu record itu sudah dihapus, bukan "belum ter-sync".
- Konflik: **last-write-wins per record** memakai `updated_at`. Wajar untuk skala ini — web cuma jalur darurat, asumsi 1 user = 1 device utama. *(my call)*
- **Pull**: karena web jarang dipakai untuk menulis, pull dibuat sederhana: saat app dibuka/online, tarik delta sejak `updated_at` terakhir yang diketahui device (atau full refetch ringan kalau device baru) — tidak perlu infra delta-sync rumit. Perubahan dari web tetap sampai ke Android lewat jalur ini. *(my call: simple pull, cukup untuk pola pemakaian darurat-web)*
- ID tetap sama lintas device → dedup mudah.
- Foto ikut antrian upload (§8), terpisah dari record tapi terikat kepadanya.

## 11. Keamanan & auth

- Login username + password (hash standar) → bearer token untuk API Android; session cookie untuk web.
- Password awal disetel admin saat provisioning; user bisa ganti sendiri; lupa → admin reset (tidak ada email flow). *(my call)*
- Role: `admin` / `user`.
- Semua query data selalu scoped `user_id`; admin hanya untuk panel manajemen, bukan membaca data transaksi user (kecuali agregat ringan). *(my call: privasi default)*
- Foto struk diakses lewat endpoint ter-auth, bukan folder publik.

## 12. Deployment

- VPS kecil: 1 proses Bun (Hono) + file SQLite + folder foto, di belakang reverse proxy (Caddy/nginx) + HTTPS.
- Backup: cron copy file SQLite (checkpoint/WAL) + folder foto. *(my call: Litestream/rclone opsional)*
- APK: build manual/CI, upload ke halaman unduhan di server (endpoint sederhana).
- Update app: share APK baru / unduh dari halaman yang sama.

## 13. Constraints

- Pemilik = web developer Laravel (PHP/JS/TS). Kotlin dipelajari sambil jalan → kode Android perlu struktur jelas & review menyeluruh sebelum dianggap selesai.
- 9Router milik pribadi, diakses by URL; konfigurasinya bisa berubah → harus di-admin-settings, bukan hard-coded.
- Tidak ada requirement compliance/review store.
- Bahasa UI: Indonesia.

## 14. Success criteria

- Mencatat manual: < 10 detik dari buka app sampai tersimpan
- Scan → tersimpan: < 30 detik termasuk review (divalidasi lewat spike latency, §8)
- Home menjawab "bulan ini keluar berapa" < 1 detik setelah app terbuka
- Salah input bisa diperbaiki < 15 detik (edit dari list)
- APK < 10 MB
- Jalan nyaman di VPS termurah
- Admin bisa buat akun baru < 1 menit

## 15. Yang diserahkan ke builder (latitude)

- Struktur modul Android (MVVM/Clean) & library pendukung (HTTP client, image picker, dsb.)
- Pilihan Room vs SQLDelight (satu saja, konsisten)
- Schema SQL final, indeks, cara simpan foto (format/kompresi)
- Detail layout final, copywriting mikro, dark mode
- Versi library, pattern error handling, logging, test strategy rinci
- Desain pull-sync konkret (delta vs refetch) selama tetap sederhana
- Minimal test yang wajib: parsing angka/format Rupiah, AI response contract, arithmetics amount/items, auth scoping, sync conflict (LWW)

## 16. My calls yang bisa partner veto

1. Kategori opsional (default "Lainnya") — demi kecepatan input
2. Tidak ada kategori per item di v1
3. Kategori = relasi ke tabel (rename admin berlaku ke transaksi lama); user tambah kategori dari picker; dompet = free-text + saran riwayat
4. Auth token sederhana + provisioning manual via admin; password awal oleh admin; lupa → admin reset (tanpa email flow)
5. AI dipanggil server-side (key tidak pernah di APK); rate limit ringan di endpoint scan
6. `source` ditentukan pintu yang dipakai user (bukan berhasil/tidaknya AI)
7. Scan: arah default `out`, toggle tetap tersedia; `merchant` → pihak, `metode_bayar` → dompet
8. Last-write-wins per record (`updated_at`) + tombstone untuk delete; pull sync sederhana karena web = jalur darurat
9. Web fallback tetap punya fitur scan (via upload) — sama fungsi dengan Android
10. Admin tidak melihat data transaksi user, hanya agregat ringan
11. Hosting VPS kecil, backup cron, halaman unduhan APK di server
12. Title fallback: `title → pihak → kategori`
13. File draft scan ber-TTL panjang, tidak di-cleanup selama review berlangsung
14. Spike di awal proyek untuk membuktikan latency scan < 30 detik
