package store

import (
	"database/sql"
	"fmt"

	"github.com/puppe1990/atelie/internal/models"
)

const liveSelect = `id, shop_id, creator_id, tiktok_live_id, title, started_at, ended_at,
	gmv_cents, orders_count, viewers_count, likes_count, comments_count`

func (s *SQLiteStore) UpsertLive(l models.Live) (int64, error) {
	_, err := s.db.Exec(
		`INSERT INTO lives (
		   shop_id, creator_id, tiktok_live_id, title, started_at, ended_at,
		   gmv_cents, orders_count, viewers_count, likes_count, comments_count
		 ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		 ON CONFLICT(shop_id, tiktok_live_id) DO UPDATE SET
		   creator_id = excluded.creator_id,
		   title = excluded.title,
		   started_at = excluded.started_at,
		   ended_at = excluded.ended_at,
		   gmv_cents = excluded.gmv_cents,
		   orders_count = excluded.orders_count,
		   viewers_count = excluded.viewers_count,
		   likes_count = excluded.likes_count,
		   comments_count = excluded.comments_count`,
		l.ShopID, l.CreatorID, l.TikTokLiveID, l.Title,
		formatUTC(l.StartedAt), formatUTCPtr(l.EndedAt),
		l.GMVCents, l.OrdersCount, l.ViewersCount, l.LikesCount, l.CommentsCount,
	)
	if err != nil {
		return 0, fmt.Errorf("upsert live: %w", err)
	}
	var id int64
	err = s.db.QueryRow(
		`SELECT id FROM lives WHERE shop_id = ? AND tiktok_live_id = ?`,
		l.ShopID, l.TikTokLiveID,
	).Scan(&id)
	if err != nil {
		return 0, fmt.Errorf("upsert live: %w", mapNotFound(err))
	}
	return id, nil
}

func (s *SQLiteStore) ListLivesByShop(shopID int64) ([]models.Live, error) {
	return s.listLives(
		`SELECT `+liveSelect+` FROM lives WHERE shop_id = ? ORDER BY started_at DESC`,
		shopID,
	)
}

func (s *SQLiteStore) ListLivesByCreator(shopID, creatorID int64) ([]models.Live, error) {
	return s.listLives(
		`SELECT `+liveSelect+` FROM lives WHERE shop_id = ? AND creator_id = ? ORDER BY started_at DESC`,
		shopID, creatorID,
	)
}

func (s *SQLiteStore) listLives(query string, args ...any) ([]models.Live, error) {
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("list lives: %w", err)
	}
	defer func() { _ = rows.Close() }()

	var out []models.Live
	for rows.Next() {
		live, err := scanLive(rows)
		if err != nil {
			return nil, fmt.Errorf("list lives: %w", err)
		}
		out = append(out, live)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("list lives: %w", err)
	}
	return out, nil
}

func scanLive(row rowScanner) (models.Live, error) {
	var l models.Live
	var started string
	var ended sql.NullString
	var gmv, orders, viewers, likes, comments sql.NullInt64
	err := row.Scan(
		&l.ID, &l.ShopID, &l.CreatorID, &l.TikTokLiveID, &l.Title,
		&started, &ended, &gmv, &orders, &viewers, &likes, &comments,
	)
	if err != nil {
		return models.Live{}, err
	}
	l.StartedAt, err = parseDBTime(started)
	if err != nil {
		return models.Live{}, err
	}
	if t, ok, err := parseNullTime(ended); err != nil {
		return models.Live{}, err
	} else if ok {
		l.EndedAt = &t
	}
	l.GMVCents = gmv.Int64
	l.OrdersCount = orders.Int64
	l.ViewersCount = viewers.Int64
	l.LikesCount = likes.Int64
	l.CommentsCount = comments.Int64
	return l, nil
}
