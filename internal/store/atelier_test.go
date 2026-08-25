package store

import (
	"testing"
	"time"

	"github.com/puppe1990/atelie/internal/models"
)

func TestStore_SKUUpsertAndList(t *testing.T) {
	s := newTestStore(t)
	uid, _ := s.CreateUser("sku@example.com", "h")
	shopID, _ := s.CreateShop(models.Shop{UserID: uid, Name: "A", TikTokShopID: "s", Status: "sandbox", Timezone: "UTC"})

	id1, err := s.UpsertSKU(models.SKU{
		ShopID: shopID, Code: "MIDI", Name: "Vestido Midi", CostCents: 4500, PriceCents: 12900, SecondsPerPiece: 1080,
	})
	if err != nil || id1 == 0 {
		t.Fatalf("id=%d err=%v", id1, err)
	}
	id2, err := s.UpsertSKU(models.SKU{
		ShopID: shopID, Code: "MIDI", Name: "Vestido Midi Longo", CostCents: 4700, PriceCents: 13900, SecondsPerPiece: 1100,
	})
	if err != nil || id2 != id1 {
		t.Fatalf("id2=%d id1=%d err=%v", id2, id1, err)
	}
	list, err := s.ListSKUsByShop(shopID)
	if err != nil || len(list) != 1 || list[0].Name != "Vestido Midi Longo" || list[0].CostCents != 4700 {
		t.Fatalf("%+v err=%v", list, err)
	}
}

func TestStore_SKUDoesNotLeakShops(t *testing.T) {
	s := newTestStore(t)
	u1, _ := s.CreateUser("a@example.com", "h")
	u2, _ := s.CreateUser("b@example.com", "h")
	s1, _ := s.CreateShop(models.Shop{UserID: u1, Name: "1", TikTokShopID: "1", Status: "sandbox", Timezone: "UTC"})
	s2, _ := s.CreateShop(models.Shop{UserID: u2, Name: "2", TikTokShopID: "2", Status: "sandbox", Timezone: "UTC"})
	_, _ = s.UpsertSKU(models.SKU{ShopID: s1, Code: "A", Name: "A", PriceCents: 1})
	_, _ = s.UpsertSKU(models.SKU{ShopID: s2, Code: "B", Name: "B", PriceCents: 2})
	list, err := s.ListSKUsByShop(s1)
	if err != nil || len(list) != 1 || list[0].Code != "A" {
		t.Fatalf("%+v err=%v", list, err)
	}
}

func TestStore_CashAdsStorySalesAndBook(t *testing.T) {
	s := newTestStore(t)
	uid, _ := s.CreateUser("ops@example.com", "h")
	shopID, _ := s.CreateShop(models.Shop{UserID: uid, Name: "A", TikTokShopID: "s", Status: "sandbox", Timezone: "UTC"})
	skuID, _ := s.UpsertSKU(models.SKU{ShopID: shopID, Code: "MIDI", Name: "Vestido", CostCents: 4500, PriceCents: 12900, SecondsPerPiece: 1080})

	now := time.Date(2026, 8, 24, 12, 0, 0, 0, time.UTC)
	if err := s.UpsertStoreStory(models.StoreStory{ShopID: shopID, ShopDescription: "3 peças", Demonstrate: "caimento"}); err != nil {
		t.Fatal(err)
	}
	story, err := s.FindStoreStory(shopID)
	if err != nil || story.Demonstrate != "caimento" {
		t.Fatalf("%+v err=%v", story, err)
	}

	if _, err := s.InsertCashEntry(models.CashEntry{ShopID: shopID, Kind: "inflow", Category: "venda", AmountCents: 12900, HappenedAt: now}); err != nil {
		t.Fatal(err)
	}
	cash, err := s.ListCashEntries(shopID)
	if err != nil || len(cash) != 1 || cash[0].AmountCents != 12900 {
		t.Fatalf("%+v err=%v", cash, err)
	}

	if _, err := s.InsertAd(models.Ad{ShopID: shopID, Channel: "tiktok", Name: "Live spark", SpendCents: 8000, GMVCents: 40000, StartedAt: now}); err != nil {
		t.Fatal(err)
	}
	ads, err := s.ListAds(shopID)
	if err != nil || len(ads) != 1 || ads[0].Channel != "tiktok" {
		t.Fatalf("%+v err=%v", ads, err)
	}

	if _, err := s.InsertSKUSale(models.SKUSale{ShopID: shopID, SKUID: skuID, Units: 2, Channel: "live", SoldAt: now, GMVCents: 25800, CostCents: 9000}); err != nil {
		t.Fatal(err)
	}
	sales, err := s.ListSKUSales(shopID)
	if err != nil || len(sales) != 1 || sales[0].Units != 2 {
		t.Fatalf("%+v err=%v", sales, err)
	}

	if err := s.UpsertMonthBook(models.MonthBook{
		ShopID: shopID, YearMonth: "2026-08", FixedRentCents: 150000, WorkSecondsPerDay: 28800,
	}); err != nil {
		t.Fatal(err)
	}
	book, err := s.FindMonthBook(shopID, "2026-08")
	if err != nil || book.FixedRentCents != 150000 || book.WorkSecondsPerDay != 28800 {
		t.Fatalf("%+v err=%v", book, err)
	}
}

func TestStore_InsertContentBrief(t *testing.T) {
	s := newTestStore(t)
	uid, _ := s.CreateUser("copy@example.com", "h")
	shopID, _ := s.CreateShop(models.Shop{UserID: uid, Name: "A", TikTokShopID: "s", Status: "sandbox", Timezone: "UTC"})
	id, err := s.InsertContentBrief(models.ContentBrief{ShopID: shopID, Channel: "instagram", Hook: "h", Body: "b", CTA: "c"})
	if err != nil || id == 0 {
		t.Fatalf("id=%d err=%v", id, err)
	}
	list, err := s.ListContentBriefs(shopID)
	if err != nil || len(list) != 1 || list[0].Hook != "h" {
		t.Fatalf("%+v err=%v", list, err)
	}
}
