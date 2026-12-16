// Records the golden API contract from the Bun server (run by
// scripts/record-contract.sh inside an oven/bun container; never by go test).
//
// The Bun backend is copied to /work, its database prepared in /data with the
// scenario's users, then the real server (src/index.tsx) is started and driven
// over HTTP. Every step becomes tests/feature/testdata/contract/NN-name.json:
//
//   { request: {method, path, headers, body, multipart?}, capture?, status,
//     contentType, body }
//
// request strings may hold {{name}} placeholders, filled from earlier
// captures (capture maps a name to a dot path into the response body). The
// response body is stored raw: the Go replay normalises generated values on
// both sides with the same code (tests/feature/contract_normalize.go).
import { mkdirSync, readdirSync, rmSync, writeFileSync } from "node:fs";

const WORK = "/tmp/work";
const DATA = "/tmp/data";
const OUT = "/out";
const PORT = 3999;
const BASE = `http://127.0.0.1:${PORT}`;

// Users every run starts with (tests/feature/contract_test.go creates the same).
export const USERS = [
  { username: "alice", password: "alice-pass-1", active: true },
  { username: "bob", password: "bob-pass-123", active: false },
  { username: "carol", password: "carol-pass-1", active: true },
];

type Multipart = {
  fields?: Record<string, string>;
  file?: { field: string; filename: string; contentType: string; base64: string };
};

type Step = {
  name: string;
  method: string;
  path: string;
  auth?: string; // capture name holding the bearer token
  headers?: Record<string, string>;
  json?: unknown;
  raw?: string;
  contentType?: string;
  multipart?: Multipart;
  capture?: Record<string, string>;
};

// A few bytes that start like a JPEG; neither side decodes the image.
const JPEG = Buffer.from([0xff, 0xd8, 0xff, 0xe0, 0x00, 0x10, 0x4a, 0x46, 0x49, 0x46, 0x00, 0x01, 0x01, 0x00, 0x00, 0x01, 0xff, 0xd9]).toString("base64");

function tx(id: string, over: Record<string, unknown> = {}): Record<string, unknown> {
  return {
    id,
    arah: "out",
    tanggal: "2025-03-14",
    amount: 25000,
    title: "Makan siang",
    kategori_id: null,
    pihak: "Warteg Bu Siti",
    dompet: "Tunai",
    catatan: null,
    photo: null,
    source: "manual",
    items: [],
    updated_at: "2025-03-14T05:00:00.000Z",
    ...over,
  };
}

function without(obj: Record<string, unknown>, key: string): Record<string, unknown> {
  const copy = { ...obj };
  delete copy[key];
  return copy;
}

const login = (username: string, password: string) => ({ username, password });

