package handlers

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/puppe1990/cais/pkg/cais"
	"github.com/puppe1990/cais/pkg/cais/session"

	"github.com/puppe1990/atelie/internal/models"
)

func TestSKUs_indexAndCreate(t *testing.T) {
	s := setupTestStore(t)
	uid, _ := s.CreateUser("skuhttp@example.com", "h")
	_, _ = s.CreateShop(models.Shop{UserID: uid, Name: "A", TikTokShopID: "s", Status: "sandbox", Timezone: "UTC"})
	h := NewSKUHandler(s, testSite(), cais.Config{}, setupTestInertia(t))

	req := session.WithUserID(inertiaRequest(http.MethodGet, "/skus", nil), uid)
	rr := httptest.NewRecorder()
	h.Index(rr, req)
	assertInertiaComponent(t, rr, "Skus")

	form := url.Values{}
	form.Set("code", "MIDI")
	form.Set("name", "Vestido Midi")
	form.Set("cost_cents", "4500")
	form.Set("price_cents", "12900")
	form.Set("seconds_per_piece", "1080")
	form.Set("story", "caimento fluido")
	post := httptest.NewRequest(http.MethodPost, "/skus", strings.NewReader(form.Encode()))
	post.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	post = session.WithUserID(post, uid)
	rr = httptest.NewRecorder()
	h.Create(rr, post)
	if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != "/skus" {
		t.Fatalf("status=%d loc=%s", rr.Code, rr.Header().Get("Location"))
	}
	list, _ := s.ListSKUsByShop(1)
	if len(list) != 1 || list[0].Name != "Vestido Midi" || list[0].PriceCents != 12900 {
		t.Fatalf("%+v", list)
	}
}

func TestSKUs_createRequiresName(t *testing.T) {
	s := setupTestStore(t)
	uid, _ := s.CreateUser("skuval@example.com", "h")
	_, _ = s.CreateShop(models.Shop{UserID: uid, Name: "A", TikTokShopID: "s", Status: "sandbox", Timezone: "UTC"})
	h := NewSKUHandler(s, testSite(), cais.Config{}, setupTestInertia(t))
	form := url.Values{}
	form.Set("code", "")
	form.Set("name", "")
	post := httptest.NewRequest(http.MethodPost, "/skus", strings.NewReader(form.Encode()))
	post.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	post.Header.Set("X-Inertia", "true")
	post = session.WithUserID(post, uid)
	rr := httptest.NewRecorder()
	h.Create(rr, post)
	if rr.Code != http.StatusOK {
		t.Fatalf("status=%d", rr.Code)
	}
	assertInertiaErrors(t, rr, "name")
}
