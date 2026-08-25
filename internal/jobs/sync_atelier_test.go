package jobs

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/puppe1990/atelie/internal/channels"
	"github.com/puppe1990/atelie/internal/models"
)

func TestPerformSyncAtelier_pullsChannelsAndIsIdempotent(t *testing.T) {
	s, _, shopID := seedShop(t)
	_, _ = s.UpsertSKU(models.SKU{ShopID: shopID, Code: "MIDI", Name: "Vestido Midi", CostCents: 4500, PriceCents: 12900, SecondsPerPiece: 1080})
	_, _ = s.UpsertSKU(models.SKU{ShopID: shopID, Code: "LINHO", Name: "Conjunto Linho", CostCents: 6200, PriceCents: 18900, SecondsPerPiece: 1320})
	overID, _ := s.UpsertSKU(models.SKU{ShopID: shopID, Code: "OVER", Name: "Camisa Oversized", CostCents: 2800, PriceCents: 8900, SecondsPerPiece: 480})
	briefID, err := s.InsertContentBrief(models.ContentBrief{ShopID: shopID, SKUID: overID, Channel: "instagram", Hook: "Camisa Oversized", Body: "b", CTA: "c"})
	if err != nil {
		t.Fatal(err)
	}

	payload, _ := json.Marshal(SyncAtelierPayload{ShopID: shopID})
	cat := channels.Sandbox{Now: func() time.Time { return time.Date(2026, 8, 25, 15, 0, 0, 0, time.UTC) }}
	h := PerformSyncAtelier(s, cat)
	if err := h(context.Background(), payload); err != nil {
		t.Fatal(err)
	}
	if err := h(context.Background(), payload); err != nil {
		t.Fatal(err)
	}

	sales, _ := s.ListSKUSales(shopID)
	if len(sales) != 4 {
		t.Fatalf("sales=%d", len(sales))
	}
	ads, _ := s.ListAds(shopID)
	if len(ads) != 3 {
		t.Fatalf("ads=%d", len(ads))
	}
	cash, _ := s.ListCashEntries(shopID)
	if len(cash) != 7 {
		t.Fatalf("cash=%d", len(cash))
	}
	lots, _ := s.ListSewnLots(shopID)
	if len(lots) != 3 {
		t.Fatalf("lots=%d", len(lots))
	}
	posts, _ := s.ListContentPosts(shopID)
	if len(posts) != 1 || posts[0].BriefID != briefID || posts[0].Permalink == "" {
		t.Fatalf("posts=%+v", posts)
	}
}

func TestPerformSyncAtelier_skipsUnknownSKU(t *testing.T) {
	s, _, shopID := seedShop(t)
	payload, _ := json.Marshal(SyncAtelierPayload{ShopID: shopID})
	if err := PerformSyncAtelier(s, channels.Sandbox{})(context.Background(), payload); err != nil {
		t.Fatal(err)
	}
	sales, _ := s.ListSKUSales(shopID)
	if len(sales) != 0 {
		t.Fatalf("sales=%d", len(sales))
	}
}