const scenario: Step[] = [
  { name: "healthz", method: "GET", path: "/healthz" },

  // --- auth
  { name: "login-ok", method: "POST", path: "/api/auth/login", json: login("alice", "alice-pass-1"), capture: { alice: "token" } },
  { name: "login-wrong-password", method: "POST", path: "/api/auth/login", json: login("alice", "wrong-pass-1") },
  { name: "login-unknown-user", method: "POST", path: "/api/auth/login", json: login("nobody", "alice-pass-1") },
  { name: "login-inactive", method: "POST", path: "/api/auth/login", json: login("bob", "bob-pass-123") },
  { name: "login-empty-fields", method: "POST", path: "/api/auth/login", json: login("", "") },
  { name: "login-missing-field", method: "POST", path: "/api/auth/login", json: { username: "alice" } },
  { name: "login-malformed", method: "POST", path: "/api/auth/login", raw: "{bad json", contentType: "application/json" },
  { name: "login-carol", method: "POST", path: "/api/auth/login", json: login("carol", "carol-pass-1"), capture: { carol: "token" } },

  { name: "unauthorized-no-header", method: "GET", path: "/api/transactions?month=2025-03" },
  { name: "unauthorized-bad-token", method: "GET", path: "/api/transactions?month=2025-03", headers: { Authorization: "Bearer not-a-real-token" } },
  { name: "unauthorized-basic", method: "GET", path: "/api/dompet", headers: { Authorization: "Basic YWxpY2U6YWxpY2UtcGFzcy0x" } },
  { name: "unauthorized-empty-bearer", method: "GET", path: "/api/dompet", headers: { Authorization: "Bearer " } },
  { name: "unauthorized-change-password", method: "POST", path: "/api/auth/change-password", json: { oldPassword: "carol-pass-1", newPassword: "carol-pass-2" } },
  { name: "unauthorized-push", method: "POST", path: "/api/sync/push", json: { ops: [] } },
  { name: "unauthorized-categories", method: "POST", path: "/api/categories", json: { arah: "out", nama: "Kopi" } },

  { name: "change-password-wrong-old", method: "POST", path: "/api/auth/change-password", auth: "carol", json: { oldPassword: "not-my-pass", newPassword: "carol-pass-2" } },
  { name: "change-password-too-short", method: "POST", path: "/api/auth/change-password", auth: "carol", json: { oldPassword: "carol-pass-1", newPassword: "short" } },
  { name: "change-password-malformed", method: "POST", path: "/api/auth/change-password", auth: "carol", raw: "nope", contentType: "application/json" },
  { name: "change-password-ok", method: "POST", path: "/api/auth/change-password", auth: "carol", json: { oldPassword: "carol-pass-1", newPassword: "carol-pass-2" } },
  { name: "login-carol-old-password", method: "POST", path: "/api/auth/login", json: login("carol", "carol-pass-1") },
  { name: "login-carol-new-password", method: "POST", path: "/api/auth/login", json: login("carol", "carol-pass-2"), capture: { carol2: "token" } },
  { name: "old-token-after-change-password", method: "GET", path: "/api/dompet", auth: "carol" },

  // --- categories
  { name: "categories-out", method: "GET", path: "/api/categories", auth: "alice", capture: { catFood: "categories.2.id" } },
  { name: "categories-in", method: "GET", path: "/api/categories?arah=in", auth: "alice" },
  { name: "categories-unknown-arah", method: "GET", path: "/api/categories?arah=sideways", auth: "alice" },
  { name: "category-create", method: "POST", path: "/api/categories", auth: "alice", json: { arah: "out", nama: "Kopi" }, capture: { catKopi: "category.id" } },
  { name: "category-duplicate-own", method: "POST", path: "/api/categories", auth: "alice", json: { arah: "out", nama: "Kopi" } },
  { name: "category-duplicate-global", method: "POST", path: "/api/categories", auth: "alice", json: { arah: "out", nama: "Food" } },
  { name: "category-same-name-other-arah", method: "POST", path: "/api/categories", auth: "alice", json: { arah: "in", nama: "Kopi" } },
  { name: "category-invalid-arah", method: "POST", path: "/api/categories", auth: "alice", json: { arah: "sideways", nama: "X" } },
  { name: "category-empty-nama", method: "POST", path: "/api/categories", auth: "alice", json: { arah: "in", nama: "" } },
  { name: "category-malformed", method: "POST", path: "/api/categories", auth: "alice", raw: "[1,2", contentType: "application/json" },
  { name: "categories-out-with-own", method: "GET", path: "/api/categories?arah=out", auth: "alice" },
  { name: "categories-other-user", method: "GET", path: "/api/categories?arah=out", auth: "carol2" },

  // --- transactions
  {
    name: "tx-create-nulls", method: "POST", path: "/api/transactions", auth: "alice",
    json: tx("tx-contract-a", { title: null, pihak: null, dompet: null, updated_at: "2025-03-14T05:00:00Z" }),
  },
  {
    name: "tx-create-items", method: "POST", path: "/api/transactions", auth: "alice",
    json: tx("tx-contract-b", {
      tanggal: "2025-03-15", amount: 42500, kategori_id: "{{catKopi}}", dompet: "BCA", catatan: "Ngopi sore",
      items: [
        { nama: "Kopi susu", qty: 1.5, unit_price: 18000, line_total: null },
        { nama: "Roti bakar", qty: 1, unit_price: 15500, line_total: 15500 },
      ],
      updated_at: "2025-03-15T09:30:00.123Z",
    }),
  },
  {
    name: "tx-create-big-amount", method: "POST", path: "/api/transactions", auth: "alice",
    json: tx("tx-contract-c", { arah: "in", tanggal: "2025-03-01", amount: 9007199254740991, title: "Gaji", kategori_id: "{{catFood}}", dompet: "Mandiri", updated_at: "2025-03-01T01:00:00.000Z" }),
  },
  {
    name: "tx-create-stale", method: "POST", path: "/api/transactions", auth: "alice",
    json: tx("tx-contract-b", { amount: 1, updated_at: "2025-03-15T09:30:00.122Z" }),
  },
  {
    name: "tx-update-newer", method: "POST", path: "/api/transactions", auth: "alice",
    json: tx("tx-contract-a", { amount: 30000, title: "Makan malam", updated_at: "2025-03-14T06:00:00.000Z" }),
  },
  { name: "tx-invalid-category", method: "POST", path: "/api/transactions", auth: "alice", json: tx("tx-contract-x", { kategori_id: "no-such-category" }) },
  { name: "tx-invalid-photo", method: "POST", path: "/api/transactions", auth: "alice", json: tx("tx-contract-x", { photo: "no-such-photo" }) },
  { name: "tx-negative-amount", method: "POST", path: "/api/transactions", auth: "alice", json: tx("tx-contract-x", { amount: -5 }) },
  { name: "tx-fractional-amount", method: "POST", path: "/api/transactions", auth: "alice", json: tx("tx-contract-x", { amount: 10.5 }) },
  { name: "tx-amount-as-string", method: "POST", path: "/api/transactions", auth: "alice", json: tx("tx-contract-x", { amount: "25000" }) },
  { name: "tx-bad-tanggal", method: "POST", path: "/api/transactions", auth: "alice", json: tx("tx-contract-x", { tanggal: "14-03-2025" }) },
  { name: "tx-bad-arah", method: "POST", path: "/api/transactions", auth: "alice", json: tx("tx-contract-x", { arah: "sideways" }) },
  { name: "tx-bad-source", method: "POST", path: "/api/transactions", auth: "alice", json: tx("tx-contract-x", { source: "import" }) },
  { name: "tx-missing-source", method: "POST", path: "/api/transactions", auth: "alice", json: without(tx("tx-contract-x"), "source") },
  { name: "tx-missing-title", method: "POST", path: "/api/transactions", auth: "alice", json: without(tx("tx-contract-x"), "title") },
  { name: "tx-empty-id", method: "POST", path: "/api/transactions", auth: "alice", json: tx("") },
  { name: "tx-bad-updated-at", method: "POST", path: "/api/transactions", auth: "alice", json: tx("tx-contract-x", { updated_at: "2025-03-14 05:00:00" }) },
  { name: "tx-item-zero-qty", method: "POST", path: "/api/transactions", auth: "alice", json: tx("tx-contract-x", { items: [{ nama: "A", qty: 0, unit_price: 1, line_total: null }] }) },
  { name: "tx-item-empty-nama", method: "POST", path: "/api/transactions", auth: "alice", json: tx("tx-contract-x", { items: [{ nama: "", qty: 1, unit_price: 1, line_total: null }] }) },
  { name: "tx-malformed", method: "POST", path: "/api/transactions", auth: "alice", raw: "{\"id\":", contentType: "application/json" },
  { name: "tx-body-array", method: "POST", path: "/api/transactions", auth: "alice", json: [] },

  { name: "tx-get", method: "GET", path: "/api/transactions/tx-contract-b", auth: "alice" },
  { name: "tx-get-missing", method: "GET", path: "/api/transactions/tx-contract-missing", auth: "alice" },
  { name: "tx-get-other-user", method: "GET", path: "/api/transactions/tx-contract-b", auth: "carol2" },
  { name: "tx-list-month", method: "GET", path: "/api/transactions?month=2025-03", auth: "alice" },
  { name: "tx-list-empty-month", method: "GET", path: "/api/transactions?month=2024-01", auth: "alice" },
  { name: "tx-list-default-month", method: "GET", path: "/api/transactions", auth: "alice" },
  { name: "dompet", method: "GET", path: "/api/dompet", auth: "alice" },

  { name: "tx-delete-stale", method: "DELETE", path: "/api/transactions/tx-contract-c", auth: "alice", json: { updated_at: "2025-03-01T00:59:59.999Z" } },
  { name: "tx-delete-ok", method: "DELETE", path: "/api/transactions/tx-contract-c", auth: "alice", json: { updated_at: "2025-03-20T00:00:00.000Z" } },
  { name: "tx-delete-no-body", method: "DELETE", path: "/api/transactions/tx-contract-c", auth: "alice" },
  { name: "tx-delete-empty-updated-at", method: "DELETE", path: "/api/transactions/tx-contract-c", auth: "alice", json: { updated_at: "" } },
  { name: "tx-delete-missing", method: "DELETE", path: "/api/transactions/tx-contract-missing", auth: "alice", json: { updated_at: "2025-03-20T00:00:00.000Z" } },
  { name: "tx-get-deleted", method: "GET", path: "/api/transactions/tx-contract-c", auth: "alice" },
  { name: "tx-list-after-delete", method: "GET", path: "/api/transactions?month=2025-03", auth: "alice" },
  { name: "dompet-after-delete", method: "GET", path: "/api/dompet", auth: "alice" },

  // --- sync
  {
    name: "push-applied-stale-error", method: "POST", path: "/api/sync/push", auth: "alice",
    json: {
      ops: [
        { op: "upsert", transaction: tx("tx-contract-d", { tanggal: "2025-04-02", amount: 12000, updated_at: "2025-04-02T08:00:00.000Z" }) },
        { op: "upsert", transaction: tx("tx-contract-a", { amount: 1, updated_at: "2025-03-14T05:59:59.999Z" }) },
        { op: "upsert", transaction: tx("tx-contract-e", { kategori_id: "no-such-category", updated_at: "2025-04-02T08:00:00.000Z" }) },
      ],
    },
  },
  {
    name: "push-deletes", method: "POST", path: "/api/sync/push", auth: "alice",
    json: {
      ops: [
        { op: "delete", id: "tx-contract-d", updated_at: "2025-04-03T00:00:00.000Z" },
        { op: "delete", id: "tx-contract-missing", updated_at: "2025-04-03T00:00:00.000Z" },
        { op: "upsert", transaction: tx("tx-contract-c", { amount: 7, updated_at: "2025-04-04T00:00:00.000Z" }) },
      ],
    },
  },
  {
    name: "push-501-ops", method: "POST", path: "/api/sync/push", auth: "alice",
    json: { ops: Array.from({ length: 501 }, (_, i) => ({ op: "delete", id: `tx-bulk-${i}`, updated_at: "2025-05-01T00:00:00.000Z" })) },
  },
  { name: "push-empty", method: "POST", path: "/api/sync/push", auth: "alice", json: { ops: [] } },
  { name: "push-unknown-op", method: "POST", path: "/api/sync/push", auth: "alice", json: { ops: [{ op: "zap", id: "tx-contract-a" }] } },
  { name: "push-invalid-transaction", method: "POST", path: "/api/sync/push", auth: "alice", json: { ops: [{ op: "upsert", transaction: tx("tx-contract-x", { amount: -1 }) }] } },
  { name: "push-missing-ops", method: "POST", path: "/api/sync/push", auth: "alice", json: {} },
  { name: "push-malformed", method: "POST", path: "/api/sync/push", auth: "alice", raw: "ops=1", contentType: "application/json" },

  { name: "pull-all", method: "GET", path: "/api/sync/pull", auth: "alice" },
  { name: "pull-since", method: "GET", path: "/api/sync/pull?since=2025-03-15T00:00:00.000Z", auth: "alice" },
  { name: "pull-limit-1", method: "GET", path: "/api/sync/pull?since=2025-01-01T00:00:00.000Z&limit=1", auth: "alice" },
  { name: "pull-limit-fraction", method: "GET", path: "/api/sync/pull?limit=2.7", auth: "alice" },
  { name: "pull-limit-not-number", method: "GET", path: "/api/sync/pull?limit=abc", auth: "alice" },
  { name: "pull-limit-zero", method: "GET", path: "/api/sync/pull?limit=0", auth: "alice" },
  { name: "pull-other-user", method: "GET", path: "/api/sync/pull", auth: "carol2" },

  // --- edge cases (number forms, nulls, extra keys, odd queries)
  { name: "login-username-not-trimmed", method: "POST", path: "/api/auth/login", json: login("alice ", "alice-pass-1") },
  { name: "login-number-password", method: "POST", path: "/api/auth/login", json: { username: "alice", password: 12345678 } },
  { name: "login-null-body", method: "POST", path: "/api/auth/login", raw: "null", contentType: "application/json" },
  { name: "unauthorized-change-password-malformed", method: "POST", path: "/api/auth/change-password", raw: "nope", contentType: "application/json" },
  { name: "change-password-missing-new", method: "POST", path: "/api/auth/change-password", auth: "carol2", json: { oldPassword: "carol-pass-2" } },
  {
    name: "tx-exponent-amount", method: "POST", path: "/api/transactions", auth: "alice", contentType: "application/json",
    raw: JSON.stringify(tx("tx-contract-h", { tanggal: "2025-06-01", dompet: null, updated_at: "2025-06-01T00:00:00.000Z" })).replace('"amount":25000', '"amount":2.5e4'),
  },
  { name: "tx-zero-amount-extra-keys", method: "POST", path: "/api/transactions", auth: "alice", json: tx("tx-contract-i", { tanggal: "2025-06-02", amount: 0, dompet: null, deleted: true, created_at: "2000-01-01T00:00:00.000Z", foo: "bar", updated_at: "2025-06-02T00:00:00.000Z" }) },
  { name: "tx-impossible-date", method: "POST", path: "/api/transactions", auth: "alice", json: tx("tx-contract-j", { tanggal: "2025-13-45", dompet: null, updated_at: "2025-06-03T00:00:00.000Z" }) },
  { name: "tx-title-number", method: "POST", path: "/api/transactions", auth: "alice", json: tx("tx-contract-x", { title: 5 }) },
  { name: "tx-items-missing", method: "POST", path: "/api/transactions", auth: "alice", json: without(tx("tx-contract-x"), "items") },
  { name: "tx-items-null", method: "POST", path: "/api/transactions", auth: "alice", json: tx("tx-contract-x", { items: null }) },
  { name: "tx-item-fractional-line-total", method: "POST", path: "/api/transactions", auth: "alice", json: tx("tx-contract-x", { items: [{ nama: "A", qty: 1, unit_price: 1, line_total: 1.5 }] }) },
  { name: "tx-item-negative-price", method: "POST", path: "/api/transactions", auth: "alice", json: tx("tx-contract-x", { items: [{ nama: "A", qty: 1, unit_price: -1, line_total: null }] }) },
  { name: "tx-item-qty-string", method: "POST", path: "/api/transactions", auth: "alice", json: tx("tx-contract-x", { items: [{ nama: "A", qty: "1", unit_price: 1, line_total: null }] }) },
  { name: "tx-two-errors-first-wins", method: "POST", path: "/api/transactions", auth: "alice", json: tx("tx-contract-x", { arah: "x", amount: -1 }) },
  { name: "tx-updated-at-no-fraction", method: "POST", path: "/api/transactions", auth: "alice", json: tx("tx-contract-k", { tanggal: "2025-06-04", dompet: null, updated_at: "2025-06-04T00:00:00Z" }) },
  { name: "tx-updated-at-micro", method: "POST", path: "/api/transactions", auth: "alice", json: tx("tx-contract-k", { tanggal: "2025-06-04", dompet: null, amount: 2, updated_at: "2025-06-04T00:00:00.000001Z" }) },
  { name: "tx-list-odd-month", method: "GET", path: "/api/transactions?month=2025-0", auth: "alice" },
  { name: "tx-list-june", method: "GET", path: "/api/transactions?month=2025-06", auth: "alice" },
  { name: "tx-delete-not-iso", method: "DELETE", path: "/api/transactions/tx-contract-j", auth: "alice", json: { updated_at: "zzz" } },
  { name: "tx-get-after-not-iso-delete", method: "GET", path: "/api/transactions/tx-contract-j", auth: "alice" },
  { name: "categories-whitespace-nama", method: "POST", path: "/api/categories", auth: "alice", json: { arah: "out", nama: " Kopi " } },
  { name: "categories-extra-keys", method: "POST", path: "/api/categories", auth: "alice", json: { arah: "in", nama: "Bonus", icon: "gift", mine: false } },
  { name: "pull-since-not-iso", method: "GET", path: "/api/sync/pull?since=2025-06", auth: "alice" },
  { name: "pull-limit-huge", method: "GET", path: "/api/sync/pull?since=2025-06-01T00:00:00.000Z&limit=100000", auth: "alice" },
  { name: "pull-limit-empty", method: "GET", path: "/api/sync/pull?limit=", auth: "alice" },
  { name: "pull-limit-negative", method: "GET", path: "/api/sync/pull?limit=-3", auth: "alice" },
  { name: "push-ops-not-array", method: "POST", path: "/api/sync/push", auth: "alice", json: { ops: {} } },
  { name: "push-delete-empty-id", method: "POST", path: "/api/sync/push", auth: "alice", json: { ops: [{ op: "delete", id: "", updated_at: "2025-07-01T00:00:00.000Z" }] } },
  { name: "push-500-ops", method: "POST", path: "/api/sync/push", auth: "alice", json: { ops: Array.from({ length: 500 }, (_, i) => ({ op: "delete", id: `tx-bulk-${i}`, updated_at: "2025-05-01T00:00:00.000Z" })) } },

  // --- scan + photos (no AI settings on either side)
  { name: "scan-no-photo", method: "POST", path: "/api/scan", auth: "alice", multipart: { fields: { note: "no photo" } } },
  { name: "scan-json-body", method: "POST", path: "/api/scan", auth: "alice", json: { photo: "x" } },
  {
    name: "scan-ai-not-configured", method: "POST", path: "/api/scan", auth: "alice",
    multipart: { file: { field: "photo", filename: "receipt.jpg", contentType: "image/jpeg", base64: JPEG } },
    capture: { photo: "photoId" },
  },
  { name: "photo-get", method: "GET", path: "/photo/{{photo}}", auth: "alice" },
  { name: "photo-other-user", method: "GET", path: "/photo/{{photo}}", auth: "carol2" },
  { name: "photo-missing", method: "GET", path: "/photo/no-such-photo", auth: "alice" },
  { name: "photo-unauthorized", method: "GET", path: "/photo/{{photo}}" },
  { name: "photo-bad-token", method: "GET", path: "/photo/{{photo}}", headers: { Authorization: "Bearer not-a-real-token" } },
  { name: "tx-with-photo", method: "POST", path: "/api/transactions", auth: "alice", json: tx("tx-contract-f", { source: "scan", photo: "{{photo}}", updated_at: "2025-03-16T00:00:00.000Z" }) },
  { name: "tx-with-other-users-photo", method: "POST", path: "/api/transactions", auth: "carol2", json: tx("tx-contract-g", { photo: "{{photo}}" }) },
  { name: "unauthorized-scan", method: "POST", path: "/api/scan", multipart: { file: { field: "photo", filename: "receipt.jpg", contentType: "image/jpeg", base64: JPEG } } },
];

