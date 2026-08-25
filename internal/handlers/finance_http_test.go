package handlers

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/puppe1990/cais/pkg/cais"
	"github.com/puppe1990/cais/pkg/cais/session"

	"github.com/puppe1990/atelie/internal/models"
)

func TestFinance_dreAndCash(t *testing.T) {
	s := setupTestStore(t)
	uid, _ := s.CreateUser("fin@example.com", "h")
	shopID, _ := s.CreateShop(models.Shop{UserID: uid, Name: "A", TikTokShopID: "s", Status: "sandbox", Timezone: "UTC"})
	skuID, _ := s.UpsertSKU(models.SKU{ShopID: shopID, Code: "MIDI", Name: "Vestido", CostCents: 4500, PriceCents: 12900})
	_, _ = s.InsertSKUSale(models.SKUSale{ShopID: shopID, SKUID: skuID, Units: 10, Channel: "live", GMVCents: 129000, CostCents: 45000})
	_ = s.UpsertMonthBook(models.MonthBook{ShopID: shopID, YearMonth: "2026-08", FixedRentCents: 150000, WorkSecondsPerDay: 28800})
	h := NewFinanceHandler(s, testSite(), cais.Config{}, setupTestInertia(t))

	req := session.WithUserID(inertiaRequest(http.MethodGet, "/dre", nil), uid)
	rr := httptest.NewRecorder()
	h.DRE(rr, req)
	assertInertiaComponent(t, rr, "Dre")
	dre := assertInertiaProp(t, rr, "dre").(map[string]any)
	if dre["revenueCents"] != float64(129000) {
		t.Fatalf("dre=%v", dre)
	}

	req = session.WithUserID(inertiaRequest(http.MethodGet, "/caixa", nil), uid)
	rr = httptest.NewRecorder()
	h.Cash(rr, req)
	assertInertiaComponent(t, rr, "Caixa")

	form := url.Values{}
	form.Set("kind", "inflow")
	form.Set("category", "venda")
	form.Set("amount_cents", "12900")
	form.Set("note", "live")
	post := httptest.NewRequest(http.MethodPost, "/caixa", strings.NewReader(form.Encode()))
	post.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	post = session.WithUserID(post, uid)
	rr = httptest.NewRecorder()
	h.CashCreate(rr, post)
	if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != "/caixa" {
		t.Fatalf("status=%d loc=%s", rr.Code, rr.Header().Get("Location"))
	}
	entries, _ := s.ListCashEntries(shopID)
	if len(entries) != 1 || entries[0].Kind != "inflow" {
		t.Fatalf("%+v", entries)
	}
}

func TestFinance_savesFixedCosts(t *testing.T) {
	s := setupTestStore(t)
	uid, _ := s.CreateUser("book@example.com", "h")
	shopID, _ := s.CreateShop(models.Shop{UserID: uid, Name: "A", TikTokShopID: "s", Status: "sandbox", Timezone: "UTC"})
	h := NewFinanceHandler(s, testSite(), cais.Config{}, setupTestInertia(t))
	form := url.Values{}
	form.Set("fixed_rent_cents", "150000")
	form.Set("fixed_prolabore_cents", "80000")
	form.Set("fixed_tools_cents", "20000")
	form.Set("work_seconds_per_day", "28800")
	post := httptest.NewRequest(http.MethodPost, "/dre", strings.NewReader(form.Encode()))
	post.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	post = session.WithUserID(post, uid)
	rr := httptest.NewRecorder()
	h.BookSave(rr, post)
	if rr.Code != http.StatusSeeOther || rr.Header().Get("Location") != "/dre" {
		t.Fatalf("status=%d loc=%s", rr.Code, rr.Header().Get("Location"))
	}
	book, err := s.FindMonthBook(shopID, time.Now().UTC().Format("2006-01"))
	if err != nil || book.FixedRentCents != 150000 || book.WorkSecondsPerDay != 28800 {
		t.Fatalf("%+v err=%v", book, err)
	}
}
