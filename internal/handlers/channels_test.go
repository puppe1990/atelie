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

func TestChannelConnect_savesSandboxAccount(t *testing.T) {
	s := setupTestStore(t)
	uid, _ := s.CreateUser("ch@example.com", "h")
	shopID, _ := s.CreateShop(models.Shop{UserID: uid, Name: "A", TikTokShopID: "s", Status: "sandbox", Timezone: "UTC"})
	enq := &jobs.MemoryEnqueuer{}
	h := NewChannelHandler(s, enq, testSite(), cais.Config{}, setupTestInertia(t))
	req := httptest.NewRequest(http.MethodPost, "/channels/shopee/connect", nil)
	req = session.WithUserID(req, uid)
	rr := httptest.NewRecorder()
	h.Connect(rr, req, "shopee")
	if rr.Code != http.StatusSeeOther {
		t.Fatalf("status=%d", rr.Code)
	}
	acc, err := s.FindChannelAccount(shopID, "shopee")
	if err != nil || acc.Status != "sandbox" {
		t.Fatalf("%+v err=%v", acc, err)
	}
	if len(enq.AtelierIDs) != 1 {
		t.Fatalf("atelier enqueue %v", enq.AtelierIDs)
	}
}

func TestChannelConnect_rejectsUnknown(t *testing.T) {
	s := setupTestStore(t)
	uid, _ := s.CreateUser("ch2@example.com", "h")
	_, _ = s.CreateShop(models.Shop{UserID: uid, Name: "A", TikTokShopID: "s", Status: "sandbox", Timezone: "UTC"})
	h := NewChannelHandler(s, &jobs.MemoryEnqueuer{}, testSite(), cais.Config{}, setupTestInertia(t))
	req := session.WithUserID(httptest.NewRequest(http.MethodPost, "/channels/foo/connect", nil), uid)
	rr := httptest.NewRecorder()
	h.Connect(rr, req, "facebook")
	if rr.Code != http.StatusNotFound {
		t.Fatalf("status=%d", rr.Code)
	}
}
