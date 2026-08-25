package ops

import (
	"testing"

	"github.com/puppe1990/atelie/internal/models"
)

func TestBuild_threeSKUs(t *testing.T) {
	skus := []models.SKU{
		{ID: 1, Code: "MIDI", Name: "Vestido Midi", CostCents: 4500, PriceCents: 12900, SecondsPerPiece: 1080},
		{ID: 2, Code: "LINHO", Name: "Conjunto Linho", CostCents: 6200, PriceCents: 18900, SecondsPerPiece: 1320},
		{ID: 3, Code: "OVER", Name: "Camisa Oversized", CostCents: 2800, PriceCents: 8900, SecondsPerPiece: 480},
	}
	sales := []models.SKUSale{
		{SKUID: 1, GMVCents: 400000, CostCents: 140000},
		{SKUID: 2, GMVCents: 250000, CostCents: 90000},
		{SKUID: 3, GMVCents: 150000, CostCents: 50000},
	}
	ads := []models.Ad{
		{Channel: "shopee", SpendCents: 15000, GMVCents: 30000},
		{Channel: "tiktok", SpendCents: 20000, GMVCents: 80000},
		{Channel: "nini", SpendCents: 5000, GMVCents: 10000},
	}
	entries := []models.CashEntry{
		{Kind: "inflow", AmountCents: 800000},
		{Kind: "outflow", AmountCents: 280000},
	}
	book := models.MonthBook{
		FixedRentCents: 150000, FixedProlaboreCents: 80000, FixedToolsCents: 20000,
		WorkSecondsPerDay: 28800,
	}

	got := Build(skus, sales, ads, entries, book, 50000)
	if len(got.Cards) != 3 {
		t.Fatalf("cards=%d", len(got.Cards))
	}
	if got.Cards[0].ContributionCents != 8400 || got.Cards[0].PiecesPerDay != 26 {
		t.Fatalf("midi card %+v", got.Cards[0])
	}
	if got.DRE.ResultCents != 230000 {
		t.Fatalf("dre result %d", got.DRE.ResultCents)
	}
	if got.CashCents != 570000 {
		t.Fatalf("cash %d", got.CashCents)
	}
	if got.BestAdChannel != "tiktok" {
		t.Fatalf("best ad %s", got.BestAdChannel)
	}
	if !got.BlendOK || got.BlendBreakEven <= 0 {
		t.Fatalf("blend %+v", got)
	}
}
