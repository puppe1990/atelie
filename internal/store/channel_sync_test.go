package store

import (
	"testing"
	"time"

	"github.com/puppe1990/atelie/internal/models"
)

func TestStore_FindSKUByCode(t *testing.T) {
	s := newTestStore(t)
	uid, _ := s.CreateUser("sku-code@example.com", "h")
	shopID, _ := s.CreateShop(models.Shop{UserID: uid, Name: "A", TikTokShopID: "s", Status: "sandbox", Timezone: "UTC"})
	id, _ := s.UpsertSKU(models.SKU{ShopID: shopID, Code: "MIDI", Name: "Vestido", CostCents: 4500, PriceCents: 12900})
	got, err := s.FindSKUByCode(shopID, "MIDI")
	if err != nil || got.ID != id {
		t.Fatalf("%+v err=%v", got, err)
	}
	if _, err := s.FindSKUByCode(shopID, "NOPE"); err == nil {
		t.Fatal("expected missing sku")
	}
}

func TestStore_UpsertSaleAdCashSewnAndPostIdempotent(t *testing.T) {
	s := newTestStore(t)
	uid, _ := s.CreateUser("sync@example.com", "h")
	shopID, _ := s.CreateShop(models.Shop{UserID: uid, Name: "A", TikTokShopID: "s", Status: "sandbox", Timezone: "UTC"})
	skuID, _ := s.UpsertSKU(models.SKU{ShopID: shopID, Code: "MIDI", Name: "Vestido", CostCents: 4500, PriceCents: 12900})
	now := time.Date(2026, 8, 25, 12, 0, 0, 0, time.UTC)

	sale := models.SKUSale{ShopID: shopID, SKUID: skuID, ExternalID: "live-midi-1", Units: 10, Channel: "live", SoldAt: now, GMVCents: 129000, CostCents: 45000}
	id1, err := s.UpsertSKUSale(sale)
	if err != nil {
		t.Fatal(err)
	}
	sale.GMVCents = 130000
	id2, err := s.UpsertSKUSale(sale)
	if err != nil || id1 != id2 {
		t.Fatalf("ids %d %d err=%v", id1, id2, err)
	}
	sales, _ := s.ListSKUSales(shopID)
	if len(sales) != 1 || sales[0].GMVCents != 130000 {
		t.Fatalf("%+v", sales)
	}

	ad := models.Ad{ShopID: shopID, Channel: "tiktok", ExternalID: "tiktok-spark", Name: "Spark", SpendCents: 20000, GMVCents: 80000, StartedAt: now}
	aid1, err := s.UpsertAd(ad)
	if err != nil {
		t.Fatal(err)
	}
	ad.SpendCents = 21000
	aid2, err := s.UpsertAd(ad)
	if err != nil || aid1 != aid2 {
		t.Fatalf("ad ids %d %d err=%v", aid1, aid2, err)
	}

	cash := models.CashEntry{ShopID: shopID, Kind: "inflow", Category: "venda", AmountCents: 129000, HappenedAt: now, Note: "live", Source: "sale:live-midi-1"}
	cid1, err := s.UpsertCashEntry(cash)
	if err != nil {
		t.Fatal(err)
	}
	cash.AmountCents = 130000
	cid2, err := s.UpsertCashEntry(cash)
	if err != nil || cid1 != cid2 {
		t.Fatalf("cash ids %d %d err=%v", cid1, cid2, err)
	}

	lot := models.SewnLot{ShopID: shopID, SKUID: skuID, ExternalID: "sewn-midi-1", Pieces: 18, FinishedAt: now}
	lid1, err := s.UpsertSewnLot(lot)
	if err != nil {
		t.Fatal(err)
	}
	lot.Pieces = 20
	lid2, err := s.UpsertSewnLot(lot)
	if err != nil || lid1 != lid2 {
		t.Fatalf("lot ids %d %d err=%v", lid1, lid2, err)
	}
	lots, err := s.ListSewnLots(shopID)
	if err != nil || len(lots) != 1 || lots[0].Pieces != 20 {
		t.Fatalf("%+v err=%v", lots, err)
	}

	post := models.ContentPost{ShopID: shopID, SKUID: skuID, Channel: "instagram", ExternalID: "ig-1", Permalink: "https://instagram.sandbox/p/ig-1", Hook: "h", PublishedAt: now}
	pid1, err := s.UpsertContentPost(post)
	if err != nil {
		t.Fatal(err)
	}
	post.Permalink = "https://instagram.sandbox/p/ig-1b"
	pid2, err := s.UpsertContentPost(post)
	if err != nil || pid1 != pid2 {
		t.Fatalf("post ids %d %d err=%v", pid1, pid2, err)
	}
	posts, err := s.ListContentPosts(shopID)
	if err != nil || len(posts) != 1 || posts[0].Permalink != "https://instagram.sandbox/p/ig-1b" {
		t.Fatalf("%+v err=%v", posts, err)
	}
}
