package handlers

import (
	"errors"
	"net/http"

	"github.com/puppe1990/cais/pkg/cais/session"
	inertia "github.com/romsar/gonertia/v3"

	"github.com/puppe1990/atelie/internal/models"
	"github.com/puppe1990/atelie/internal/store"
)

func requireUserShop(s store.Store, i *inertia.Inertia, w http.ResponseWriter, r *http.Request) (models.Shop, int) {
	uid, ok := session.UserID(r)
	if !ok {
		i.Redirect(w, r, "/login", http.StatusSeeOther)
		return models.Shop{}, http.StatusSeeOther
	}
	shop, err := s.LatestShopForUser(uid)
	if errors.Is(err, store.ErrNotFound) {
		i.Redirect(w, r, "/shops/new", http.StatusSeeOther)
		return models.Shop{}, http.StatusSeeOther
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return models.Shop{}, http.StatusInternalServerError
	}
	return shop, 0
}
