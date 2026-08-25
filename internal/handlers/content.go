package handlers

import (
	"net/http"
	"strings"

	"github.com/puppe1990/cais/pkg/cais"
	"github.com/puppe1990/cais/pkg/cais/flash"
	"github.com/puppe1990/cais/pkg/cais/meta"
	inertia "github.com/romsar/gonertia/v3"

	"github.com/puppe1990/atelie/internal/content"
	"github.com/puppe1990/atelie/internal/models"
	"github.com/puppe1990/atelie/internal/store"
)

type ContentHandler struct {
	store   store.Store
	site    meta.Site
	cfg     cais.Config
	inertia *inertia.Inertia
}

func NewContentHandler(s store.Store, site meta.Site, cfg cais.Config, i *inertia.Inertia) *ContentHandler {
	return &ContentHandler{store: s, site: site, cfg: cfg, inertia: i}
}

func (h *ContentHandler) Index(w http.ResponseWriter, r *http.Request) {
	shop, status := requireUserShop(h.store, h.inertia, w, r)
	if status != 0 {
		return
	}
	briefs, err := h.store.ListContentBriefs(shop.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	posts, err := h.store.ListContentPosts(shop.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	props := inertia.Props{
		"site":   meta.ForRequest(h.site, r),
		"shop":   shopPublicProps(shop),
		"story":  loadStory(h.store, shop.ID),
		"briefs": briefs,
		"posts":  posts,
	}
	if msg, ok := flash.MessageFromRequest(r); ok {
		props["flash"] = inertia.Flash{msg.Kind: msg.Message}
	}
	_ = h.inertia.Render(w, r, "Conteudo", props)
}

func (h *ContentHandler) Create(w http.ResponseWriter, r *http.Request) {
	shop, status := requireUserShop(h.store, h.inertia, w, r)
	if status != 0 {
		return
	}
	if err := parseForm(r); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	desc := strings.TrimSpace(r.FormValue("shop_description"))
	demo := strings.TrimSpace(r.FormValue("demonstrate"))
	if err := h.store.UpsertStoreStory(models.StoreStory{
		ShopID: shop.ID, ShopDescription: desc, Demonstrate: demo,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	skus, err := h.store.ListSKUsByShop(shop.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	for _, sku := range skus {
		brief := content.BuildBrief(desc, demo, sku.Name)
		if _, err := h.store.InsertContentBrief(models.ContentBrief{
			ShopID: shop.ID, SKUID: sku.ID, Channel: "instagram",
			Hook: brief.Hook, Body: brief.Body, CTA: brief.CTA,
		}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
	}
	flash.Set(w, "notice", "Roteiros de Instagram prontos. Copia e grava.", h.cfg.CookieSecure())
	h.inertia.Redirect(w, r, "/conteudo", http.StatusSeeOther)
}
