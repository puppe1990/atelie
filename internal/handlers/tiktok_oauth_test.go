package handlers

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/puppe1990/cais/pkg/cais"
	"github.com/puppe1990/cais/pkg/cais/session"

	"github.com/puppe1990/atelie/internal/jobs"
	"github.com/puppe1990/atelie/internal/tiktok"
)

func TestTikTokConnect_requiresAuth(t *testing.T) {
	h := NewTikTokOAuthHandler(setupTestStore(t), &jobs.MemoryEnqueuer{}, tiktok.Config{AppKey: "k", AppSecret: "s"}, cais.Config{}, setupTestInertia(t))
	rr := httptest.NewRecorder()
	h.Connect(rr, httptest.NewRequest(http.MethodGet, "/tiktok/connect", nil))
	if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != "/login" {
		t.Fatalf("status=%d loc=%s", rr.Code, rr.Header().Get("Location"))
	}
}

func TestTikTokConnect_redirectsToAuthorize(t *testing.T) {
	s := setupTestStore(t)
	uid, err := s.CreateUser("seller@example.com", "hash")
	if err != nil {
		t.Fatal(err)
	}
	h := NewTikTokOAuthHandler(s, &jobs.MemoryEnqueuer{}, tiktok.Config{
		AppKey: "6l000dnbll6pk", AppSecret: "sec", ServiceID: "6l000dnbll6pk",
	}, cais.Config{}, setupTestInertia(t))
	req := httptest.NewRequest(http.MethodGet, "/tiktok/connect", nil)
	req = session.WithUserID(req, uid)
	rr := httptest.NewRecorder()
	h.Connect(rr, req)
	loc := rr.Header().Get("Location")
	if rr.Code != http.StatusSeeOther || !strings.Contains(loc, "services.tiktokshop.com/open/authorize") {
		t.Fatalf("loc=%s", loc)
	}
	if !strings.Contains(loc, "service_id=6l000dnbll6pk") {
		t.Fatalf("missing service_id: %s", loc)
	}
}
