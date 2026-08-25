package handlers

import (
	"net/http"

	"github.com/puppe1990/cais/pkg/cais"
	"github.com/puppe1990/cais/pkg/cais/flash"
	"github.com/puppe1990/cais/pkg/cais/meta"
	inertia "github.com/romsar/gonertia/v3"

	"github.com/puppe1990/atelie/internal/instagram"
	"github.com/puppe1990/atelie/internal/jobs"
	"github.com/puppe1990/atelie/internal/models"
	"github.com/puppe1990/atelie/internal/nini"
	"github.com/puppe1990/atelie/internal/shopee"
	"github.com/puppe1990/atelie/internal/store"
	"github.com/puppe1990/atelie/internal/tiktokads"
)

type ChannelHandler struct {
	store   store.Store
	enqueue jobs.Enqueuer
	site    meta.Site
	cfg     cais.Config
	inertia *inertia.Inertia
}

func NewChannelHandler(s store.Store, enqueue jobs.Enqueuer, site meta.Site, cfg cais.Config, i *inertia.Inertia) *ChannelHandler {
	return &ChannelHandler{store: s, enqueue: enqueue, site: site, cfg: cfg, inertia: i}
}

func (h *ChannelHandler) Connect(w http.ResponseWriter, r *http.Request, channel string) {
	shop, status := requireUserShop(h.store, h.inertia, w, r)
	if status != 0 {
		return
	}
	if !validChannel(channel) {
		http.NotFound(w, r)
		return
	}
	if _, err := h.store.UpsertChannelAccount(models.ChannelAccount{
		ShopID: shop.ID, Channel: channel, Status: "sandbox", ExternalID: "sandbox-" + channel,
	}); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := enqueueShopSync(h.enqueue, r.Context(), shop.ID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	flash.Set(w, "notice", "Sandbox "+channel+" conectado. Puxando a API de teste.", h.cfg.CookieSecure())
	h.inertia.Redirect(w, r, "/", http.StatusSeeOther)
}

func validChannel(ch string) bool {
	switch ch {
	case "shopee", "tiktok_ads", "instagram", "nini":
		return true
	default:
		return false
	}
}

func channelReadyFlags() map[string]bool {
	return map[string]bool{
		"shopee":    shopee.LoadConfig().Ready(),
		"tiktokAds": tiktokads.LoadConfig().Ready(),
		"instagram": instagram.LoadConfig().Ready(),
		"nini":      nini.LoadConfig().Ready(),
	}
}
