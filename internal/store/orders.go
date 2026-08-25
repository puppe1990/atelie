package store

import (
	"fmt"
	"time"

	"github.com/puppe1990/atelie/internal/models"
)

func (s *SQLiteStore) UpsertOrder(o models.AffiliateOrder) (int64, error) {
	_, err := s.db.Exec(
		`INSERT INTO affiliate_orders (
			shop_id, tiktok_order_id, tiktok_creator_id, handle, product_id, product_name,
			channel, live_id, title, status, created_at, gmv_cents
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(shop_id, tiktok_order_id) DO UPDATE SET
			tiktok_creator_id = excluded.tiktok_creator_id,
			handle = excluded.handle,
			product_id = excluded.product_id,
			product_name = excluded.product_name,
			channel = excluded.channel,
			live_id = excluded.live_id,
			title = excluded.title,
			status = excluded.status,
			created_at = excluded.created_at,
			gmv_cents = excluded.gmv_cents`,
		o.ShopID, o.TikTokOrderID, o.TikTokCreatorID, o.Handle, o.ProductID, o.ProductName,
		o.Channel, o.LiveID, o.Title, o.Status, o.CreatedAt.UTC().Format(time.RFC3339), o.GMVCents,
	)
	if err != nil {
		return 0, fmt.Errorf("upsert order: %w", err)
	}
	var id int64
	err = s.db.QueryRow(
		`SELECT id FROM affiliate_orders WHERE shop_id = ? AND tiktok_order_id = ?`,
		o.ShopID, o.TikTokOrderID,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("upsert order id: %w", err)
	}
	return id, nil
}

func (s *SQLiteStore) ListOrdersByShop(shopID int64) ([]models.AffiliateOrder, error) {
	rows, err := s.db.Query(
		`SELECT id, shop_id, tiktok_order_id, tiktok_creator_id, handle, product_id, product_name,
		        channel, live_id, title, status, created_at, gmv_cents
		 FROM affiliate_orders WHERE shop_id = ? ORDER BY created_at DESC`,
		shopID,
	)
	if err != nil {
		return nil, fmt.Errorf("list orders: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []models.AffiliateOrder
	for rows.Next() {
		var o models.AffiliateOrder
		var created string
		if err := rows.Scan(
			&o.ID, &o.ShopID, &o.TikTokOrderID, &o.TikTokCreatorID, &o.Handle, &o.ProductID, &o.ProductName,
			&o.Channel, &o.LiveID, &o.Title, &o.Status, &created, &o.GMVCents,
		); err != nil {
			return nil, fmt.Errorf("scan order: %w", err)
		}
		if t, err := time.Parse(time.RFC3339, created); err == nil {
			o.CreatedAt = t
		}
		out = append(out, o)
	}
	return out, rows.Err()
}
