package handlers

import (
	"errors"
	"net/http"
	"time"

	"github.com/puppe1990/cais/pkg/cais"
	"github.com/puppe1990/cais/pkg/cais/meta"
	"github.com/puppe1990/cais/pkg/cais/session"
	inertia "github.com/romsar/gonertia/v3"

	"github.com/puppe1990/atelie/internal/models"
	"github.com/puppe1990/atelie/internal/rank"
	"github.com/puppe1990/atelie/internal/store"
)

type CreatorHandler struct {
	store   store.Store
	site    meta.Site
	cfg     cais.Config
	inertia *inertia.Inertia
}

func NewCreatorHandler(s store.Store, site meta.Site, cfg cais.Config, i *inertia.Inertia) *CreatorHandler {
	return &CreatorHandler{store: s, site: site, cfg: cfg, inertia: i}
}

func (h *CreatorHandler) Show(w http.ResponseWriter, r *http.Request, id int64) {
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

	creator, err := h.store.FindCreatorForShop(id, shop.ID)
	if err != nil {
		http.NotFound(w, r)
		return
	}

	period := rank.NormalizePeriod(r.URL.Query().Get("period"))
	start, _ := rank.Window(time.Now(), shopLocation(shop.Timezone), period)
	lives, err := h.periodLives(shop.ID, id, start)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	_ = h.inertia.Render(w, r, "CreatorShow", inertia.Props{
		"site":    meta.ForRequest(h.site, r),
		"creator": creatorPublicProps(creator),
		"lives":   lives,
		"period":  period,
		"shop":    shopPublicProps(shop),
	})
}

func (h *CreatorHandler) periodLives(shopID, creatorID int64, start time.Time) ([]map[string]any, error) {
	all, err := h.store.ListLivesByCreator(shopID, creatorID)
	if err != nil {
		return nil, err
	}
	out := make([]map[string]any, 0, len(all))
	for _, live := range all {
		if live.StartedAt.Before(start) {
			continue
		}
		out = append(out, livePublicProps(live))
	}
	return out, nil
}

func creatorPublicProps(c models.Creator) map[string]any {
	return map[string]any{
		"id":          c.ID,
		"handle":      c.Handle,
		"displayName": c.DisplayName,
		"avatarUrl":   c.AvatarURL,
	}
}

func livePublicProps(l models.Live) map[string]any {
	return map[string]any{
		"id":           l.ID,
		"title":        l.Title,
		"startedAt":    l.StartedAt,
		"gmvCents":     l.GMVCents,
		"ordersCount":  l.OrdersCount,
		"viewersCount": l.ViewersCount,
	}
}
