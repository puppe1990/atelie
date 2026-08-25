package store

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/puppe1990/atelie/internal/models"
)

const shopSelect = `id, user_id, name, tiktok_shop_id, status, timezone, token_ciphertext,
	last_sync_at, last_sync_error, created_at`

type rowScanner interface {
	Scan(dest ...any) error
}

func (s *SQLiteStore) CreateShop(shop models.Shop) (int64, error) {
	result, err := s.db.Exec(
		`INSERT INTO shops (user_id, name, tiktok_shop_id, status, timezone, token_ciphertext)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		shop.UserID, shop.Name, shop.TikTokShopID, shop.Status, shop.Timezone, shop.TokenCipher,
	)
	if err != nil {
		return 0, fmt.Errorf("create shop: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("create shop: %w", err)
	}
	return id, nil
}

func (s *SQLiteStore) LatestShopForUser(userID int64) (models.Shop, error) {
	row := s.db.QueryRow(
		`SELECT `+shopSelect+` FROM shops WHERE user_id = ? ORDER BY id DESC LIMIT 1`,
		userID,
	)
	shop, err := scanShop(row)
	if err != nil {
		return models.Shop{}, fmt.Errorf("latest shop for user: %w", mapNotFound(err))
	}
	return shop, nil
}

func (s *SQLiteStore) FindShopByID(id int64) (models.Shop, error) {
	row := s.db.QueryRow(
		`SELECT `+shopSelect+` FROM shops WHERE id = ?`,
		id,
	)
	shop, err := scanShop(row)
	if err != nil {
		return models.Shop{}, fmt.Errorf("find shop by id: %w", mapNotFound(err))
	}
	return shop, nil
}

func (s *SQLiteStore) FindShopForUser(shopID, userID int64) (models.Shop, error) {
	row := s.db.QueryRow(
		`SELECT `+shopSelect+` FROM shops WHERE id = ? AND user_id = ?`,
		shopID, userID,
	)
	shop, err := scanShop(row)
	if err != nil {
		return models.Shop{}, fmt.Errorf("find shop for user: %w", mapNotFound(err))
	}
	return shop, nil
}

func (s *SQLiteStore) UpdateShopSync(shopID int64, status, errMsg string) error {
	var err error
	if status == "error" {
		_, err = s.db.Exec(
			`UPDATE shops SET status = ?, last_sync_error = ? WHERE id = ?`,
			status, errMsg, shopID,
		)
	} else {
		_, err = s.db.Exec(
			`UPDATE shops SET status = ?, last_sync_error = ?, last_sync_at = datetime('now') WHERE id = ?`,
			status, errMsg, shopID,
		)
	}
	if err != nil {
		return fmt.Errorf("update shop sync: %w", err)
	}
	return nil
}

func scanShop(row rowScanner) (models.Shop, error) {
	var shop models.Shop
	var lastSync sql.NullString
	var created string
	err := row.Scan(
		&shop.ID, &shop.UserID, &shop.Name, &shop.TikTokShopID, &shop.Status,
		&shop.Timezone, &shop.TokenCipher, &lastSync, &shop.LastSyncError, &created,
	)
	if err != nil {
		return models.Shop{}, err
	}
	shop.CreatedAt, err = parseDBTime(created)
	if err != nil {
		return models.Shop{}, err
	}
	if t, ok, err := parseNullTime(lastSync); err != nil {
		return models.Shop{}, err
	} else if ok {
		shop.LastSyncAt = &t
	}
	return shop, nil
}

func parseDBTime(s string) (time.Time, error) {
	layouts := []string{time.RFC3339Nano, time.RFC3339, "2006-01-02 15:04:05", "2006-01-02T15:04:05"}
	for _, layout := range layouts {
		if t, err := time.Parse(layout, s); err == nil {
			return t.UTC(), nil
		}
	}
	return time.Time{}, fmt.Errorf("parse time %q", s)
}

func parseNullTime(ns sql.NullString) (time.Time, bool, error) {
	if !ns.Valid || ns.String == "" {
		return time.Time{}, false, nil
	}
	t, err := parseDBTime(ns.String)
	if err != nil {
		return time.Time{}, false, err
	}
	return t, true, nil
}

func formatUTC(t time.Time) string {
	return t.UTC().Format(time.RFC3339)
}

func formatUTCPtr(t *time.Time) any {
	if t == nil || t.IsZero() {
		return nil
	}
	return formatUTC(*t)
}
