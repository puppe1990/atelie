package store

import (
	"errors"
	"testing"
	"time"

	"github.com/puppe1990/atelie/internal/models"
)

func TestStore_CreateShopAndLatestForUser(t *testing.T) {
	s := newTestStore(t)
	userID, err := s.CreateUser("seller@example.com", "hash")
	if err != nil {
		t.Fatal(err)
	}
	id, err := s.CreateShop(models.Shop{
		UserID: userID, Name: "Loja Demo", TikTokShopID: "sandbox-1",
		Status: "sandbox", Timezone: "America/Sao_Paulo",
	})
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.LatestShopForUser(userID)
	if err != nil {
		t.Fatal(err)
	}
	if got.ID != id || got.Name != "Loja Demo" || got.Status != "sandbox" {
		t.Fatalf("%+v", got)
	}
	if _, err := s.LatestShopForUser(userID + 99); !errors.Is(err, ErrNotFound) {
		t.Fatalf("err = %v, want ErrNotFound", err)
	}
	if _, err := s.FindShopByID(id + 99); !errors.Is(err, ErrNotFound) {
		t.Fatalf("FindShopByID err = %v, want ErrNotFound", err)
	}
	byID, err := s.FindShopByID(id)
	if err != nil || byID.ID != id || byID.Name != "Loja Demo" {
		t.Fatalf("FindShopByID=%+v err=%v", byID, err)
	}
}

func TestStore_UpsertCreatorAndLiveIdempotent(t *testing.T) {
	s := newTestStore(t)
	userID, _ := s.CreateUser("seller2@example.com", "hash")
	shopID, _ := s.CreateShop(models.Shop{UserID: userID, Name: "S", TikTokShopID: "x", Status: "sandbox", Timezone: "UTC"})
	c := models.Creator{ShopID: shopID, TikTokCreatorID: "c1", Handle: "ana_vendas", DisplayName: "Ana"}
	id1, err := s.UpsertCreator(c)
	if err != nil {
		t.Fatal(err)
	}
	c.DisplayName = "Ana V."
	id2, err := s.UpsertCreator(c)
	if err != nil {
		t.Fatal(err)
	}
	if id1 != id2 {
		t.Fatalf("ids %d vs %d", id1, id2)
	}
	start := time.Date(2026, 8, 15, 12, 0, 0, 0, time.UTC)
	live := models.Live{ShopID: shopID, CreatorID: id1, TikTokLiveID: "L1", Title: "Live 1", StartedAt: start, GMVCents: 1000, OrdersCount: 1, ViewersCount: 10}
	lid1, err := s.UpsertLive(live)
	if err != nil {
		t.Fatal(err)
	}
	live.GMVCents = 2000
	lid2, err := s.UpsertLive(live)
	if err != nil {
		t.Fatal(err)
	}
	if lid1 != lid2 {
		t.Fatalf("live ids %d vs %d", lid1, lid2)
	}
	lives, err := s.ListLivesByShop(shopID)
	if err != nil {
		t.Fatal(err)
	}
	if len(lives) != 1 || lives[0].GMVCents != 2000 {
		t.Fatalf("%+v", lives)
	}
}

func TestStore_FailedSyncDoesNotDeleteLives(t *testing.T) {
	s := newTestStore(t)
	userID, _ := s.CreateUser("seller3@example.com", "hash")
	shopID, _ := s.CreateShop(models.Shop{UserID: userID, Name: "S", TikTokShopID: "x", Status: "sandbox", Timezone: "UTC"})
	cid, _ := s.UpsertCreator(models.Creator{ShopID: shopID, TikTokCreatorID: "c1", Handle: "ana_vendas"})
	_, _ = s.UpsertLive(models.Live{ShopID: shopID, CreatorID: cid, TikTokLiveID: "L1", StartedAt: time.Now().UTC(), GMVCents: 500})
	runID, err := s.InsertSyncRun(models.SyncRun{ShopID: shopID, Status: "running", StartedAt: time.Now().UTC()})
	if err != nil {
		t.Fatal(err)
	}
	if err := s.FinishSyncRun(runID, "failed", 0, 0, "sandbox down"); err != nil {
		t.Fatal(err)
	}
	if err := s.UpdateShopSync(shopID, "error", "sandbox down"); err != nil {
		t.Fatal(err)
	}
	lives, err := s.ListLivesByShop(shopID)
	if err != nil {
		t.Fatal(err)
	}
	if len(lives) != 1 {
		t.Fatalf("lives deleted: %d", len(lives))
	}
	shop, err := s.FindShopForUser(shopID, userID)
	if err != nil {
		t.Fatal(err)
	}
	if shop.Status != "error" || shop.LastSyncError != "sandbox down" {
		t.Fatalf("%+v", shop)
	}
}

func TestStore_ListCreatorsScopedToShop(t *testing.T) {
	s := newTestStore(t)
	u1, _ := s.CreateUser("a@example.com", "h")
	u2, _ := s.CreateUser("b@example.com", "h")
	s1, _ := s.CreateShop(models.Shop{UserID: u1, Name: "A", TikTokShopID: "a", Status: "sandbox", Timezone: "UTC"})
	s2, _ := s.CreateShop(models.Shop{UserID: u2, Name: "B", TikTokShopID: "b", Status: "sandbox", Timezone: "UTC"})
	_, _ = s.UpsertCreator(models.Creator{ShopID: s1, TikTokCreatorID: "1", Handle: "mine"})
	_, _ = s.UpsertCreator(models.Creator{ShopID: s2, TikTokCreatorID: "1", Handle: "theirs"})
	list, err := s.ListCreatorsByShop(s1)
	if err != nil {
		t.Fatal(err)
	}
	if len(list) != 1 || list[0].Handle != "mine" {
		t.Fatalf("%+v", list)
	}
	if _, err := s.FindShopForUser(s2, u1); !errors.Is(err, ErrNotFound) {
		t.Fatalf("leaked shop: %v", err)
	}
}
