package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/puppe1990/cais/pkg/cais"
	"github.com/puppe1990/cais/pkg/cais/flash"
	"github.com/puppe1990/cais/pkg/cais/session"

	"github.com/puppe1990/atelie/internal/jobs"
	"github.com/puppe1990/atelie/internal/models"
)

func newDashboard(t *testing.T) (*DashboardHandler, storeCloser, int64) {
	t.Helper()
	s := setupTestStore(t)
	uid, err := s.CreateUser("dash@example.com", "hash")
	if err != nil {
		t.Fatal(err)
	}
	h := NewDashboardHandler(s, &jobs.MemoryEnqueuer{}, testSite(), cais.Config{}, setupTestInertia(t))
	return h, s, uid
}

type storeCloser interface {
	Close() error
}

func TestDashboard_unauthenticatedRedirectsLogin(t *testing.T) {
	h, _, _ := newDashboard(t)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, inertiaRequest(http.MethodGet, "/", nil))
	if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != "/login" {
		t.Fatalf("status=%d loc=%s", rr.Code, rr.Header().Get("Location"))
	}
}

func TestDashboard_noShopRedirectsConnect(t *testing.T) {
	h, _, uid := newDashboard(t)
	req := inertiaRequest(http.MethodGet, "/", nil)
	req = session.WithUserID(req, uid)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != "/shops/new" {
		t.Fatalf("status=%d loc=%s", rr.Code, rr.Header().Get("Location"))
	}
}

func TestDashboard_ranksByGMV(t *testing.T) {
	s := setupTestStore(t)
	uid, _ := s.CreateUser("rank@example.com", "h")
	shopID, _ := s.CreateShop(models.Shop{UserID: uid, Name: "L", TikTokShopID: "s", Status: "sandbox", Timezone: "UTC"})
	ana, _ := s.UpsertCreator(models.Creator{ShopID: shopID, TikTokCreatorID: "a", Handle: "ana_vendas"})
	bia, _ := s.UpsertCreator(models.Creator{ShopID: shopID, TikTokCreatorID: "b", Handle: "bia_engaja"})
	_, _ = s.UpsertCreator(models.Creator{ShopID: shopID, TikTokCreatorID: "c", Handle: "carla_parada"})
	now := time.Now().UTC()
	_, _ = s.UpsertLive(models.Live{ShopID: shopID, CreatorID: ana, TikTokLiveID: "1", StartedAt: now.Add(-time.Hour), GMVCents: 50000, OrdersCount: 4, ViewersCount: 100})
	_, _ = s.UpsertLive(models.Live{ShopID: shopID, CreatorID: bia, TikTokLiveID: "2", StartedAt: now.Add(-time.Hour), GMVCents: 1000, OrdersCount: 1, ViewersCount: 8000})
	runID, _ := s.InsertSyncRun(models.SyncRun{ShopID: shopID, Status: "running", StartedAt: now})
	_ = s.FinishSyncRun(runID, "ok", 3, 2, "")

	h := NewDashboardHandler(s, &jobs.MemoryEnqueuer{}, testSite(), cais.Config{}, setupTestInertia(t))
	req := inertiaRequest(http.MethodGet, "/?period=7d", nil)
	req = session.WithUserID(req, uid)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rr.Code, rr.Body.String())
	}
	assertInertiaComponent(t, rr, "Dashboard")
	rows, ok := assertInertiaProp(t, rr, "rows").([]any)
	if !ok {
		t.Fatalf("rows type %T", assertInertiaProp(t, rr, "rows"))
	}
	if len(rows) != 3 {
		t.Fatalf("rows=%d", len(rows))
	}
	top, ok := rows[0].(map[string]any)
	if !ok {
		t.Fatalf("row type %T", rows[0])
	}
	if top["handle"] != "ana_vendas" {
		t.Fatalf("top=%v", top)
	}
	if assertInertiaProp(t, rr, "period") != "7d" {
		t.Fatalf("period=%v", assertInertiaProp(t, rr, "period"))
	}
}

func TestDashboard_pullingStateWhenRunning(t *testing.T) {
	s := setupTestStore(t)
	uid, _ := s.CreateUser("wait@example.com", "h")
	shopID, _ := s.CreateShop(models.Shop{UserID: uid, Name: "L", TikTokShopID: "s", Status: "sandbox", Timezone: "UTC"})
	_, _ = s.InsertSyncRun(models.SyncRun{ShopID: shopID, Status: "running", StartedAt: time.Now().UTC()})
	h := NewDashboardHandler(s, &jobs.MemoryEnqueuer{}, testSite(), cais.Config{}, setupTestInertia(t))
	req := inertiaRequest(http.MethodGet, "/", nil)
	req = session.WithUserID(req, uid)
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	assertInertiaComponent(t, rr, "Dashboard")
	if assertInertiaProp(t, rr, "syncing") != true {
		t.Fatal("expected syncing=true")
	}
}

func TestDashboard_includesFlashProp(t *testing.T) {
	s := setupTestStore(t)
	uid, _ := s.CreateUser("flash@example.com", "h")
	_, _ = s.CreateShop(models.Shop{UserID: uid, Name: "L", TikTokShopID: "s", Status: "sandbox", Timezone: "UTC"})
	h := NewDashboardHandler(s, &jobs.MemoryEnqueuer{}, testSite(), cais.Config{}, setupTestInertia(t))
	req := inertiaRequest(http.MethodGet, "/", nil)
	req = session.WithUserID(req, uid)
	req = flash.WithMessage(req, flash.Message{Kind: "notice", Message: "Loja conectada. Puxando as lives…"})
	rr := httptest.NewRecorder()
	h.ServeHTTP(rr, req)
	if rr.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rr.Code)
	}
	flashProp, ok := assertInertiaProp(t, rr, "flash").(map[string]any)
	if !ok || flashProp["notice"] != "Loja conectada. Puxando as lives…" {
		t.Errorf("props.flash missing notice: %v", flashProp)
	}
}
