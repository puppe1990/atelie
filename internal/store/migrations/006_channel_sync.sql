-- up
ALTER TABLE sku_sales ADD COLUMN external_id TEXT NOT NULL DEFAULT '';
ALTER TABLE ads ADD COLUMN external_id TEXT NOT NULL DEFAULT '';
ALTER TABLE cash_entries ADD COLUMN source TEXT NOT NULL DEFAULT '';

CREATE UNIQUE INDEX IF NOT EXISTS idx_sku_sales_shop_ext ON sku_sales (shop_id, external_id) WHERE external_id != '';
CREATE UNIQUE INDEX IF NOT EXISTS idx_ads_shop_ext ON ads (shop_id, channel, external_id) WHERE external_id != '';
CREATE UNIQUE INDEX IF NOT EXISTS idx_cash_shop_source ON cash_entries (shop_id, source) WHERE source != '';

CREATE TABLE sewn_lots (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  shop_id INTEGER NOT NULL REFERENCES shops(id),
  sku_id INTEGER NOT NULL REFERENCES skus(id),
  external_id TEXT NOT NULL,
  pieces INTEGER NOT NULL DEFAULT 0,
  finished_at TEXT NOT NULL,
  UNIQUE(shop_id, external_id)
);

CREATE TABLE content_posts (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  shop_id INTEGER NOT NULL REFERENCES shops(id),
  sku_id INTEGER NOT NULL DEFAULT 0,
  brief_id INTEGER NOT NULL DEFAULT 0,
  channel TEXT NOT NULL DEFAULT 'instagram',
  external_id TEXT NOT NULL,
  permalink TEXT NOT NULL DEFAULT '',
  hook TEXT NOT NULL DEFAULT '',
  published_at TEXT NOT NULL,
  UNIQUE(shop_id, external_id)
);

CREATE INDEX idx_sewn_shop ON sewn_lots (shop_id, finished_at);
CREATE INDEX idx_posts_shop ON content_posts (shop_id, published_at);

-- down
DROP TABLE IF EXISTS content_posts;
DROP TABLE IF EXISTS sewn_lots;
DROP INDEX IF EXISTS idx_cash_shop_source;
DROP INDEX IF EXISTS idx_ads_shop_ext;
DROP INDEX IF EXISTS idx_sku_sales_shop_ext;
