package db

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/puppe1990/atelie/internal/content"
	"github.com/puppe1990/atelie/internal/jobs"
	"github.com/puppe1990/atelie/internal/models"
	"github.com/puppe1990/atelie/internal/store"
	"github.com/puppe1990/atelie/internal/tiktok"
)

// RunSeeds populates demo data. Safe to run multiple times.
func RunSeeds(s store.Store) error {
	// cais:recurring-seeds
	// cais:seeds
	if _, err := s.InsertContact(models.Contact{
		Name:  "Demo",
		Email: "demo@example.com",
	}); err != nil {
		return err
	}
	return SeedDemoShop(s)
}

func SeedDemoShop(s store.Store) error {
	user, err := s.FindUserByEmail("demo@example.com")
	if err != nil {
		return nil
	}
	shop, err := s.LatestShopForUser(user.ID)
	if errors.Is(err, store.ErrNotFound) {
		id, cerr := s.CreateShop(models.Shop{
			UserID: user.ID, Name: "Ateliê das 3 Peças", TikTokShopID: "sandbox-demo",
			Status: "sandbox", Timezone: "America/Sao_Paulo",
		})
		if cerr != nil {
			return cerr
		}
		shop.ID = id
		shop.Status = "sandbox"
	} else if err != nil {
		return err
	}
	if shop.Status != "sandbox" {
		return nil
	}
	payload, _ := json.Marshal(jobs.SyncShopLivesPayload{ShopID: shop.ID})
	if err := jobs.PerformSyncShopLives(s, tiktok.Sandbox{})(context.Background(), payload); err != nil {
		return err
	}
	return SeedAtelier(s, shop)
}

func SeedAtelier(s store.Store, shop models.Shop) error {
	existing, err := s.ListSKUsByShop(shop.ID)
	if err != nil {
		return err
	}
	if len(existing) > 0 {
		return nil
	}
	now := time.Now().UTC()
	midi, err := s.UpsertSKU(models.SKU{ShopID: shop.ID, Code: "MIDI", Name: "Vestido Midi", Story: "caimento fluido na live", CostCents: 4500, PriceCents: 12900, SecondsPerPiece: 1080})
	if err != nil {
		return err
	}
	linho, err := s.UpsertSKU(models.SKU{ShopID: shop.ID, Code: "LINHO", Name: "Conjunto Linho", Story: "tecido e caimento de verão", CostCents: 6200, PriceCents: 18900, SecondsPerPiece: 1320})
	if err != nil {
		return err
	}
	over, err := s.UpsertSKU(models.SKU{ShopID: shop.ID, Code: "OVER", Name: "Camisa Oversized", Story: "o básico que segura margem", CostCents: 2800, PriceCents: 8900, SecondsPerPiece: 480})
	if err != nil {
		return err
	}
	if err := s.UpsertMonthBook(models.MonthBook{
		ShopID: shop.ID, YearMonth: now.Format("2006-01"),
		FixedRentCents: 150000, FixedProlaboreCents: 80000, FixedToolsCents: 20000,
		WorkSecondsPerDay: 28800,
	}); err != nil {
		return err
	}
	sales := []models.SKUSale{
		{ShopID: shop.ID, SKUID: midi, Units: 31, Channel: "live", SoldAt: now, GMVCents: 400000, CostCents: 140000},
		{ShopID: shop.ID, SKUID: linho, Units: 13, Channel: "shopee", SoldAt: now, GMVCents: 250000, CostCents: 90000},
		{ShopID: shop.ID, SKUID: over, Units: 16, Channel: "tiktok", SoldAt: now, GMVCents: 150000, CostCents: 50000},
	}
	for _, sale := range sales {
		if _, err := s.InsertSKUSale(sale); err != nil {
			return err
		}
	}
	ads := []models.Ad{
		{ShopID: shop.ID, Channel: "shopee", Name: "Catálogo Shopee", SpendCents: 15000, GMVCents: 30000, StartedAt: now},
		{ShopID: shop.ID, Channel: "tiktok", Name: "Spark live", SpendCents: 20000, GMVCents: 80000, StartedAt: now},
		{ShopID: shop.ID, Channel: "nini", Name: "Nini atacado", SpendCents: 5000, GMVCents: 10000, StartedAt: now},
	}
	for _, ad := range ads {
		if _, err := s.InsertAd(ad); err != nil {
			return err
		}
	}
	if _, err := s.InsertCashEntry(models.CashEntry{ShopID: shop.ID, Kind: "inflow", Category: "venda", AmountCents: 800000, HappenedAt: now, Note: "lives e marketplaces"}); err != nil {
		return err
	}
	if _, err := s.InsertCashEntry(models.CashEntry{ShopID: shop.ID, Kind: "outflow", Category: "tecido", AmountCents: 280000, HappenedAt: now, Note: "CMV do mês"}); err != nil {
		return err
	}
	desc := "Ateliê de 3 peças atemporais"
	demo := "caimento e tecido na live"
	if err := s.UpsertStoreStory(models.StoreStory{ShopID: shop.ID, ShopDescription: desc, Demonstrate: demo}); err != nil {
		return err
	}
	for _, sku := range []struct {
		id   int64
		name string
	}{{midi, "Vestido Midi"}, {linho, "Conjunto Linho"}, {over, "Camisa Oversized"}} {
		brief := content.BuildBrief(desc, demo, sku.name)
		if _, err := s.InsertContentBrief(models.ContentBrief{
			ShopID: shop.ID, SKUID: sku.id, Channel: "instagram",
			Hook: brief.Hook, Body: brief.Body, CTA: brief.CTA,
		}); err != nil {
			return err
		}
	}
	return nil
}
