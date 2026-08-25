-- up
CREATE TABLE affiliate_orders (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  shop_id INTEGER NOT NULL REFERENCES shops(id),
  tiktok_order_id TEXT NOT NULL,
  tiktok_creator_id TEXT NOT NULL DEFAULT '',
  handle TEXT NOT NULL DEFAULT '',
  product_id TEXT NOT NULL DEFAULT '',
  product_name TEXT NOT NULL DEFAULT '',
  channel TEXT NOT NULL DEFAULT 'LIVE',
  live_id TEXT NOT NULL DEFAULT '',
  title TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL DEFAULT '',
  created_at TEXT NOT NULL,
  gmv_cents INTEGER NOT NULL DEFAULT 0,
  UNIQUE(shop_id, tiktok_order_id)
);

CREATE INDEX idx_orders_shop_created ON affiliate_orders (shop_id, created_at);
CREATE INDEX idx_orders_shop_channel ON affiliate_orders (shop_id, channel);

-- down
DROP TABLE IF EXISTS affiliate_orders;
