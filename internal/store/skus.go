package store

import (
	"fmt"

	"github.com/puppe1990/atelie/internal/models"
)

func (s *SQLiteStore) UpsertSKU(sku models.SKU) (int64, error) {
	_, err := s.db.Exec(
		`INSERT INTO skus (shop_id, code, name, story, cost_cents, price_cents, seconds_per_piece)
		 VALUES (?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(shop_id, code) DO UPDATE SET
		   name = excluded.name,
		   story = excluded.story,
		   cost_cents = excluded.cost_cents,
		   price_cents = excluded.price_cents,
		   seconds_per_piece = excluded.seconds_per_piece`,
		sku.ShopID, sku.Code, sku.Name, sku.Story, sku.CostCents, sku.PriceCents, sku.SecondsPerPiece,
	)
	if err != nil {
		return 0, fmt.Errorf("upsert sku: %w", err)
	}
	var id int64
	err = s.db.QueryRow(`SELECT id FROM skus WHERE shop_id = ? AND code = ?`, sku.ShopID, sku.Code).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("upsert sku id: %w", err)
	}
	return id, nil
}

func (s *SQLiteStore) FindSKUByCode(shopID int64, code string) (models.SKU, error) {
	var sku models.SKU
	err := s.db.QueryRow(
		`SELECT id, shop_id, code, name, story, cost_cents, price_cents, seconds_per_piece
		 FROM skus WHERE shop_id = ? AND code = ?`,
		shopID, code,
	).Scan(&sku.ID, &sku.ShopID, &sku.Code, &sku.Name, &sku.Story, &sku.CostCents, &sku.PriceCents, &sku.SecondsPerPiece)
	if err != nil {
		return models.SKU{}, fmt.Errorf("find sku by code: %w", mapNotFound(err))
	}
	return sku, nil
}

func (s *SQLiteStore) ListSKUsByShop(shopID int64) ([]models.SKU, error) {
	rows, err := s.db.Query(
		`SELECT id, shop_id, code, name, story, cost_cents, price_cents, seconds_per_piece
		 FROM skus WHERE shop_id = ? ORDER BY id`,
		shopID,
	)
	if err != nil {
		return nil, fmt.Errorf("list skus: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []models.SKU
	for rows.Next() {
		var sku models.SKU
		if err := rows.Scan(&sku.ID, &sku.ShopID, &sku.Code, &sku.Name, &sku.Story, &sku.CostCents, &sku.PriceCents, &sku.SecondsPerPiece); err != nil {
			return nil, fmt.Errorf("scan sku: %w", err)
		}
		out = append(out, sku)
	}
	return out, rows.Err()
}
