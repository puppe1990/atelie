package rank

import (
	"testing"
	"time"

	"github.com/puppe1990/atelie/internal/models"
)

func TestRiskShare_topCreatorDominatesAndSkipsCancelled(t *testing.T) {
	start := time.Date(2026, 8, 10, 0, 0, 0, 0, time.UTC)
	got := RiskShare([]models.AffiliateOrder{
		{Handle: "ana_vendas", GMVCents: 8000, Status: "COMPLETED", CreatedAt: start.Add(time.Hour)},
		{Handle: "ana_vendas", GMVCents: 2000, Status: "COMPLETED", CreatedAt: start.Add(2 * time.Hour)},
		{Handle: "bia_engaja", GMVCents: 2000, Status: "COMPLETED", CreatedAt: start.Add(3 * time.Hour)},
		{Handle: "ana_vendas", GMVCents: 5000, Status: "CANCELLED", CreatedAt: start.Add(4 * time.Hour)},
		{Handle: "old", GMVCents: 99999, Status: "COMPLETED", CreatedAt: start.Add(-time.Hour)},
	}, start)
	if got.TotalGMVCents != 12000 {
		t.Fatalf("total=%d", got.TotalGMVCents)
	}
	if got.TopHandle != "ana_vendas" || got.Top1GMVCents != 10000 {
		t.Fatalf("top=%+v", got)
	}
	if got.Top1ShareBps != 8333 {
		t.Fatalf("share=%d", got.Top1ShareBps)
	}
	if got.CancelledGMVCents != 5000 || got.CancelledCount != 1 {
		t.Fatalf("cancelled=%+v", got)
	}
	if len(got.Creators) != 2 || got.Creators[0].AOVCents != 5000 {
		t.Fatalf("creators=%+v", got.Creators)
	}
}

func TestHourHeatmap_skipsCancelled(t *testing.T) {
	start := time.Date(2026, 8, 10, 0, 0, 0, 0, time.UTC)
	hours := HourHeatmap([]models.AffiliateOrder{
		{GMVCents: 1000, Status: "COMPLETED", CreatedAt: time.Date(2026, 8, 10, 15, 0, 0, 0, time.UTC)},
		{GMVCents: 9000, Status: "CANCELLED", CreatedAt: time.Date(2026, 8, 10, 15, 0, 0, 0, time.UTC)},
	}, start, time.UTC)
	if hours[15].GMVCents != 1000 || hours[15].OrderCount != 1 {
		t.Fatalf("hour=%+v", hours[15])
	}
}

func TestHourHeatmap_usesShopTimezone(t *testing.T) {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatal(err)
	}
	start := time.Date(2026, 8, 10, 0, 0, 0, 0, loc)
	hours := HourHeatmap([]models.AffiliateOrder{
		{GMVCents: 1000, CreatedAt: time.Date(2026, 8, 10, 15, 0, 0, 0, time.UTC)},
		{GMVCents: 2000, CreatedAt: time.Date(2026, 8, 10, 15, 30, 0, 0, time.UTC)},
		{GMVCents: 9000, CreatedAt: time.Date(2026, 8, 9, 12, 0, 0, 0, time.UTC)},
	}, start, loc)
	if len(hours) != 24 {
		t.Fatalf("hours=%d", len(hours))
	}
	if hours[12].OrderCount != 2 || hours[12].GMVCents != 3000 {
		t.Fatalf("noon=%+v", hours[12])
	}
}

func TestLiveSessions_ranksByGMVAndIgnoresVideo(t *testing.T) {
	start := time.Date(2026, 8, 10, 0, 0, 0, 0, time.UTC)
	rows := LiveSessions([]models.AffiliateOrder{
		{LiveID: "live_a", Title: "Skincare", Handle: "ana_vendas", Channel: "LIVE", GMVCents: 1000, CreatedAt: start.Add(time.Hour)},
		{LiveID: "live_a", Title: "Skincare", Handle: "ana_vendas", Channel: "LIVE", GMVCents: 2000, CreatedAt: start.Add(2 * time.Hour)},
		{LiveID: "live_b", Title: "Bate-papo", Handle: "bia_engaja", Channel: "LIVE", GMVCents: 500, CreatedAt: start.Add(3 * time.Hour)},
		{LiveID: "", Title: "Review", Handle: "bia_engaja", Channel: "VIDEO", GMVCents: 9999, CreatedAt: start.Add(4 * time.Hour)},
		{LiveID: "live_a", Title: "Skincare", Handle: "ana_vendas", Channel: "LIVE", Status: "CANCELLED", GMVCents: 8000, CreatedAt: start.Add(5 * time.Hour)},
	}, start)
	if len(rows) != 2 || rows[0].LiveID != "live_a" || rows[0].GMVCents != 3000 || rows[0].OrderCount != 2 {
		t.Fatalf("rows=%+v", rows)
	}
}

func TestProductPairs_ranksCombos(t *testing.T) {
	start := time.Date(2026, 8, 10, 0, 0, 0, 0, time.UTC)
	pairs := ProductPairs([]models.AffiliateOrder{
		{Handle: "ana_vendas", ProductID: "serum", ProductName: "Sérum", Status: "COMPLETED", GMVCents: 1000, CreatedAt: start.Add(time.Hour)},
		{Handle: "ana_vendas", ProductID: "serum", ProductName: "Sérum", Status: "COMPLETED", GMVCents: 2000, CreatedAt: start.Add(2 * time.Hour)},
		{Handle: "bia_engaja", ProductID: "lip", ProductName: "Lip", Status: "COMPLETED", GMVCents: 500, CreatedAt: start.Add(3 * time.Hour)},
		{Handle: "ana_vendas", ProductID: "serum", ProductName: "Sérum", Status: "CANCELLED", GMVCents: 8000, CreatedAt: start.Add(5 * time.Hour)},
	}, start)
	if len(pairs) != 2 || pairs[0].Handle != "ana_vendas" || pairs[0].GMVCents != 3000 || pairs[0].ProductName != "Sérum" {
		t.Fatalf("pairs=%+v", pairs)
	}
}
