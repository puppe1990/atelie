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

func TestAds_indexAndCreate(t *testing.T) {
	s := setupTestStore(t)
	uid, _ := s.CreateUser("adhttp@example.com", "h")
	_, _ = s.CreateShop(models.Shop{UserID: uid, Name: "A", TikTokShopID: "s", Status: "sandbox", Timezone: "UTC"})
	h := NewAdHandler(s, testSite(), cais.Config{}, setupTestInertia(t))

	req := session.WithUserID(inertiaRequest(http.MethodGet, "/anuncios", nil), uid)
	rr := httptest.NewRecorder()
	h.Index(rr, req)
	assertInertiaComponent(t, rr, "Anuncios")

	form := url.Values{}
	form.Set("channel", "tiktok")
	form.Set("name", "Spark live")
	form.Set("spend_cents", "8000")
	form.Set("gmv_cents", "40000")
	post := httptest.NewRequest(http.MethodPost, "/anuncios", strings.NewReader(form.Encode()))
	post.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	post = session.WithUserID(post, uid)
	rr = httptest.NewRecorder()
	h.Create(rr, post)
	if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != "/anuncios" {
		t.Fatalf("status=%d loc=%s", rr.Code, rr.Header().Get("Location"))
	}
	list, _ := s.ListAds(1)
	if len(list) != 1 || list[0].Channel != "tiktok" || list[0].SpendCents != 8000 {
		t.Fatalf("%+v", list)
	}
}

func TestAds_rejectsUnknownChannel(t *testing.T) {
	s := setupTestStore(t)
	uid, _ := s.CreateUser("adbad@example.com", "h")
	_, _ = s.CreateShop(models.Shop{UserID: uid, Name: "A", TikTokShopID: "s", Status: "sandbox", Timezone: "UTC"})
	h := NewAdHandler(s, testSite(), cais.Config{}, setupTestInertia(t))
	form := url.Values{}
	form.Set("channel", "facebook")
	form.Set("name", "x")
	form.Set("spend_cents", "1")
	post := httptest.NewRequest(http.MethodPost, "/anuncios", strings.NewReader(form.Encode()))
	post.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	post.Header.Set("X-Inertia", "true")
	post = session.WithUserID(post, uid)
	rr := httptest.NewRecorder()
	h.Create(rr, post)
	assertInertiaErrors(t, rr, "channel")
}
