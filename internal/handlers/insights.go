package handlers

import (
	"net/http"
	"time"

	"github.com/puppe1990/cais/pkg/cais/flash"
	"github.com/puppe1990/cais/pkg/cais/meta"
	inertia "github.com/romsar/gonertia/v3"

	"github.com/puppe1990/cais/pkg/cais"

	"github.com/puppe1990/atelie/internal/models"
	"github.com/puppe1990/atelie/internal/rank"
	"github.com/puppe1990/atelie/internal/store"
)

type InsightsHandler struct {
	store   store.Store
	site    meta.Site
	cfg     cais.Config
	inertia *inertia.Inertia
}

func NewInsightsHandler(s store.Store, site meta.Site, cfg cais.Config, i *inertia.Inertia) *InsightsHandler {
	return &InsightsHandler{store: s, site: site, cfg: cfg, inertia: i}
}

func (h *InsightsHandler) Orders(w http.ResponseWriter, r *http.Request) {
	h.render(w, r, "Orders", func(_ models.Shop, orders []models.AffiliateOrder, start time.Time) inertia.Props {
		return inertia.Props{"orders": rank.OrdersInPeriod(orders, start)}
	})
}

func (h *InsightsHandler) Products(w http.ResponseWriter, r *http.Request) {
	h.render(w, r, "Products", func(_ models.Shop, orders []models.AffiliateOrder, start time.Time) inertia.Props {
		return inertia.Props{"products": rank.ProductRank(orders, start)}
	})
}

func (h *InsightsHandler) Mix(w http.ResponseWriter, r *http.Request) {
	h.render(w, r, "Mix", func(_ models.Shop, orders []models.AffiliateOrder, start time.Time) inertia.Props {
		return inertia.Props{"channels": rank.ChannelMix(orders, start)}
	})
}

func (h *InsightsHandler) Risk(w http.ResponseWriter, r *http.Request) {
	h.render(w, r, "Risk", func(_ models.Shop, orders []models.AffiliateOrder, start time.Time) inertia.Props {
		return inertia.Props{"risk": rank.RiskShare(orders, start)}
	})
}

func (h *InsightsHandler) Hours(w http.ResponseWriter, r *http.Request) {
	h.render(w, r, "Hours", func(shop models.Shop, orders []models.AffiliateOrder, start time.Time) inertia.Props {
		return inertia.Props{"hours": rank.HourHeatmap(orders, start, shopLocation(shop.Timezone))}
	})
}

func (h *InsightsHandler) Lives(w http.ResponseWriter, r *http.Request) {
	h.render(w, r, "Lives", func(_ models.Shop, orders []models.AffiliateOrder, start time.Time) inertia.Props {
		return inertia.Props{"lives": rank.LiveSessions(orders, start)}
	})
}

func (h *InsightsHandler) Pairs(w http.ResponseWriter, r *http.Request) {
	h.render(w, r, "Pairs", func(_ models.Shop, orders []models.AffiliateOrder, start time.Time) inertia.Props {
		return inertia.Props{"pairs": rank.ProductPairs(orders, start)}
	})
}

func (h *InsightsHandler) render(w http.ResponseWriter, r *http.Request, page string, extra func(models.Shop, []models.AffiliateOrder, time.Time) inertia.Props) {
	shop, ok := h.loadShop(w, r)
	if !ok {
		return
	}
	period := rank.NormalizePeriod(r.URL.Query().Get("period"))
	start, _ := rank.Window(time.Now(), shopLocation(shop.Timezone), period)
	orders, err := h.store.ListOrdersByShop(shop.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	props := inertia.Props{
		"site":   meta.ForRequest(h.site, r),
		"shop":   shopPublicProps(shop),
		"period": period,
	}
	for k, v := range extra(shop, orders, start) {
		props[k] = v
	}
	if msg, ok := flash.MessageFromRequest(r); ok {
		props["flash"] = inertia.Flash{msg.Kind: msg.Message}
	}
	_ = h.inertia.Render(w, r, page, props)
}

func (h *InsightsHandler) loadShop(w http.ResponseWriter, r *http.Request) (models.Shop, bool) {
	shop, status := requireUserShop(h.store, h.inertia, w, r)
	if status != 0 {
		return models.Shop{}, false
	}
	return shop, true
}
