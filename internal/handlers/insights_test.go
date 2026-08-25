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

func TestInsights_ordersAndMix(t *testing.T) {
	s := setupTestStore(t)
	uid, _ := s.CreateUser("ins@example.com", "h")
	shopID, _ := s.CreateShop(models.Shop{UserID: uid, Name: "L", TikTokShopID: "s", Status: "sandbox", Timezone: "UTC"})
	_, _ = s.UpsertOrder(models.AffiliateOrder{
		ShopID: shopID, TikTokOrderID: "o1", Handle: "ana_vendas", ProductID: "serum",
		ProductName: "Sérum", Channel: "LIVE", CreatedAt: time.Now().UTC(), GMVCents: 1000,
	})
	h := NewInsightsHandler(s, testSite(), cais.Config{}, setupTestInertia(t))
	req := inertiaRequest(http.MethodGet, "/orders?period=7d", nil)
	req = session.WithUserID(req, uid)
	rr := httptest.NewRecorder()
	h.Orders(rr, req)
	assertInertiaComponent(t, rr, "Orders")
	orders := assertInertiaProp(t, rr, "orders").([]any)
	if len(orders) != 1 {
		t.Fatalf("orders=%d", len(orders))
	}

	req = inertiaRequest(http.MethodGet, "/mix?period=7d", nil)
	req = session.WithUserID(req, uid)
	rr = httptest.NewRecorder()
	h.Mix(rr, req)
	assertInertiaComponent(t, rr, "Mix")
	chs := assertInertiaProp(t, rr, "channels").([]any)
	if len(chs) != 1 {
		t.Fatalf("channels=%d", len(chs))
	}

	req = inertiaRequest(http.MethodGet, "/products?period=7d", nil)
	req = session.WithUserID(req, uid)
	rr = httptest.NewRecorder()
	h.Products(rr, req)
	assertInertiaComponent(t, rr, "Products")
	prods := assertInertiaProp(t, rr, "products").([]any)
	if len(prods) != 1 {
		t.Fatalf("products=%d", len(prods))
	}

	req = inertiaRequest(http.MethodGet, "/risco?period=7d", nil)
	req = session.WithUserID(req, uid)
	rr = httptest.NewRecorder()
	h.Risk(rr, req)
	assertInertiaComponent(t, rr, "Risk")
	risk := assertInertiaProp(t, rr, "risk").(map[string]any)
	if risk["topHandle"] != "ana_vendas" {
		t.Fatalf("risk=%v", risk)
	}

	req = inertiaRequest(http.MethodGet, "/horarios?period=7d", nil)
	req = session.WithUserID(req, uid)
	rr = httptest.NewRecorder()
	h.Hours(rr, req)
	assertInertiaComponent(t, rr, "Hours")
	hours := assertInertiaProp(t, rr, "hours").([]any)
	if len(hours) != 24 {
		t.Fatalf("hours=%d", len(hours))
	}

	_, _ = s.UpsertOrder(models.AffiliateOrder{
		ShopID: shopID, TikTokOrderID: "o-live", Handle: "ana_vendas", LiveID: "live_1",
		Title: "Live skincare", Channel: "LIVE", CreatedAt: time.Now().UTC(), GMVCents: 2000,
	})
	req = inertiaRequest(http.MethodGet, "/lives?period=7d", nil)
	req = session.WithUserID(req, uid)
	rr = httptest.NewRecorder()
	h.Lives(rr, req)
	assertInertiaComponent(t, rr, "Lives")
	lives := assertInertiaProp(t, rr, "lives").([]any)
	if len(lives) != 1 {
		t.Fatalf("lives=%d", len(lives))
	}

	req = inertiaRequest(http.MethodGet, "/pares?period=7d", nil)
	req = session.WithUserID(req, uid)
	rr = httptest.NewRecorder()
	h.Pairs(rr, req)
	assertInertiaComponent(t, rr, "Pairs")
	pairs := assertInertiaProp(t, rr, "pairs").([]any)
	if len(pairs) != 1 {
		t.Fatalf("pairs=%d", len(pairs))
	}
}

func TestInsights_unauthenticated(t *testing.T) {
	h := NewInsightsHandler(setupTestStore(t), testSite(), cais.Config{}, setupTestInertia(t))
	rr := httptest.NewRecorder()
	h.Orders(rr, inertiaRequest(http.MethodGet, "/orders", nil))
	if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != "/login" {
		t.Fatalf("status=%d loc=%s", rr.Code, rr.Header().Get("Location"))
	}
}
