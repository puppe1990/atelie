-- up
CREATE TABLE shops (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  user_id INTEGER NOT NULL REFERENCES users(id),
  name TEXT NOT NULL,
  tiktok_shop_id TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL,
  timezone TEXT NOT NULL DEFAULT 'America/Sao_Paulo',
  token_ciphertext TEXT NOT NULL DEFAULT '',
  last_sync_at TEXT,
  last_sync_error TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE creators (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  shop_id INTEGER NOT NULL REFERENCES shops(id),
  tiktok_creator_id TEXT NOT NULL,
  handle TEXT NOT NULL,
  display_name TEXT NOT NULL DEFAULT '',
  avatar_url TEXT NOT NULL DEFAULT '',
  UNIQUE(shop_id, tiktok_creator_id)
);

CREATE TABLE lives (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  shop_id INTEGER NOT NULL REFERENCES shops(id),
  creator_id INTEGER NOT NULL REFERENCES creators(id),
  tiktok_live_id TEXT NOT NULL,
  title TEXT NOT NULL DEFAULT '',
  started_at TEXT NOT NULL,
  ended_at TEXT,
  gmv_cents INTEGER NOT NULL DEFAULT 0,
  orders_count INTEGER NOT NULL DEFAULT 0,
  viewers_count INTEGER NOT NULL DEFAULT 0,
  likes_count INTEGER NOT NULL DEFAULT 0,
  comments_count INTEGER NOT NULL DEFAULT 0,
  UNIQUE(shop_id, tiktok_live_id)
);

CREATE TABLE sync_runs (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  shop_id INTEGER NOT NULL REFERENCES shops(id),
  status TEXT NOT NULL,
  creators_upserted INTEGER NOT NULL DEFAULT 0,
  lives_upserted INTEGER NOT NULL DEFAULT 0,
  error_message TEXT NOT NULL DEFAULT '',
  started_at TEXT NOT NULL,
  finished_at TEXT
);

CREATE INDEX idx_lives_shop_started ON lives (shop_id, started_at);
CREATE INDEX idx_creators_shop ON creators (shop_id);

-- down
DROP TABLE IF EXISTS sync_runs;
DROP TABLE IF EXISTS lives;
DROP TABLE IF EXISTS creators;
DROP TABLE IF EXISTS shops;