// ---------------------------------------------------------------------------

const captures: Record<string, string> = {};

function fill(s: string): string {
  return s.replace(/\{\{(\w+)\}\}/g, (_, name) => {
    if (!(name in captures)) throw new Error(`no capture named ${name}`);
    return captures[name];
  });
}

function dig(value: any, path: string): string {
  for (const key of path.split(".")) value = value?.[key];
  if (typeof value !== "string") throw new Error(`capture ${path}: not a string`);
  return value;
}

async function setup(): Promise<void> {
  const { openDb, migrate } = await import(`${WORK}/src/db/db.ts`);
  const { seed } = await import(`${WORK}/src/db/seed.ts`);
  const { createUser, setUserActive } = await import(`${WORK}/src/services/users.ts`);
  const db = openDb(`${DATA}/wangku.sqlite`);
  migrate(db);
  await seed(db);
  for (const u of USERS) {
    const user = await createUser(db, { username: u.username, password: u.password, role: "user" });
    if (!u.active) setUserActive(db, user.id, 0);
  }
  db.close();
}

async function waitHealthy(): Promise<void> {
  for (let i = 0; i < 100; i++) {
    try {
      if ((await fetch(`${BASE}/healthz`)).ok) return;
    } catch {}
    await Bun.sleep(100);
  }
  throw new Error("Bun server did not start");
}

