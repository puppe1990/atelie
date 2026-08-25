package jobs

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/puppe1990/atelie/internal/models"
	"github.com/puppe1990/atelie/internal/store"
	"github.com/puppe1990/atelie/internal/tiktok"
)

type stubCatalog struct {
	creators []tiktok.Creator
	lives    []tiktok.Live
	err      error
}

func (s stubCatalog) ListCreators(ctx context.Context, shop tiktok.ShopAuth, period tiktok.Period) ([]tiktok.Creator, error) {
	return s.creators, s.err
}
func (s stubCatalog) ListLives(ctx context.Context, shop tiktok.ShopAuth, period tiktok.Period) ([]tiktok.Live, error) {
	if s.err != nil {
		return nil, s.err
	}
	return s.lives, nil
}
func (s stubCatalog) ListOrders(ctx context.Context, shop tiktok.ShopAuth, period tiktok.Period) ([]tiktok.Order, error) {
	if s.err != nil {
		return nil, s.err
	}
	return nil, nil
}

func seedShop(t *testing.T) (store.Store, int64, int64) {
	t.Helper()
	s, err := store.NewSQLiteStore(":memory:", "test")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })
	uid, err := s.CreateUser("job@example.com", "hash")
	if err != nil {
		t.Fatal(err)
	}
	shopID, err := s.CreateShop(models.Shop{UserID: uid, Name: "Loja", TikTokShopID: "sbx", Status: "sandbox", Timezone: "UTC"})
	if err != nil {
		t.Fatal(err)
	}
	return s, uid, shopID
}

func TestPerformSyncShopLives_upsertsFixtures(t *testing.T) {
	s, _, shopID := seedShop(t)
	now := time.Date(2026, 8, 16, 15, 0, 0, 0, time.UTC)
	cat := stubCatalog{
		creators: []tiktok.Creator{{TikTokCreatorID: "creator_ana", Handle: "ana_vendas", DisplayName: "Ana"}},
		lives: []tiktok.Live{{
			TikTokLiveID: "L1", TikTokCreatorID: "creator_ana", Title: "Live",
			StartedAt: now.Add(-time.Hour), GMVCents: 1000, OrdersCount: 1, ViewersCount: 10,
		}},
	}
	payload, _ := json.Marshal(SyncShopLivesPayload{ShopID: shopID})
	if err := PerformSyncShopLives(s, cat)(context.Background(), payload); err != nil {
		t.Fatal(err)
	}
	creators, err := s.ListCreatorsByShop(shopID)
	if err != nil || len(creators) != 1 {
		t.Fatalf("creators=%v err=%v", creators, err)
	}
	lives, err := s.ListLivesByShop(shopID)
	if err != nil || len(lives) != 1 || lives[0].GMVCents != 1000 {
		t.Fatalf("lives=%v err=%v", lives, err)
	}
	run, err := s.LatestSyncRun(shopID)
	if err != nil || run.Status != "ok" {
		t.Fatalf("run=%+v err=%v", run, err)
	}
}

func TestPerformSyncShopLives_connectorErrorKeepsPriorLives(t *testing.T) {
	s, userID, shopID := seedShop(t)
	cid, _ := s.UpsertCreator(models.Creator{ShopID: shopID, TikTokCreatorID: "c1", Handle: "ana_vendas"})
	_, _ = s.UpsertLive(models.Live{ShopID: shopID, CreatorID: cid, TikTokLiveID: "old", StartedAt: time.Now().UTC(), GMVCents: 42})
	payload, _ := json.Marshal(SyncShopLivesPayload{ShopID: shopID})
	err := PerformSyncShopLives(s, stubCatalog{err: errors.New("tiktok 429")})(context.Background(), payload)
	if err == nil {
		t.Fatal("expected error")
	}
	lives, _ := s.ListLivesByShop(shopID)
	if len(lives) != 1 || lives[0].GMVCents != 42 {
		t.Fatalf("lost lives: %+v", lives)
	}
	run, _ := s.LatestSyncRun(shopID)
	if run.Status != "failed" {
		t.Fatalf("status=%s", run.Status)
	}
	shop, err := s.FindShopForUser(shopID, userID)
	if err != nil {
		t.Fatal(err)
	}
	if shop.Status != "error" {
		t.Fatalf("status=%s", shop.Status)
	}
}

func TestPerformSyncShopLives_successAfterErrorClearsShopStatus(t *testing.T) {
	s, _, shopID := seedShop(t)
	if err := s.UpdateShopSync(shopID, "error", "old"); err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 16, 15, 0, 0, 0, time.UTC)
	cat := stubCatalog{
		creators: []tiktok.Creator{{TikTokCreatorID: "creator_ana", Handle: "ana_vendas", DisplayName: "Ana"}},
		lives: []tiktok.Live{{
			TikTokLiveID: "L1", TikTokCreatorID: "creator_ana", Title: "Live",
			StartedAt: now.Add(-time.Hour), GMVCents: 1000, OrdersCount: 1, ViewersCount: 10,
		}},
	}
	payload, _ := json.Marshal(SyncShopLivesPayload{ShopID: shopID})
	if err := PerformSyncShopLives(s, cat)(context.Background(), payload); err != nil {
		t.Fatal(err)
	}
	shop, err := s.FindShopByID(shopID)
	if err != nil {
		t.Fatal(err)
	}
	if shop.Status != "sandbox" {
		t.Fatalf("status=%s, want sandbox", shop.Status)
	}
	if shop.LastSyncError != "" {
		t.Fatalf("LastSyncError=%q, want empty", shop.LastSyncError)
	}
}
