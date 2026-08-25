package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	caisjobs "github.com/puppe1990/cais/pkg/cais/jobs"

	"github.com/puppe1990/atelie/internal/models"
	"github.com/puppe1990/atelie/internal/rank"
	"github.com/puppe1990/atelie/internal/store"
	"github.com/puppe1990/atelie/internal/tiktok"
)

const KindSyncShopLives = "SyncShopLives"

type SyncShopLivesPayload struct {
	ShopID int64 `json:"shop_id"`
}

func PerformSyncShopLives(s store.Store, cat tiktok.Catalog) caisjobs.Handler {
	return func(ctx context.Context, payload []byte) error {
		var p SyncShopLivesPayload
		if err := json.Unmarshal(payload, &p); err != nil {
			return fmt.Errorf("decode SyncShopLives payload: %w", err)
		}
		if p.ShopID == 0 {
			return fmt.Errorf("sync shop lives: shop_id required")
		}
		shop, err := findShopByID(s, p.ShopID)
		if err != nil {
			return err
		}
		runID, err := s.InsertSyncRun(models.SyncRun{ShopID: shop.ID, Status: "running", StartedAt: time.Now().UTC()})
		if err != nil {
			return fmt.Errorf("insert sync run: %w", err)
		}
		loc, err := time.LoadLocation(shop.Timezone)
		if err != nil {
			loc = time.UTC
		}
		start, end := rank.Window(time.Now(), loc, rank.Period7d)
		period := tiktok.Period{Start: start, End: end}
		auth := tiktok.AuthFromShop(shop)

		creators, err := cat.ListCreators(ctx, auth, period)
		if err != nil {
			_ = s.FinishSyncRun(runID, "failed", 0, 0, err.Error())
			_ = s.UpdateShopSync(shop.ID, "error", err.Error())
			return fmt.Errorf("list creators: %w", err)
		}
		upsertedCreators := 0
		idByTikTok := map[string]int64{}
		for _, c := range creators {
			id, uerr := s.UpsertCreator(models.Creator{
				ShopID: shop.ID, TikTokCreatorID: c.TikTokCreatorID,
				Handle: c.Handle, DisplayName: c.DisplayName, AvatarURL: c.AvatarURL,
			})
			if uerr != nil {
				_ = s.FinishSyncRun(runID, "partial", upsertedCreators, 0, uerr.Error())
				_ = s.UpdateShopSync(shop.ID, "error", uerr.Error())
				return fmt.Errorf("upsert creator: %w", uerr)
			}
			idByTikTok[c.TikTokCreatorID] = id
			upsertedCreators++
		}

		lives, err := cat.ListLives(ctx, auth, period)
		if err != nil {
			_ = s.FinishSyncRun(runID, "partial", upsertedCreators, 0, err.Error())
			_ = s.UpdateShopSync(shop.ID, "error", err.Error())
			return fmt.Errorf("list lives: %w", err)
		}
		upsertedLives := 0
		for _, l := range lives {
			cid, ok := idByTikTok[l.TikTokCreatorID]
			if !ok {
				cid, err = ensureCreator(s, shop.ID, l.TikTokCreatorID)
				if err != nil {
					_ = s.FinishSyncRun(runID, "partial", upsertedCreators, upsertedLives, err.Error())
					_ = s.UpdateShopSync(shop.ID, "error", err.Error())
					return err
				}
			}
			if _, uerr := s.UpsertLive(models.Live{
				ShopID: shop.ID, CreatorID: cid, TikTokLiveID: l.TikTokLiveID,
				Title: l.Title, StartedAt: l.StartedAt, EndedAt: l.EndedAt,
				GMVCents: l.GMVCents, OrdersCount: l.OrdersCount, ViewersCount: l.ViewersCount,
				LikesCount: l.LikesCount, CommentsCount: l.CommentsCount,
			}); uerr != nil {
				_ = s.FinishSyncRun(runID, "partial", upsertedCreators, upsertedLives, uerr.Error())
				_ = s.UpdateShopSync(shop.ID, "error", uerr.Error())
				return fmt.Errorf("upsert live: %w", uerr)
			}
			upsertedLives++
		}
		if orders, oerr := cat.ListOrders(ctx, auth, period); oerr != nil {
			_ = s.FinishSyncRun(runID, "partial", upsertedCreators, upsertedLives, oerr.Error())
			_ = s.UpdateShopSync(shop.ID, "error", oerr.Error())
			return fmt.Errorf("list orders: %w", oerr)
		} else {
			for _, o := range orders {
				if _, uerr := s.UpsertOrder(models.AffiliateOrder{
					ShopID: shop.ID, TikTokOrderID: o.TikTokOrderID, TikTokCreatorID: o.TikTokCreatorID,
					Handle: o.Handle, ProductID: o.ProductID, ProductName: o.ProductName, Channel: o.Channel,
					LiveID: o.LiveID, Title: o.Title, Status: o.Status, CreatedAt: o.CreatedAt, GMVCents: o.GMVCents,
				}); uerr != nil {
					_ = s.FinishSyncRun(runID, "partial", upsertedCreators, upsertedLives, uerr.Error())
					_ = s.UpdateShopSync(shop.ID, "error", uerr.Error())
					return fmt.Errorf("upsert order: %w", uerr)
				}
			}
		}
		if err := s.FinishSyncRun(runID, "ok", upsertedCreators, upsertedLives, ""); err != nil {
			return err
		}
		status := shop.Status
		if status == "error" {
			status = "sandbox"
		}
		return s.UpdateShopSync(shop.ID, status, "")
	}
}

func findShopByID(s store.Store, shopID int64) (models.Shop, error) {
	return s.FindShopByID(shopID)
}

func ensureCreator(s store.Store, shopID int64, tiktokID string) (int64, error) {
	return s.UpsertCreator(models.Creator{ShopID: shopID, TikTokCreatorID: tiktokID, Handle: tiktokID})
}
