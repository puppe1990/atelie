package handlers

import (
	"net/http"
	"time"

	"github.com/puppe1990/cais/pkg/cais"
	"github.com/puppe1990/cais/pkg/cais/flash"
	"github.com/puppe1990/cais/pkg/cais/session"
	inertia "github.com/romsar/gonertia/v3"

	"github.com/puppe1990/atelie/internal/jobs"
	"github.com/puppe1990/atelie/internal/models"
	"github.com/puppe1990/atelie/internal/store"
	"github.com/puppe1990/atelie/internal/tiktok"
)

type TikTokOAuthHandler struct {
	store   store.Store
	enqueue jobs.Enqueuer
	client  *tiktok.Client
	cfg     cais.Config
	tts     tiktok.Config
	inertia *inertia.Inertia
}

func NewTikTokOAuthHandler(s store.Store, enqueue jobs.Enqueuer, tts tiktok.Config, cfg cais.Config, i *inertia.Inertia) *TikTokOAuthHandler {
	return &TikTokOAuthHandler{store: s, enqueue: enqueue, client: tiktok.NewClient(tts), cfg: cfg, tts: tts, inertia: i}
}

func (h *TikTokOAuthHandler) Connect(w http.ResponseWriter, r *http.Request) {
	uid, ok := session.UserID(r)
	if !ok {
		h.inertia.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	if !h.tts.Ready() {
		flash.Set(w, "notice", "App TikTok ainda sem APP_KEY/APP_SECRET no .env", h.cfg.CookieSecure())
		h.inertia.Redirect(w, r, "/shops/new", http.StatusSeeOther)
		return
	}
	state := tiktok.SignState(h.tts.AppSecret, uid, time.Now())
	http.Redirect(w, r, tiktok.AuthorizeURL(h.tts, state), http.StatusSeeOther)
}

func (h *TikTokOAuthHandler) Callback(w http.ResponseWriter, r *http.Request) {
	code := r.URL.Query().Get("code")
	if code == "" {
		code = r.URL.Query().Get("auth_code")
	}
	state := r.URL.Query().Get("state")
	if code == "" || state == "" {
		flash.Set(w, "notice", "TikTok não devolveu o código de autorização.", h.cfg.CookieSecure())
		h.inertia.Redirect(w, r, "/shops/new", http.StatusSeeOther)
		return
	}
	uid, err := tiktok.ParseState(h.tts.AppSecret, state, time.Now())
	if err != nil {
		flash.Set(w, "notice", "Sessão de autorização expirada. Tente de novo.", h.cfg.CookieSecure())
		h.inertia.Redirect(w, r, "/shops/new", http.StatusSeeOther)
		return
	}
	tok, err := h.client.ExchangeAuthCode(r.Context(), code)
	if err != nil {
		flash.Set(w, "notice", "Falha ao trocar o código TikTok: "+err.Error(), h.cfg.CookieSecure())
		h.inertia.Redirect(w, r, "/shops/new", http.StatusSeeOther)
		return
	}
	shops, err := h.client.GetAuthorizedShops(r.Context(), tok.AccessToken)
	if err != nil {
		flash.Set(w, "notice", "Token ok, mas Get Authorized Shops falhou: "+err.Error(), h.cfg.CookieSecure())
		h.inertia.Redirect(w, r, "/shops/new", http.StatusSeeOther)
		return
	}
	if len(shops) == 0 {
		flash.Set(w, "notice", "Nenhuma loja autorizada nesta conta TikTok.", h.cfg.CookieSecure())
		h.inertia.Redirect(w, r, "/shops/new", http.StatusSeeOther)
		return
	}
	first := shops[0]
	expires := time.Now().Add(2 * time.Hour)
	if tok.AccessExpire > 0 {
		expires = time.Unix(tok.AccessExpire, 0)
	}
	id, err := h.store.CreateShop(models.Shop{
		UserID:       uid,
		Name:         tiktok.ShopLabel(first),
		TikTokShopID: first.ID,
		Status:       "connected",
		Timezone:     tiktok.RegionTimezone(first.Region),
		TokenCipher: tiktok.EncodeShopCreds(tiktok.ShopCreds{
			AccessToken:  tok.AccessToken,
			RefreshToken: tok.RefreshToken,
			ShopCipher:   first.Cipher,
			ExpiresAt:    expires,
		}),
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := h.enqueue.EnqueueSyncShopLives(r.Context(), id); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	flash.Set(w, "notice", "Loja TikTok autorizada. Puxando pedidos afiliados…", h.cfg.CookieSecure())
	h.inertia.Redirect(w, r, "/", http.StatusSeeOther)
}
