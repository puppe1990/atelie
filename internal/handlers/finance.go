package handlers

import (
	"net/http"
	"strings"
	"time"

	"github.com/puppe1990/cais/pkg/cais"
	"github.com/puppe1990/cais/pkg/cais/flash"
	"github.com/puppe1990/cais/pkg/cais/meta"
	inertia "github.com/romsar/gonertia/v3"

	"github.com/puppe1990/atelie/internal/models"
	"github.com/puppe1990/atelie/internal/store"
)

type FinanceHandler struct {
	store   store.Store
	site    meta.Site
	cfg     cais.Config
	inertia *inertia.Inertia
}

func NewFinanceHandler(s store.Store, site meta.Site, cfg cais.Config, i *inertia.Inertia) *FinanceHandler {
	return &FinanceHandler{store: s, site: site, cfg: cfg, inertia: i}
}

func (h *FinanceHandler) DRE(w http.ResponseWriter, r *http.Request) {
	shop, status := requireUserShop(h.store, h.inertia, w, r)
	if status != 0 {
		return
	}
	snap, err := loadCockpit(h.store, shop, time.Now())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	props := inertia.Props{
		"site": meta.ForRequest(h.site, r),
		"shop": shopPublicProps(shop),
		"dre":  snap.DRE,
		"book": loadBook(h.store, shop, time.Now()),
	}
	if msg, ok := flash.MessageFromRequest(r); ok {
		props["flash"] = inertia.Flash{msg.Kind: msg.Message}
	}
	_ = h.inertia.Render(w, r, "Dre", props)
}

func (h *FinanceHandler) BookSave(w http.ResponseWriter, r *http.Request) {
	shop, status := requireUserShop(h.store, h.inertia, w, r)
	if status != 0 {
		return
	}
	if err := parseForm(r); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	now := time.Now()
	book := models.MonthBook{
		ShopID:              shop.ID,
		YearMonth:           now.In(shopLocation(shop.Timezone)).Format("2006-01"),
		FixedRentCents:      formInt64(r, "fixed_rent_cents"),
		FixedProlaboreCents: formInt64(r, "fixed_prolabore_cents"),
		FixedToolsCents:     formInt64(r, "fixed_tools_cents"),
		WorkSecondsPerDay:   formInt(r, "work_seconds_per_day"),
	}
	if err := h.store.UpsertMonthBook(book); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	flash.Set(w, "notice", "Fixos do mês salvos. O DRE recalcula com aluguel, pró-labore e ferramentas.", h.cfg.CookieSecure())
	h.inertia.Redirect(w, r, "/dre", http.StatusSeeOther)
}

func (h *FinanceHandler) Cash(w http.ResponseWriter, r *http.Request) {
	shop, status := requireUserShop(h.store, h.inertia, w, r)
	if status != 0 {
		return
	}
	entries, err := h.store.ListCashEntries(shop.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	snap, err := loadCockpit(h.store, shop, time.Now())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	props := inertia.Props{
		"site":      meta.ForRequest(h.site, r),
		"shop":      shopPublicProps(shop),
		"entries":   entries,
		"cashCents": snap.CashCents,
	}
	if msg, ok := flash.MessageFromRequest(r); ok {
		props["flash"] = inertia.Flash{msg.Kind: msg.Message}
	}
	_ = h.inertia.Render(w, r, "Caixa", props)
}

func (h *FinanceHandler) CashCreate(w http.ResponseWriter, r *http.Request) {
	shop, status := requireUserShop(h.store, h.inertia, w, r)
	if status != 0 {
		return
	}
	if err := parseForm(r); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	kind := strings.TrimSpace(r.FormValue("kind"))
	if kind != "inflow" && kind != "outflow" {
		kind = "inflow"
	}
	amount := formInt64(r, "amount_cents")
	if amount < 0 {
		amount = -amount
	}
	if _, err := h.store.InsertCashEntry(models.CashEntry{
		ShopID:      shop.ID,
		Kind:        kind,
		Category:    strings.TrimSpace(r.FormValue("category")),
		AmountCents: amount,
		HappenedAt:  time.Now().UTC(),
		Note:        strings.TrimSpace(r.FormValue("note")),
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	flash.Set(w, "notice", "Movimento lançado no caixa.", h.cfg.CookieSecure())
	h.inertia.Redirect(w, r, "/caixa", http.StatusSeeOther)
}
