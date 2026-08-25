package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/puppe1990/cais/pkg/cais"
	"github.com/puppe1990/cais/pkg/cais/session"

	"github.com/puppe1990/atelie/internal/models"
)

func TestFactory_showsPiecesPerDay(t *testing.T) {
	s := setupTestStore(t)
	uid, _ := s.CreateUser("fac@example.com", "h")
	shopID, _ := s.CreateShop(models.Shop{UserID: uid, Name: "A", TikTokShopID: "s", Status: "sandbox", Timezone: "UTC"})
	_, _ = s.UpsertSKU(models.SKU{ShopID: shopID, Code: "OVER", Name: "Camisa", CostCents: 2800, PriceCents: 8900, SecondsPerPiece: 480})
	_ = s.UpsertMonthBook(models.MonthBook{ShopID: shopID, YearMonth: "2026-08", WorkSecondsPerDay: 28800})
	h := NewFactoryHandler(s, testSite(), cais.Config{}, setupTestInertia(t))
	req := session.WithUserID(inertiaRequest(http.MethodGet, "/fabrica", nil), uid)
	rr := httptest.NewRecorder()
	h.Show(rr, req)
	assertInertiaComponent(t, rr, "Fabrica")
	cards := assertInertiaProp(t, rr, "cards").([]any)
	if len(cards) != 1 {
		t.Fatalf("cards=%d", len(cards))
	}
	card := cards[0].(map[string]any)
	if card["piecesPerDay"] != float64(60) {
		t.Fatalf("card=%v", card)
	}
}

func TestFactory_showsSewnLotsFromChannel(t *testing.T) {
	s := setupTestStore(t)
	uid, _ := s.CreateUser("sewn@example.com", "h")
	shopID, _ := s.CreateShop(models.Shop{UserID: uid, Name: "A", TikTokShopID: "s", Status: "sandbox", Timezone: "UTC"})
	skuID, _ := s.UpsertSKU(models.SKU{ShopID: shopID, Code: "OVER", Name: "Camisa", SecondsPerPiece: 480})
	_, _ = s.UpsertSewnLot(models.SewnLot{ShopID: shopID, SKUID: skuID, ExternalID: "sewn-over-1", Pieces: 40})
	h := NewFactoryHandler(s, testSite(), cais.Config{}, setupTestInertia(t))
	req := session.WithUserID(inertiaRequest(http.MethodGet, "/fabrica", nil), uid)
	rr := httptest.NewRecorder()
	h.Show(rr, req)
	lots := assertInertiaProp(t, rr, "lots").([]any)
	if len(lots) != 1 {
		t.Fatalf("lots=%d", len(lots))
	}
}
