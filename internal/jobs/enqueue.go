package jobs

import (
	"context"

	caisjobs "github.com/puppe1990/cais/pkg/cais/jobs"
)

type Enqueuer interface {
	EnqueueSyncShopLives(ctx context.Context, shopID int64) error
}

type CaisEnqueuer struct {
	Jobs *caisjobs.Store
}

func (e CaisEnqueuer) EnqueueSyncShopLives(ctx context.Context, shopID int64) error {
	_, err := caisjobs.Enqueue(ctx, e.Jobs, caisjobs.Options{
		Kind:        KindSyncShopLives,
		Payload:     SyncShopLivesPayload{ShopID: shopID},
		MaxAttempts: 3,
	})
	return err
}

type MemoryEnqueuer struct {
	ShopIDs []int64
}

func (m *MemoryEnqueuer) EnqueueSyncShopLives(ctx context.Context, shopID int64) error {
	m.ShopIDs = append(m.ShopIDs, shopID)
	return nil
}
