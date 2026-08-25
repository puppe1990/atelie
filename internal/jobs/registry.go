package jobs

import (
	"database/sql"

	caisjobs "github.com/puppe1990/cais/pkg/cais/jobs"

	"github.com/puppe1990/atelie/internal/channels"
	"github.com/puppe1990/atelie/internal/store"
	"github.com/puppe1990/atelie/internal/tiktok"
)

// RegisterAll wires app and framework jobs into the worker registry.
func RegisterAll(reg *caisjobs.Registry, db *sql.DB, s store.Store) {
	RegisterAllWithCatalog(reg, db, s, tiktok.Router{
		Official: tiktok.NewOfficial(tiktok.LoadConfig()),
		Sandbox:  tiktok.Sandbox{},
	})
}

func RegisterAllWithCatalog(reg *caisjobs.Registry, db *sql.DB, s store.Store, cat tiktok.Catalog) {
	reg.Register(caisjobs.KindPruneSessions, caisjobs.PruneSessionsHandler(db))
	reg.Register(KindSyncShopLives, PerformSyncShopLives(s, cat))
	reg.Register(KindSyncAtelier, PerformSyncAtelier(s, channels.Sandbox{}))
	// cais:jobs-register
}
