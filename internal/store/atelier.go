package store

import (
	"fmt"

	"github.com/puppe1990/atelie/internal/models"
)

func (s *SQLiteStore) UpsertStoreStory(story models.StoreStory) error {
	_, err := s.db.Exec(
		`INSERT INTO store_stories (shop_id, shop_description, demonstrate)
		 VALUES (?, ?, ?)
		 ON CONFLICT(shop_id) DO UPDATE SET
		   shop_description = excluded.shop_description,
		   demonstrate = excluded.demonstrate`,
		story.ShopID, story.ShopDescription, story.Demonstrate,
	)
	if err != nil {
		return fmt.Errorf("upsert store story: %w", err)
	}
	return nil
}

func (s *SQLiteStore) FindStoreStory(shopID int64) (models.StoreStory, error) {
	var st models.StoreStory
	err := s.db.QueryRow(
		`SELECT shop_id, shop_description, demonstrate FROM store_stories WHERE shop_id = ?`,
		shopID,
	).Scan(&st.ShopID, &st.ShopDescription, &st.Demonstrate)
	if err != nil {
		return models.StoreStory{}, fmt.Errorf("find store story: %w", mapNotFound(err))
	}
	return st, nil
}

func (s *SQLiteStore) InsertContentBrief(b models.ContentBrief) (int64, error) {
	res, err := s.db.Exec(
		`INSERT INTO content_briefs (shop_id, sku_id, channel, hook, body, cta)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		b.ShopID, b.SKUID, nullIfEmpty(b.Channel, "instagram"), b.Hook, b.Body, b.CTA,
	)
	if err != nil {
		return 0, fmt.Errorf("insert content brief: %w", err)
	}
	return res.LastInsertId()
}

func (s *SQLiteStore) ListContentBriefs(shopID int64) ([]models.ContentBrief, error) {
	rows, err := s.db.Query(
		`SELECT id, shop_id, sku_id, channel, hook, body, cta FROM content_briefs
		 WHERE shop_id = ? ORDER BY id DESC`,
		shopID,
	)
	if err != nil {
		return nil, fmt.Errorf("list content briefs: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []models.ContentBrief
	for rows.Next() {
		var b models.ContentBrief
		if err := rows.Scan(&b.ID, &b.ShopID, &b.SKUID, &b.Channel, &b.Hook, &b.Body, &b.CTA); err != nil {
			return nil, fmt.Errorf("scan brief: %w", err)
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) InsertAd(ad models.Ad) (int64, error) {
	res, err := s.db.Exec(
		`INSERT INTO ads (shop_id, channel, name, spend_cents, gmv_cents, started_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		ad.ShopID, ad.Channel, ad.Name, ad.SpendCents, ad.GMVCents, formatUTC(ad.StartedAt),
	)
	if err != nil {
		return 0, fmt.Errorf("insert ad: %w", err)
	}
	return res.LastInsertId()
}

func (s *SQLiteStore) ListAds(shopID int64) ([]models.Ad, error) {
	rows, err := s.db.Query(
		`SELECT id, shop_id, channel, name, spend_cents, gmv_cents, started_at
		 FROM ads WHERE shop_id = ? ORDER BY started_at DESC, id DESC`,
		shopID,
	)
	if err != nil {
		return nil, fmt.Errorf("list ads: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []models.Ad
	for rows.Next() {
		var ad models.Ad
		var started string
		if err := rows.Scan(&ad.ID, &ad.ShopID, &ad.Channel, &ad.Name, &ad.SpendCents, &ad.GMVCents, &started); err != nil {
			return nil, fmt.Errorf("scan ad: %w", err)
		}
		if t, err := parseDBTime(started); err == nil {
			ad.StartedAt = t
		}
		out = append(out, ad)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) InsertCashEntry(e models.CashEntry) (int64, error) {
	res, err := s.db.Exec(
		`INSERT INTO cash_entries (shop_id, kind, category, amount_cents, happened_at, note)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		e.ShopID, e.Kind, e.Category, e.AmountCents, formatUTC(e.HappenedAt), e.Note,
	)
	if err != nil {
		return 0, fmt.Errorf("insert cash entry: %w", err)
	}
	return res.LastInsertId()
}

func (s *SQLiteStore) ListCashEntries(shopID int64) ([]models.CashEntry, error) {
	rows, err := s.db.Query(
		`SELECT id, shop_id, kind, category, amount_cents, happened_at, note
		 FROM cash_entries WHERE shop_id = ? ORDER BY happened_at DESC, id DESC`,
		shopID,
	)
	if err != nil {
		return nil, fmt.Errorf("list cash: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []models.CashEntry
	for rows.Next() {
		var e models.CashEntry
		var happened string
		if err := rows.Scan(&e.ID, &e.ShopID, &e.Kind, &e.Category, &e.AmountCents, &happened, &e.Note); err != nil {
			return nil, fmt.Errorf("scan cash: %w", err)
		}
		if t, err := parseDBTime(happened); err == nil {
			e.HappenedAt = t
		}
		out = append(out, e)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) InsertSKUSale(sale models.SKUSale) (int64, error) {
	res, err := s.db.Exec(
		`INSERT INTO sku_sales (shop_id, sku_id, units, channel, sold_at, gmv_cents, cost_cents)
		 VALUES (?, ?, ?, ?, ?, ?, ?)`,
		sale.ShopID, sale.SKUID, sale.Units, sale.Channel, formatUTC(sale.SoldAt), sale.GMVCents, sale.CostCents,
	)
	if err != nil {
		return 0, fmt.Errorf("insert sku sale: %w", err)
	}
	return res.LastInsertId()
}

func (s *SQLiteStore) ListSKUSales(shopID int64) ([]models.SKUSale, error) {
	rows, err := s.db.Query(
		`SELECT id, shop_id, sku_id, units, channel, sold_at, gmv_cents, cost_cents
		 FROM sku_sales WHERE shop_id = ? ORDER BY sold_at DESC, id DESC`,
		shopID,
	)
	if err != nil {
		return nil, fmt.Errorf("list sku sales: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []models.SKUSale
	for rows.Next() {
		var sale models.SKUSale
		var sold string
		if err := rows.Scan(&sale.ID, &sale.ShopID, &sale.SKUID, &sale.Units, &sale.Channel, &sold, &sale.GMVCents, &sale.CostCents); err != nil {
			return nil, fmt.Errorf("scan sku sale: %w", err)
		}
		if t, err := parseDBTime(sold); err == nil {
			sale.SoldAt = t
		}
		out = append(out, sale)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) UpsertMonthBook(b models.MonthBook) error {
	work := b.WorkSecondsPerDay
	if work <= 0 {
		work = 28800
	}
	_, err := s.db.Exec(
		`INSERT INTO month_books (shop_id, year_month, fixed_rent_cents, fixed_prolabore_cents, fixed_tools_cents, work_seconds_per_day)
		 VALUES (?, ?, ?, ?, ?, ?)
		 ON CONFLICT(shop_id, year_month) DO UPDATE SET
		   fixed_rent_cents = excluded.fixed_rent_cents,
		   fixed_prolabore_cents = excluded.fixed_prolabore_cents,
		   fixed_tools_cents = excluded.fixed_tools_cents,
		   work_seconds_per_day = excluded.work_seconds_per_day`,
		b.ShopID, b.YearMonth, b.FixedRentCents, b.FixedProlaboreCents, b.FixedToolsCents, work,
	)
	if err != nil {
		return fmt.Errorf("upsert month book: %w", err)
	}
	return nil
}

func (s *SQLiteStore) FindMonthBook(shopID int64, yearMonth string) (models.MonthBook, error) {
	var b models.MonthBook
	err := s.db.QueryRow(
		`SELECT shop_id, year_month, fixed_rent_cents, fixed_prolabore_cents, fixed_tools_cents, work_seconds_per_day
		 FROM month_books WHERE shop_id = ? AND year_month = ?`,
		shopID, yearMonth,
	).Scan(&b.ShopID, &b.YearMonth, &b.FixedRentCents, &b.FixedProlaboreCents, &b.FixedToolsCents, &b.WorkSecondsPerDay)
	if err != nil {
		return models.MonthBook{}, fmt.Errorf("find month book: %w", mapNotFound(err))
	}
	return b, nil
}

func nullIfEmpty(v, fallback string) string {
	if v == "" {
		return fallback
	}
	return v
}
