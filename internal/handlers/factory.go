package handlers

import (
	"net/http"
	"time"

	"github.com/puppe1990/cais/pkg/cais"
	"github.com/puppe1990/cais/pkg/cais/flash"
	"github.com/puppe1990/cais/pkg/cais/meta"
	inertia "github.com/romsar/gonertia/v3"

	"github.com/puppe1990/atelie/internal/store"
)

type FactoryHandler struct {
	store   store.Store
	site    meta.Site
	cfg     cais.Config
	inertia *inertia.Inertia
}

func NewFactoryHandler(s store.Store, site meta.Site, cfg cais.Config, i *inertia.Inertia) *FactoryHandler {
	return &FactoryHandler{store: s, site: site, cfg: cfg, inertia: i}
}

func (h *FactoryHandler) Show(w http.ResponseWriter, r *http.Request) {
	shop, status := requireUserShop(h.store, h.inertia, w, r)
	if status != 0 {
		return
	}
	snap, err := loadCockpit(h.store, shop, time.Now())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	lots, err := h.store.ListSewnLots(shop.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	props := inertia.Props{
		"site":  meta.ForRequest(h.site, r),
		"shop":  shopPublicProps(shop),
		"cards": snap.Cards,
		"book":  loadBook(h.store, shop, time.Now()),
		"lots":  lots,
	}
	if msg, ok := flash.MessageFromRequest(r); ok {
		props["flash"] = inertia.Flash{msg.Kind: msg.Message}
	}
	_ = h.inertia.Render(w, r, "Fabrica", props)
}
