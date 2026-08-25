package store

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/puppe1990/atelie/internal/models"
)

const syncRunSelect = `id, shop_id, status, creators_upserted, lives_upserted,
	error_message, started_at, finished_at`

func (s *SQLiteStore) InsertSyncRun(run models.SyncRun) (int64, error) {
	started := run.StartedAt
	if started.IsZero() {
		started = time.Now().UTC()
	}
	result, err := s.db.Exec(
		`INSERT INTO sync_runs (shop_id, status, started_at) VALUES (?, ?, ?)`,
		run.ShopID, "running", formatUTC(started),
	)
	if err != nil {
		return 0, fmt.Errorf("insert sync run: %w", err)
	}
	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("insert sync run: %w", err)
	}
	return id, nil
}

func (s *SQLiteStore) FinishSyncRun(id int64, status string, creators, lives int, errMsg string) error {
	_, err := s.db.Exec(
		`UPDATE sync_runs
		 SET status = ?, creators_upserted = ?, lives_upserted = ?, error_message = ?, finished_at = ?
		 WHERE id = ?`,
		status, creators, lives, errMsg, formatUTC(time.Now().UTC()), id,
	)
	if err != nil {
		return fmt.Errorf("finish sync run: %w", err)
	}
	return nil
}

func (s *SQLiteStore) LatestSyncRun(shopID int64) (models.SyncRun, error) {
	row := s.db.QueryRow(
		`SELECT `+syncRunSelect+` FROM sync_runs WHERE shop_id = ? ORDER BY id DESC LIMIT 1`,
		shopID,
	)
	run, err := scanSyncRun(row)
	if err != nil {
		return models.SyncRun{}, fmt.Errorf("latest sync run: %w", mapNotFound(err))
	}
	return run, nil
}

func scanSyncRun(row rowScanner) (models.SyncRun, error) {
	var run models.SyncRun
	var started string
	var finished sql.NullString
	err := row.Scan(
		&run.ID, &run.ShopID, &run.Status, &run.CreatorsUpserted, &run.LivesUpserted,
		&run.ErrorMessage, &started, &finished,
	)
	if err != nil {
		return models.SyncRun{}, err
	}
	run.StartedAt, err = parseDBTime(started)
	if err != nil {
		return models.SyncRun{}, err
	}
	if t, ok, err := parseNullTime(finished); err != nil {
		return models.SyncRun{}, err
	} else if ok {
		run.FinishedAt = &t
	}
	return run, nil
}
