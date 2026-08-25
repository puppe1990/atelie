package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/puppe1990/cais/pkg/cais"
	"github.com/puppe1990/cais/pkg/cais/session"

	"github.com/puppe1990/atelie/internal/jobs"
	"github.com/puppe1990/atelie/internal/models"
)

func TestShopNew_requiresAuth(t *testing.T) {
	s := setupTestStore(t)
	enq := &jobs.MemoryEnqueuer{}
	h := NewShopHandler(s, enq, testSite(), cais.Config{}, setupTestInertia(t))
	rr := httptest.NewRecorder()
	h.New(rr, httptest.NewRequest(http.MethodGet, "/shops/new", nil))
	if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != "/login" {
		t.Fatalf("status=%d loc=%s", rr.Code, rr.Header().Get("Location"))
	}
}

func TestShopCreate_createsSandboxAndEnqueues(t *testing.T) {
	s := setupTestStore(t)
	uid, err := s.CreateUser("seller@example.com", "hash")
	if err != nil {
		t.Fatal(err)
	}
	enq := &jobs.MemoryEnqueuer{}
	h := NewShopHandler(s, enq, testSite(), cais.Config{}, setupTestInertia(t))
	req := httptest.NewRequest(http.MethodPost, "/shops", nil)
	req = session.WithUserID(req, uid)
	rr := httptest.NewRecorder()
	h.Create(rr, req)
	if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != "/" {
		t.Fatalf("status=%d loc=%s", rr.Code, rr.Header().Get("Location"))
	}
	shop, err := s.LatestShopForUser(uid)
	if err != nil {
		t.Fatal(err)
	}
	if shop.Status != "sandbox" || shop.Timezone != "America/Sao_Paulo" {
		t.Fatalf("%+v", shop)
	}
	if len(enq.ShopIDs) != 1 || enq.ShopIDs[0] != shop.ID {
		t.Fatalf("enqueued lives %v", enq.ShopIDs)
	}
	if len(enq.AtelierIDs) != 1 || enq.AtelierIDs[0] != shop.ID {
		t.Fatalf("enqueued atelier %v", enq.AtelierIDs)
	}
}

func TestShopSync_404ForOtherUser(t *testing.T) {
	s := setupTestStore(t)
	owner, _ := s.CreateUser("owner@example.com", "h")
	other, _ := s.CreateUser("other@example.com", "h")
	shopID, _ := s.CreateShop(mustShop(owner))
	enq := &jobs.MemoryEnqueuer{}
	h := NewShopHandler(s, enq, testSite(), cais.Config{}, setupTestInertia(t))
	req := httptest.NewRequest(http.MethodPost, "/shops/1/sync", nil)
	req = session.WithUserID(req, other)
	rr := httptest.NewRecorder()
	h.Sync(rr, req, shopID)
	if rr.Code != http.StatusNotFound {
		t.Fatalf("status=%d", rr.Code)
	}
	if len(enq.ShopIDs) != 0 {
		t.Fatal("must not enqueue")
	}
}

func TestShopSync_enqueuesOwnedShop(t *testing.T) {
	s := setupTestStore(t)
	owner, _ := s.CreateUser("owner2@example.com", "h")
	shopID, _ := s.CreateShop(mustShop(owner))
	enq := &jobs.MemoryEnqueuer{}
	h := NewShopHandler(s, enq, testSite(), cais.Config{}, setupTestInertia(t))
	req := httptest.NewRequest(http.MethodPost, "/shops/1/sync", nil)
	req = session.WithUserID(req, owner)
	rr := httptest.NewRecorder()
	h.Sync(rr, req, shopID)
	if rr.Code != http.StatusSeeOther {
		t.Fatalf("status=%d", rr.Code)
	}
	if len(enq.ShopIDs) != 1 || len(enq.AtelierIDs) != 1 {
		t.Fatalf("enqueued lives=%v atelier=%v", enq.ShopIDs, enq.AtelierIDs)
	}
}

func mustShop(userID int64) models.Shop {
	return models.Shop{UserID: userID, Name: "Loja", TikTokShopID: "sbx", Status: "sandbox", Timezone: "America/Sao_Paulo"}
}
