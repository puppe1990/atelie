-- up
CREATE TABLE skus (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  shop_id INTEGER NOT NULL REFERENCES shops(id),
  code TEXT NOT NULL,
  name TEXT NOT NULL,
  story TEXT NOT NULL DEFAULT '',
  cost_cents INTEGER NOT NULL DEFAULT 0,
  price_cents INTEGER NOT NULL DEFAULT 0,
  seconds_per_piece INTEGER NOT NULL DEFAULT 0,
  created_at TEXT NOT NULL DEFAULT (datetime('now')),
  UNIQUE(shop_id, code)
);

CREATE TABLE store_stories (
  shop_id INTEGER PRIMARY KEY REFERENCES shops(id),
  shop_description TEXT NOT NULL DEFAULT '',
  demonstrate TEXT NOT NULL DEFAULT ''
);

CREATE TABLE content_briefs (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  shop_id INTEGER NOT NULL REFERENCES shops(id),
  sku_id INTEGER NOT NULL DEFAULT 0,
  channel TEXT NOT NULL DEFAULT 'instagram',
  hook TEXT NOT NULL,
  body TEXT NOT NULL,
  cta TEXT NOT NULL,
  created_at TEXT NOT NULL DEFAULT (datetime('now'))
);

CREATE TABLE ads (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  shop_id INTEGER NOT NULL REFERENCES shops(id),
  channel TEXT NOT NULL,
  name TEXT NOT NULL,
  spend_cents INTEGER NOT NULL DEFAULT 0,
  gmv_cents INTEGER NOT NULL DEFAULT 0,
  started_at TEXT NOT NULL
);

CREATE TABLE cash_entries (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  shop_id INTEGER NOT NULL REFERENCES shops(id),
  kind TEXT NOT NULL,
  category TEXT NOT NULL DEFAULT '',
  amount_cents INTEGER NOT NULL,
  happened_at TEXT NOT NULL,
  note TEXT NOT NULL DEFAULT ''
);

CREATE TABLE month_books (
  shop_id INTEGER NOT NULL REFERENCES shops(id),
  year_month TEXT NOT NULL,
  fixed_rent_cents INTEGER NOT NULL DEFAULT 0,
  fixed_prolabore_cents INTEGER NOT NULL DEFAULT 0,
  fixed_tools_cents INTEGER NOT NULL DEFAULT 0,
  work_seconds_per_day INTEGER NOT NULL DEFAULT 28800,
  PRIMARY KEY (shop_id, year_month)
);

CREATE TABLE sku_sales (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  shop_id INTEGER NOT NULL REFERENCES shops(id),
  sku_id INTEGER NOT NULL REFERENCES skus(id),
  units INTEGER NOT NULL DEFAULT 0,
  channel TEXT NOT NULL DEFAULT '',
  sold_at TEXT NOT NULL,
  gmv_cents INTEGER NOT NULL DEFAULT 0,
  cost_cents INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX idx_skus_shop ON skus (shop_id);
CREATE INDEX idx_ads_shop ON ads (shop_id);
CREATE INDEX idx_cash_shop ON cash_entries (shop_id, happened_at);
CREATE INDEX idx_sku_sales_shop ON sku_sales (shop_id, sold_at);
CREATE INDEX idx_briefs_shop ON content_briefs (shop_id, created_at);

-- down
DROP TABLE IF EXISTS sku_sales;
DROP TABLE IF EXISTS month_books;
DROP TABLE IF EXISTS cash_entries;
DROP TABLE IF EXISTS ads;
DROP TABLE IF EXISTS content_briefs;
DROP TABLE IF EXISTS store_stories;
DROP TABLE IF EXISTS skus;
