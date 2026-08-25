package handlers

import (
	"context"
	"fmt"
	"net/http"

	"github.com/puppe1990/cais/pkg/cais"
	"github.com/puppe1990/cais/pkg/cais/flash"
	"github.com/puppe1990/cais/pkg/cais/meta"
	"github.com/puppe1990/cais/pkg/cais/session"
	inertia "github.com/romsar/gonertia/v3"

	"github.com/puppe1990/atelie/internal/jobs"
	"github.com/puppe1990/atelie/internal/models"
	"github.com/puppe1990/atelie/internal/store"
)

type ShopHandler struct {
	store       store.Store
	enqueue     jobs.Enqueuer
	site        meta.Site
	cfg         cais.Config
	tiktokReady bool
	inertia     *inertia.Inertia
}

func NewShopHandler(s store.Store, enqueue jobs.Enqueuer, site meta.Site, cfg cais.Config, i *inertia.Inertia) *ShopHandler {
	return NewShopHandlerWithTikTok(s, enqueue, site, cfg, false, i)
}

func NewShopHandlerWithTikTok(s store.Store, enqueue jobs.Enqueuer, site meta.Site, cfg cais.Config, tiktokReady bool, i *inertia.Inertia) *ShopHandler {
	return &ShopHandler{store: s, enqueue: enqueue, site: site, cfg: cfg, tiktokReady: tiktokReady, inertia: i}
}

func (h *ShopHandler) New(w http.ResponseWriter, r *http.Request) {
	if _, ok := session.UserID(r); !ok {
		h.inertia.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	props := inertia.Props{"site": meta.ForRequest(h.site, r), "tiktokReady": h.tiktokReady}
	if msg, ok := flash.MessageFromRequest(r); ok {
		props["flash"] = inertia.Flash{msg.Kind: msg.Message}
	}
	_ = h.inertia.Render(w, r, "ShopNew", props)
}

func (h *ShopHandler) Create(w http.ResponseWriter, r *http.Request) {
	uid, ok := session.UserID(r)
	if !ok {
		h.inertia.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	id, err := h.store.CreateShop(models.Shop{
		UserID:       uid,
		Name:         "Minha loja",
		TikTokShopID: fmt.Sprintf("sandbox-%d", uid),
		Status:       "sandbox",
		Timezone:     "America/Sao_Paulo",
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := enqueueShopSync(h.enqueue, r.Context(), id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	flash.Set(w, "notice", "Loja conectada. Puxando lives, Shopee, TikTok, Nini e fábrica…", h.cfg.CookieSecure())
	h.inertia.Redirect(w, r, "/", http.StatusSeeOther)
}

func (h *ShopHandler) Sync(w http.ResponseWriter, r *http.Request, shopID int64) {
	uid, ok := session.UserID(r)
	if !ok {
		h.inertia.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	if _, err := h.store.FindShopForUser(shopID, uid); err != nil {
		http.NotFound(w, r)
		return
	}
	if err := enqueueShopSync(h.enqueue, r.Context(), shopID); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	flash.Set(w, "notice", "Puxando canais sandbox: lives, ads, vendas, costura e Instagram.", h.cfg.CookieSecure())
	h.inertia.Redirect(w, r, "/", http.StatusSeeOther)
}

func enqueueShopSync(enq jobs.Enqueuer, ctx context.Context, shopID int64) error {
	if err := enq.EnqueueSyncShopLives(ctx, shopID); err != nil {
		return err
	}
	return enq.EnqueueSyncAtelier(ctx, shopID)
}
