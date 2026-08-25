package handlers

import (
	"errors"
	"net/http"
	"time"

	"github.com/puppe1990/cais/pkg/cais"
	"github.com/puppe1990/cais/pkg/cais/flash"
	"github.com/puppe1990/cais/pkg/cais/meta"
	"github.com/puppe1990/cais/pkg/cais/session"
	inertia "github.com/romsar/gonertia/v3"

	"github.com/puppe1990/atelie/internal/jobs"
	"github.com/puppe1990/atelie/internal/models"
	"github.com/puppe1990/atelie/internal/rank"
	"github.com/puppe1990/atelie/internal/store"
)

type DashboardHandler struct {
	store   store.Store
	enqueue jobs.Enqueuer
	site    meta.Site
	cfg     cais.Config
	inertia *inertia.Inertia
}

func NewDashboardHandler(s store.Store, enqueue jobs.Enqueuer, site meta.Site, cfg cais.Config, i *inertia.Inertia) *DashboardHandler {
	return &DashboardHandler{store: s, enqueue: enqueue, site: site, cfg: cfg, inertia: i}
}

func (h *DashboardHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	uid, ok := session.UserID(r)
	if !ok {
		h.inertia.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	shop, err := h.store.LatestShopForUser(uid)
	if errors.Is(err, store.ErrNotFound) {
		h.inertia.Redirect(w, r, "/shops/new", http.StatusSeeOther)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	period := rank.NormalizePeriod(r.URL.Query().Get("period"))
	loc := shopLocation(shop.Timezone)
	start, _ := rank.Window(time.Now(), loc, period)

	rows, err := h.rankRows(shop.ID, start)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	syncing, err := shopSyncing(h.store, shop.ID)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	props := inertia.Props{
		"site":      meta.ForRequest(h.site, r),
		"shop":      shopPublicProps(shop),
		"period":    period,
		"rows":      rows,
		"syncing":   syncing,
		"shopError": shop.Status == "error",
	}
	if msg, ok := flash.MessageFromRequest(r); ok {
		props["flash"] = inertia.Flash{msg.Kind: msg.Message}
	}
	_ = h.inertia.Render(w, r, "Dashboard", props)
}

func (h *DashboardHandler) rankRows(shopID int64, start time.Time) ([]rank.Row, error) {
	creators, err := h.store.ListCreatorsByShop(shopID)
	if err != nil {
		return nil, err
	}
	lives, err := h.store.ListLivesByShop(shopID)
	if err != nil {
		return nil, err
	}
	return rank.Sort(rank.Aggregate(creators, lives, start)), nil
}

func shopLocation(name string) *time.Location {
	if name == "" {
		return time.UTC
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		return time.UTC
	}
	return loc
}

func shopSyncing(s store.Store, shopID int64) (bool, error) {
	run, err := s.LatestSyncRun(shopID)
	if errors.Is(err, store.ErrNotFound) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	return run.Status == "running", nil
}

func shopPublicProps(shop models.Shop) map[string]any {
	return map[string]any{
		"id":            shop.ID,
		"name":          shop.Name,
		"status":        shop.Status,
		"lastSyncError": shop.LastSyncError,
		"lastSyncAt":    shop.LastSyncAt,
	}
}
