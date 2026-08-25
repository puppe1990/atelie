package store

import (
	"fmt"

	"github.com/puppe1990/atelie/internal/models"
)

const creatorSelect = `id, shop_id, tiktok_creator_id, handle, display_name, avatar_url`

func (s *SQLiteStore) UpsertCreator(c models.Creator) (int64, error) {
	_, err := s.db.Exec(
		`INSERT INTO creators (shop_id, tiktok_creator_id, handle, display_name, avatar_url)
		 VALUES (?, ?, ?, ?, ?)
		 ON CONFLICT(shop_id, tiktok_creator_id) DO UPDATE SET
		   handle = excluded.handle,
		   display_name = excluded.display_name,
		   avatar_url = excluded.avatar_url`,
		c.ShopID, c.TikTokCreatorID, c.Handle, c.DisplayName, c.AvatarURL,
	)
	if err != nil {
		return 0, fmt.Errorf("upsert creator: %w", err)
	}
	var id int64
	err = s.db.QueryRow(
		`SELECT id FROM creators WHERE shop_id = ? AND tiktok_creator_id = ?`,
		c.ShopID, c.TikTokCreatorID,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("upsert creator: %w", mapNotFound(err))
	}
	return id, nil
}

func (s *SQLiteStore) FindCreatorForShop(creatorID, shopID int64) (models.Creator, error) {
	row := s.db.QueryRow(
		`SELECT `+creatorSelect+` FROM creators WHERE id = ? AND shop_id = ?`,
		creatorID, shopID,
	)
	c, err := scanCreator(row)
	if err != nil {
		return models.Creator{}, fmt.Errorf("find creator for shop: %w", mapNotFound(err))
	}
	return c, nil
}

func (s *SQLiteStore) ListCreatorsByShop(shopID int64) ([]models.Creator, error) {
	rows, err := s.db.Query(
		`SELECT `+creatorSelect+` FROM creators WHERE shop_id = ? ORDER BY id`,
		shopID,
	)
	if err != nil {
		return nil, fmt.Errorf("list creators by shop: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var out []models.Creator
	for rows.Next() {
		c, err := scanCreator(rows)
		if err != nil {
			return nil, fmt.Errorf("list creators by shop: %w", err)
		}
		out = append(out, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list creators by shop: %w", err)
	}
	return out, nil
}

func scanCreator(row rowScanner) (models.Creator, error) {
	var c models.Creator
	err := row.Scan(&c.ID, &c.ShopID, &c.TikTokCreatorID, &c.Handle, &c.DisplayName, &c.AvatarURL)
	if err != nil {
		return models.Creator{}, err
	}
	return c, nil
}
