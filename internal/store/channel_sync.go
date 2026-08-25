package store

import (
	"database/sql"
	"fmt"

	"github.com/puppe1990/atelie/internal/models"
)

func (s *SQLiteStore) UpsertSKUSale(sale models.SKUSale) (int64, error) {
	if sale.ExternalID == "" {
		return s.InsertSKUSale(sale)
	}
	var id int64
	err := s.db.QueryRow(
		`SELECT id FROM sku_sales WHERE shop_id = ? AND external_id = ?`,
		sale.ShopID, sale.ExternalID,
	).Scan(&id)
	if err == nil {
		_, err = s.db.Exec(
			`UPDATE sku_sales SET sku_id = ?, units = ?, channel = ?, sold_at = ?, gmv_cents = ?, cost_cents = ? WHERE id = ?`,
			sale.SKUID, sale.Units, sale.Channel, formatUTC(sale.SoldAt), sale.GMVCents, sale.CostCents, id,
		)
		if err != nil {
			return 0, fmt.Errorf("update sku sale: %w", err)
		}
		return id, nil
	}
	if err != sql.ErrNoRows {
		return 0, fmt.Errorf("lookup sku sale: %w", err)
	}
	res, err := s.db.Exec(
		`INSERT INTO sku_sales (shop_id, sku_id, external_id, units, channel, sold_at, gmv_cents, cost_cents)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		sale.ShopID, sale.SKUID, sale.ExternalID, sale.Units, sale.Channel, formatUTC(sale.SoldAt), sale.GMVCents, sale.CostCents,
	)
	if err != nil {
		return 0, fmt.Errorf("insert sku sale: %w", err)
	}
	return res.LastInsertId()
}

func (s *SQLiteStore) UpsertAd(ad models.Ad) (int64, error) {
	if ad.ExternalID == "" {
		return s.InsertAd(ad)
	}
	var id int64
	err := s.db.QueryRow(
		`SELECT id FROM ads WHERE shop_id = ? AND channel = ? AND external_id = ?`,
		ad.ShopID, ad.Channel, ad.ExternalID,
	).Scan(&id)
	if err == nil {
		_, err = s.db.Exec(
			`UPDATE ads SET name = ?, spend_cents = ?, gmv_cents = ?, started_at = ? WHERE id = ?`,
			ad.Name, ad.SpendCents, ad.GMVCents, formatUTC(ad.StartedAt), id,
		)
		if err != nil {
			return 0, fmt.Errorf("update ad: %w", err)
		}
		return id, nil
	}
	if err != sql.ErrNoRows {
		return 0, fmt.Errorf("lookup ad: %w", err)
	}
	res, err := s.db.Exec(
		`INSERT INTO ads (shop_id, channel, external_id, name, spend_cents, gmv_cents, started_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		ad.ShopID, ad.Channel, ad.ExternalID, ad.Name, ad.SpendCents, ad.GMVCents, formatUTC(ad.StartedAt),
	)
	if err != nil {
		return 0, fmt.Errorf("insert ad: %w", err)
	}
	return res.LastInsertId()
}

func (s *SQLiteStore) UpsertCashEntry(e models.CashEntry) (int64, error) {
	if e.Source == "" {
		return s.InsertCashEntry(e)
	}
	var id int64
	err := s.db.QueryRow(
		`SELECT id FROM cash_entries WHERE shop_id = ? AND source = ?`,
		e.ShopID, e.Source,
	).Scan(&id)
	if err == nil {
		_, err = s.db.Exec(
			`UPDATE cash_entries SET kind = ?, category = ?, amount_cents = ?, happened_at = ?, note = ? WHERE id = ?`,
			e.Kind, e.Category, e.AmountCents, formatUTC(e.HappenedAt), e.Note, id,
		)
		if err != nil {
			return 0, fmt.Errorf("update cash: %w", err)
		}
		return id, nil
	}
	if err != sql.ErrNoRows {
		return 0, fmt.Errorf("lookup cash: %w", err)
	}
	res, err := s.db.Exec(
		`INSERT INTO cash_entries (shop_id, kind, category, amount_cents, happened_at, note, source)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		e.ShopID, e.Kind, e.Category, e.AmountCents, formatUTC(e.HappenedAt), e.Note, e.Source,
	)
	if err != nil {
		return 0, fmt.Errorf("insert cash: %w", err)
	}
	return res.LastInsertId()
}

func (s *SQLiteStore) UpsertSewnLot(lot models.SewnLot) (int64, error) {
	_, err := s.db.Exec(
		`INSERT INTO sewn_lots (shop_id, sku_id, external_id, pieces, finished_at)
		 VALUES (?, ?, ?, ?, ?)
		 ON CONFLICT(shop_id, external_id) DO UPDATE SET
		   sku_id = excluded.sku_id,
		   pieces = excluded.pieces,
		   finished_at = excluded.finished_at`,
		lot.ShopID, lot.SKUID, lot.ExternalID, lot.Pieces, formatUTC(lot.FinishedAt),
	)
	if err != nil {
		return 0, fmt.Errorf("upsert sewn lot: %w", err)
	}
	var id int64
	err = s.db.QueryRow(`SELECT id FROM sewn_lots WHERE shop_id = ? AND external_id = ?`, lot.ShopID, lot.ExternalID).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("upsert sewn lot id: %w", err)
	}
	return id, nil
}

func (s *SQLiteStore) ListSewnLots(shopID int64) ([]models.SewnLot, error) {
	rows, err := s.db.Query(
		`SELECT id, shop_id, sku_id, external_id, pieces, finished_at
		 FROM sewn_lots WHERE shop_id = ? ORDER BY finished_at DESC, id DESC`,
		shopID,
	)
	if err != nil {
		return nil, fmt.Errorf("list sewn lots: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []models.SewnLot
	for rows.Next() {
		var lot models.SewnLot
		var finished string
		if err := rows.Scan(&lot.ID, &lot.ShopID, &lot.SKUID, &lot.ExternalID, &lot.Pieces, &finished); err != nil {
			return nil, fmt.Errorf("scan sewn lot: %w", err)
		}
		if t, err := parseDBTime(finished); err == nil {
			lot.FinishedAt = t
		}
		out = append(out, lot)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) UpsertContentPost(p models.ContentPost) (int64, error) {
	_, err := s.db.Exec(
		`INSERT INTO content_posts (shop_id, sku_id, brief_id, channel, external_id, permalink, hook, published_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(shop_id, external_id) DO UPDATE SET
		   sku_id = excluded.sku_id,
		   brief_id = excluded.brief_id,
		   channel = excluded.channel,
		   permalink = excluded.permalink,
		   hook = excluded.hook,
		   published_at = excluded.published_at`,
		p.ShopID, p.SKUID, p.BriefID, nullIfEmpty(p.Channel, "instagram"), p.ExternalID, p.Permalink, p.Hook, formatUTC(p.PublishedAt),
	)
	if err != nil {
		return 0, fmt.Errorf("upsert content post: %w", err)
	}
	var id int64
	err = s.db.QueryRow(`SELECT id FROM content_posts WHERE shop_id = ? AND external_id = ?`, p.ShopID, p.ExternalID).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("upsert content post id: %w", err)
	}
	return id, nil
}

func (s *SQLiteStore) ListContentPosts(shopID int64) ([]models.ContentPost, error) {
	rows, err := s.db.Query(
		`SELECT id, shop_id, sku_id, brief_id, channel, external_id, permalink, hook, published_at
		 FROM content_posts WHERE shop_id = ? ORDER BY published_at DESC, id DESC`,
		shopID,
	)
	if err != nil {
		return nil, fmt.Errorf("list content posts: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []models.ContentPost
	for rows.Next() {
		var p models.ContentPost
		var published string
		if err := rows.Scan(&p.ID, &p.ShopID, &p.SKUID, &p.BriefID, &p.Channel, &p.ExternalID, &p.Permalink, &p.Hook, &published); err != nil {
			return nil, fmt.Errorf("scan content post: %w", err)
		}
		if t, err := parseDBTime(published); err == nil {
			p.PublishedAt = t
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
