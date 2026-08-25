package jobs

import (
	"context"

	caisjobs "github.com/puppe1990/cais/pkg/cais/jobs"
)

type Enqueuer interface {
	EnqueueSyncShopLives(ctx context.Context, shopID int64) error
	EnqueueSyncAtelier(ctx context.Context, shopID int64) error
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

func (e CaisEnqueuer) EnqueueSyncAtelier(ctx context.Context, shopID int64) error {
	_, err := caisjobs.Enqueue(ctx, e.Jobs, caisjobs.Options{
		Kind:        KindSyncAtelier,
		Payload:     SyncAtelierPayload{ShopID: shopID},
		MaxAttempts: 3,
	})
	return err
}

type MemoryEnqueuer struct {
	ShopIDs    []int64
	AtelierIDs []int64
}

func (m *MemoryEnqueuer) EnqueueSyncShopLives(ctx context.Context, shopID int64) error {
	m.ShopIDs = append(m.ShopIDs, shopID)
	return nil
}

func (m *MemoryEnqueuer) EnqueueSyncAtelier(ctx context.Context, shopID int64) error {
	m.AtelierIDs = append(m.AtelierIDs, shopID)
	return nil
}