async function run(step: Step) {
  const headers: Record<string, string> = { ...(step.headers ?? {}) };
  if (step.auth) headers.Authorization = `Bearer {{${step.auth}}}`;
  let body: string | null = null;
  if (step.json !== undefined) {
    body = JSON.stringify(step.json);
    headers["Content-Type"] = "application/json";
  } else if (step.raw !== undefined) {
    body = step.raw;
    if (step.contentType) headers["Content-Type"] = step.contentType;
  }
  const request = { method: step.method, path: step.path, headers, body, multipart: step.multipart ?? null };

  const sent: Record<string, string> = {};
  for (const [k, v] of Object.entries(headers)) sent[k] = fill(v);
  let sendBody: BodyInit | undefined = body === null ? undefined : fill(body);
  if (step.multipart) {
    const form = new FormData();
    for (const [k, v] of Object.entries(step.multipart.fields ?? {})) form.append(k, v);
    const f = step.multipart.file;
    if (f) form.append(f.field, new File([Buffer.from(f.base64, "base64")], f.filename, { type: f.contentType }));
    sendBody = form;
  }

  const res = await fetch(BASE + fill(step.path), { method: step.method, headers: sent, body: sendBody });
  const contentType = res.headers.get("content-type") ?? "";
  const bytes = Buffer.from(await res.arrayBuffer());
  let resBody: unknown = null;
  if (bytes.length > 0) {
    if (contentType.startsWith("application/json")) resBody = JSON.parse(bytes.toString("utf8"));
    else if (contentType.startsWith("text/")) resBody = { $text: bytes.toString("utf8") };
    else resBody = { $base64: bytes.toString("base64") };
  }
  for (const [name, path] of Object.entries(step.capture ?? {})) captures[name] = dig(resBody, path);

  return { request, capture: step.capture ?? null, status: res.status, contentType, body: resBody };
}

await setup();
const server = Bun.spawn(["bun", "run", "src/index.tsx"], {
  cwd: WORK,
  env: { ...process.env, PORT: String(PORT), DATA_DIR: DATA },
  stdout: "inherit",
  stderr: "inherit",
});
try {
  await waitHealthy();
  mkdirSync(OUT, { recursive: true });
  for (const f of readdirSync(OUT)) if (f.endsWith(".json")) rmSync(`${OUT}/${f}`);
  let n = 0;
  for (const step of scenario) {
    n++;
    const golden = await run(step);
    const file = `${String(n).padStart(3, "0")}-${step.name}.json`;
    writeFileSync(`${OUT}/${file}`, JSON.stringify(golden, null, 2) + "\n");
    console.log(`${golden.status} ${file}`);
  }
} finally {
  server.kill();
}
