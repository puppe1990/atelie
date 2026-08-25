package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/puppe1990/cais/pkg/cais"
	"github.com/puppe1990/cais/pkg/cais/session"

	"github.com/puppe1990/atelie/internal/models"
)

func TestCockpit_unauthenticatedRedirectsLogin(t *testing.T) {
	h := NewCockpitHandler(setupTestStore(t), testSite(), cais.Config{}, setupTestInertia(t))
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, inertiaRequest(http.MethodGet, "/", nil))
	if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != "/login" {
		t.Fatalf("status=%d loc=%s", rr.Code, rr.Header().Get("Location"))
	}
}

func TestCockpit_noShopRedirectsConnect(t *testing.T) {
	s := setupTestStore(t)
	uid, _ := s.CreateUser("cock@example.com", "h")
	h := NewCockpitHandler(s, testSite(), cais.Config{}, setupTestInertia(t))
	req := session.WithUserID(inertiaRequest(http.MethodGet, "/", nil), uid)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != "/shops/new" {
		t.Fatalf("status=%d loc=%s", rr.Code, rr.Header().Get("Location"))
	}
}

func TestCockpit_showsThreeSKUs(t *testing.T) {
	s := setupTestStore(t)
	uid, _ := s.CreateUser("three@example.com", "h")
	shopID, _ := s.CreateShop(models.Shop{UserID: uid, Name: "Ateliê", TikTokShopID: "s", Status: "sandbox", Timezone: "UTC"})
	_, _ = s.UpsertSKU(models.SKU{ShopID: shopID, Code: "MIDI", Name: "Vestido Midi", CostCents: 4500, PriceCents: 12900, SecondsPerPiece: 1080})
	_, _ = s.UpsertSKU(models.SKU{ShopID: shopID, Code: "LINHO", Name: "Conjunto Linho", CostCents: 6200, PriceCents: 18900, SecondsPerPiece: 1320})
	_, _ = s.UpsertSKU(models.SKU{ShopID: shopID, Code: "OVER", Name: "Camisa Oversized", CostCents: 2800, PriceCents: 8900, SecondsPerPiece: 480})
	_ = s.UpsertMonthBook(models.MonthBook{ShopID: shopID, YearMonth: "2026-08", FixedRentCents: 150000, FixedProlaboreCents: 80000, FixedToolsCents: 20000, WorkSecondsPerDay: 28800})

	h := NewCockpitHandler(s, testSite(), cais.Config{}, setupTestInertia(t))
	req := session.WithUserID(inertiaRequest(http.MethodGet, "/", nil), uid)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rr.Code, rr.Body.String())
	}
	assertInertiaComponent(t, rr, "Cockpit")
	cards := assertInertiaProp(t, rr, "cards").([]any)
	if len(cards) != 3 {
		t.Fatalf("cards=%d", len(cards))
	}
}
