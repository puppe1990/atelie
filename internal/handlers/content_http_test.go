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

func TestContent_savesStoryAndBuildsBriefs(t *testing.T) {
	s := setupTestStore(t)
	uid, _ := s.CreateUser("copyhttp@example.com", "h")
	shopID, _ := s.CreateShop(models.Shop{UserID: uid, Name: "A", TikTokShopID: "s", Status: "sandbox", Timezone: "UTC"})
	_, _ = s.UpsertSKU(models.SKU{ShopID: shopID, Code: "MIDI", Name: "Vestido Midi", PriceCents: 12900})
	h := NewContentHandler(s, testSite(), cais.Config{}, setupTestInertia(t))

	req := session.WithUserID(inertiaRequest(http.MethodGet, "/conteudo", nil), uid)
	rr := httptest.NewRecorder()
	h.Index(rr, req)
	assertInertiaComponent(t, rr, "Conteudo")

	form := url.Values{}
	form.Set("shop_description", "Ateliê de 3 peças atemporais")
	form.Set("demonstrate", "caimento e tecido na live")
	post := httptest.NewRequest(http.MethodPost, "/conteudo", strings.NewReader(form.Encode()))
	post.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	post = session.WithUserID(post, uid)
	rr = httptest.NewRecorder()
	h.Create(rr, post)
	if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != "/conteudo" {
		t.Fatalf("status=%d loc=%s", rr.Code, rr.Header().Get("Location"))
	}
	story, err := s.FindStoreStory(shopID)
	if err != nil || story.ShopDescription != "Ateliê de 3 peças atemporais" {
		t.Fatalf("%+v err=%v", story, err)
	}
	briefs, _ := s.ListContentBriefs(shopID)
	if len(briefs) != 1 || !strings.Contains(briefs[0].Hook, "Vestido Midi") {
		t.Fatalf("%+v", briefs)
	}
}

func TestContent_showsPublishedInstagramPosts(t *testing.T) {
	s := setupTestStore(t)
	uid, _ := s.CreateUser("ig@example.com", "h")
	shopID, _ := s.CreateShop(models.Shop{UserID: uid, Name: "A", TikTokShopID: "s", Status: "sandbox", Timezone: "UTC"})
	_, _ = s.UpsertContentPost(models.ContentPost{ShopID: shopID, Channel: "instagram", ExternalID: "ig-1", Permalink: "https://instagram.sandbox/p/ig-1", Hook: "Vestido Midi"})
	h := NewContentHandler(s, testSite(), cais.Config{}, setupTestInertia(t))
	req := session.WithUserID(inertiaRequest(http.MethodGet, "/conteudo", nil), uid)
	rr := httptest.NewRecorder()
	h.Index(rr, req)
	posts := assertInertiaProp(t, rr, "posts").([]any)
	if len(posts) != 1 {
		t.Fatalf("posts=%d", len(posts))
	}
}
