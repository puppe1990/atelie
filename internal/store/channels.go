package store

import (
	"fmt"

	"github.com/puppe1990/atelie/internal/models"
)

func (s *SQLiteStore) UpsertChannelAccount(a models.ChannelAccount) (int64, error) {
	_, err := s.db.Exec(
		`INSERT INTO channel_accounts (shop_id, channel, status, access_token, refresh_token, external_id, last_error)
		 VALUES (?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(shop_id, channel) DO UPDATE SET
		   status = excluded.status,
		   access_token = excluded.access_token,
		   refresh_token = excluded.refresh_token,
		   external_id = excluded.external_id,
		   last_error = excluded.last_error`,
		a.ShopID, a.Channel, a.Status, a.AccessToken, a.RefreshToken, a.ExternalID, a.LastError,
	)
	if err != nil {
		return 0, fmt.Errorf("upsert channel account: %w", err)
	}
	var id int64
	err = s.db.QueryRow(`SELECT id FROM channel_accounts WHERE shop_id = ? AND channel = ?`, a.ShopID, a.Channel).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("upsert channel account id: %w", err)
	}
	return id, nil
}

func (s *SQLiteStore) ListChannelAccounts(shopID int64) ([]models.ChannelAccount, error) {
	rows, err := s.db.Query(
		`SELECT id, shop_id, channel, status, access_token, refresh_token, external_id, last_error
		 FROM channel_accounts WHERE shop_id = ? ORDER BY channel`,
		shopID,
	)
	if err != nil {
		return nil, fmt.Errorf("list channel accounts: %w", err)
	}
	defer func() { _ = rows.Close() }()
	var out []models.ChannelAccount
	for rows.Next() {
		var a models.ChannelAccount
		if err := rows.Scan(&a.ID, &a.ShopID, &a.Channel, &a.Status, &a.AccessToken, &a.RefreshToken, &a.ExternalID, &a.LastError); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

func (s *SQLiteStore) FindChannelAccount(shopID int64, channel string) (models.ChannelAccount, error) {
	var a models.ChannelAccount
	err := s.db.QueryRow(
		`SELECT id, shop_id, channel, status, access_token, refresh_token, external_id, last_error
		 FROM channel_accounts WHERE shop_id = ? AND channel = ?`,
		shopID, channel,
	).Scan(&a.ID, &a.ShopID, &a.Channel, &a.Status, &a.AccessToken, &a.RefreshToken, &a.ExternalID, &a.LastError)
	if err != nil {
		return models.ChannelAccount{}, fmt.Errorf("find channel account: %w", mapNotFound(err))
	}
	return a, nil
}
