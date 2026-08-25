package handlers

import (
	"net/http"
	"strings"
	"time"

	"github.com/puppe1990/cais/pkg/cais"
	"github.com/puppe1990/cais/pkg/cais/flash"
	"github.com/puppe1990/cais/pkg/cais/meta"
	inertia "github.com/romsar/gonertia/v3"

	adstats "github.com/puppe1990/atelie/internal/ads"
	"github.com/puppe1990/atelie/internal/models"
	"github.com/puppe1990/atelie/internal/store"
)

type AdHandler struct {
	store   store.Store
	site    meta.Site
	cfg     cais.Config
	inertia *inertia.Inertia
}

func NewAdHandler(s store.Store, site meta.Site, cfg cais.Config, i *inertia.Inertia) *AdHandler {
	return &AdHandler{store: s, site: site, cfg: cfg, inertia: i}
}

func (h *AdHandler) Index(w http.ResponseWriter, r *http.Request) {
	shop, status := requireUserShop(h.store, h.inertia, w, r)
	if status != 0 {
		return
	}
	list, err := h.store.ListAds(shop.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	rows := make([]map[string]any, 0, len(list))
	for _, ad := range list {
		rows = append(rows, map[string]any{
			"id":         ad.ID,
			"channel":    ad.Channel,
			"name":       ad.Name,
			"spendCents": ad.SpendCents,
			"gmvCents":   ad.GMVCents,
			"roasBps":    adstats.ROASBps(ad.GMVCents, ad.SpendCents),
			"startedAt":  ad.StartedAt,
		})
	}
	props := inertia.Props{
		"site":        meta.ForRequest(h.site, r),
		"shop":        shopPublicProps(shop),
		"ads":         rows,
		"bestChannel": adstats.BestChannel(list),
	}
	if msg, ok := flash.MessageFromRequest(r); ok {
		props["flash"] = inertia.Flash{msg.Kind: msg.Message}
	}
	_ = h.inertia.Render(w, r, "Anuncios", props)
}

func (h *AdHandler) Create(w http.ResponseWriter, r *http.Request) {
	shop, status := requireUserShop(h.store, h.inertia, w, r)
	if status != 0 {
		return
	}
	if err := parseForm(r); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	channel := strings.ToLower(strings.TrimSpace(r.FormValue("channel")))
	if !validAdChannel(channel) {
		list, _ := h.store.ListAds(shop.ID)
		ctx := inertia.SetValidationErrors(r.Context(), inertia.ValidationErrors{
			"channel": "Canal tem que ser Shopee, TikTok ou Nini — o resto a loja nem usa.",
		})
		_ = h.inertia.Render(w, r.WithContext(ctx), "Anuncios", inertia.Props{
			"site": meta.ForRequest(h.site, r),
			"shop": shopPublicProps(shop),
			"ads":  list,
		})
		return
	}
	if _, err := h.store.InsertAd(models.Ad{
		ShopID:     shop.ID,
		Channel:    channel,
		Name:       strings.TrimSpace(r.FormValue("name")),
		SpendCents: formInt64(r, "spend_cents"),
		GMVCents:   formInt64(r, "gmv_cents"),
		StartedAt:  time.Now().UTC(),
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	flash.Set(w, "notice", "Anúncio lançado. Olha o ROAS antes de aumentar o budget.", h.cfg.CookieSecure())
	h.inertia.Redirect(w, r, "/anuncios", http.StatusSeeOther)
}

func validAdChannel(ch string) bool {
	switch ch {
	case "shopee", "tiktok", "nini":
		return true
	default:
		return false
	}
}
