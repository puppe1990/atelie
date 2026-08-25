package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/puppe1990/cais/pkg/cais"
	"github.com/puppe1990/cais/pkg/cais/session"

	"github.com/puppe1990/atelie/internal/models"
)

func TestCreatorShow_404OtherShop(t *testing.T) {
	s := setupTestStore(t)
	owner, _ := s.CreateUser("own@example.com", "h")
	other, _ := s.CreateUser("oth@example.com", "h")
	shopA, _ := s.CreateShop(models.Shop{UserID: owner, Name: "A", TikTokShopID: "a", Status: "sandbox", Timezone: "UTC"})
	_, _ = s.CreateShop(models.Shop{UserID: other, Name: "B", TikTokShopID: "b", Status: "sandbox", Timezone: "UTC"})
	cid, _ := s.UpsertCreator(models.Creator{ShopID: shopA, TikTokCreatorID: "a", Handle: "ana_vendas"})
	h := NewCreatorHandler(s, testSite(), cais.Config{}, setupTestInertia(t))
	req := inertiaRequest(http.MethodGet, "/creators/1", nil)
	req = session.WithUserID(req, other)
	rr := httptest.NewRecorder()
	h.Show(rr, req, cid)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("status=%d", rr.Code)
	}
}

func TestCreatorShow_listsPeriodLivesNewestFirst(t *testing.T) {
	s := setupTestStore(t)
	owner, _ := s.CreateUser("own2@example.com", "h")
	shopA, _ := s.CreateShop(models.Shop{UserID: owner, Name: "A", TikTokShopID: "a", Status: "sandbox", Timezone: "UTC"})
	cid, _ := s.UpsertCreator(models.Creator{ShopID: shopA, TikTokCreatorID: "a", Handle: "ana_vendas", DisplayName: "Ana"})
	now := time.Now().UTC()
	_, _ = s.UpsertLive(models.Live{ShopID: shopA, CreatorID: cid, TikTokLiveID: "old", Title: "Antiga", StartedAt: now.Add(-30 * 24 * time.Hour), GMVCents: 9})
	_, _ = s.UpsertLive(models.Live{ShopID: shopA, CreatorID: cid, TikTokLiveID: "new", Title: "Recente", StartedAt: now.Add(-2 * time.Hour), GMVCents: 50_000})
	h := NewCreatorHandler(s, testSite(), cais.Config{}, setupTestInertia(t))
	req := inertiaRequest(http.MethodGet, "/creators/1?period=7d", nil)
	req = session.WithUserID(req, owner)
	rr := httptest.NewRecorder()
	h.Show(rr, req, cid)
	assertInertiaComponent(t, rr, "CreatorShow")
	lives, ok := assertInertiaProp(t, rr, "lives").([]any)
	if !ok {
		t.Fatalf("lives type %T", assertInertiaProp(t, rr, "lives"))
	}
	if len(lives) != 1 {
		t.Fatalf("lives=%d want 1 (old live out of period)", len(lives))
	}
	row, ok := lives[0].(map[string]any)
	if !ok {
		t.Fatalf("live type %T", lives[0])
	}
	if row["title"] != "Recente" {
		t.Fatalf("%v", row)
	}
}
