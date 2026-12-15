CREATE TABLE IF NOT EXISTS users(
  id TEXT PRIMARY KEY,
  username TEXT UNIQUE NOT NULL,
  password_hash TEXT NOT NULL,
  role TEXT NOT NULL CHECK(role IN('admin','user')),
  active INTEGER NOT NULL DEFAULT 1,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS sessions(
  id TEXT PRIMARY KEY,
  user_id TEXT NOT NULL REFERENCES users(id),
  created_at TEXT NOT NULL,
  expires_at TEXT NOT NULL
);
-- user_id NULL = global/admin category
CREATE TABLE IF NOT EXISTS categories(
  id TEXT PRIMARY KEY,
  user_id TEXT REFERENCES users(id),
  arah TEXT NOT NULL CHECK(arah IN('in','out')),
  nama TEXT NOT NULL,
  icon TEXT,
  created_at TEXT NOT NULL,
  UNIQUE(user_id, arah, nama)
);
CREATE TABLE IF NOT EXISTS transactions(
  id TEXT PRIMARY KEY,
  user_id TEXT NOT NULL REFERENCES users(id),
  arah TEXT NOT NULL CHECK(arah IN('in','out')),
  tanggal TEXT NOT NULL, -- YYYY-MM-DD
  amount INTEGER NOT NULL,
  title TEXT,
  kategori_id TEXT REFERENCES categories(id),
  pihak TEXT,
  dompet TEXT,
  catatan TEXT,
  photo TEXT REFERENCES photos(id),
  source TEXT NOT NULL CHECK(source IN('manual','scan')),
  deleted INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL,
  updated_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS items(
  id TEXT PRIMARY KEY,
  transaction_id TEXT NOT NULL REFERENCES transactions(id) ON DELETE CASCADE,
  nama TEXT NOT NULL,
  qty REAL NOT NULL DEFAULT 1,
  unit_price INTEGER NOT NULL DEFAULT 0,
  line_total INTEGER,
  sort INTEGER NOT NULL DEFAULT 0
);
CREATE TABLE IF NOT EXISTS photos(
  id TEXT PRIMARY KEY,
  user_id TEXT NOT NULL,
  filename TEXT NOT NULL,
  temp INTEGER NOT NULL DEFAULT 1,
  created_at TEXT NOT NULL
);
CREATE TABLE IF NOT EXISTS settings(
  key TEXT PRIMARY KEY,
  value TEXT NOT NULL
);
CREATE INDEX IF NOT EXISTS idx_tx_user_date ON transactions(user_id, tanggal);
CREATE INDEX IF NOT EXISTS idx_tx_updated ON transactions(user_id, updated_at);
