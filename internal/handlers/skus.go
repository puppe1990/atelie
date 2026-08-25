package handlers

import (
	"net/http"
	"strings"

	"github.com/puppe1990/cais/pkg/cais"
	"github.com/puppe1990/cais/pkg/cais/flash"
	"github.com/puppe1990/cais/pkg/cais/meta"
	inertia "github.com/romsar/gonertia/v3"

	"github.com/puppe1990/atelie/internal/models"
	"github.com/puppe1990/atelie/internal/store"
)

type SKUHandler struct {
	store   store.Store
	site    meta.Site
	cfg     cais.Config
	inertia *inertia.Inertia
}

func NewSKUHandler(s store.Store, site meta.Site, cfg cais.Config, i *inertia.Inertia) *SKUHandler {
	return &SKUHandler{store: s, site: site, cfg: cfg, inertia: i}
}

func (h *SKUHandler) Index(w http.ResponseWriter, r *http.Request) {
	shop, status := requireUserShop(h.store, h.inertia, w, r)
	if status != 0 {
		return
	}
	list, err := h.store.ListSKUsByShop(shop.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	props := inertia.Props{"site": meta.ForRequest(h.site, r), "shop": shopPublicProps(shop), "skus": list}
	if msg, ok := flash.MessageFromRequest(r); ok {
		props["flash"] = inertia.Flash{msg.Kind: msg.Message}
	}
	_ = h.inertia.Render(w, r, "Skus", props)
}

func (h *SKUHandler) Create(w http.ResponseWriter, r *http.Request) {
	shop, status := requireUserShop(h.store, h.inertia, w, r)
	if status != 0 {
		return
	}
	if err := parseForm(r); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	name := strings.TrimSpace(r.FormValue("name"))
	code := strings.TrimSpace(r.FormValue("code"))
	if name == "" {
		ctx := inertia.SetValidationErrors(r.Context(), inertia.ValidationErrors{
			"name": "Diz o nome da peça. Sem nome a costureira não sabe o que está fazendo.",
		})
		list, _ := h.store.ListSKUsByShop(shop.ID)
		_ = h.inertia.Render(w, r.WithContext(ctx), "Skus", inertia.Props{
			"site": meta.ForRequest(h.site, r),
			"shop": shopPublicProps(shop),
			"skus": list,
		})
		return
	}
	if code == "" {
		code = strings.ToUpper(strings.ReplaceAll(name, " ", "-"))
	}
	if _, err := h.store.UpsertSKU(models.SKU{
		ShopID:          shop.ID,
		Code:            code,
		Name:            name,
		Story:           strings.TrimSpace(r.FormValue("story")),
		CostCents:       formInt64(r, "cost_cents"),
		PriceCents:      formInt64(r, "price_cents"),
		SecondsPerPiece: formInt(r, "seconds_per_piece"),
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	flash.Set(w, "notice", "SKU salvo. Agora olha a margem no cockpit.", h.cfg.CookieSecure())
	h.inertia.Redirect(w, r, "/skus", http.StatusSeeOther)
}
