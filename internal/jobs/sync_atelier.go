package jobs

import (
	"context"
	"encoding/json"
	"fmt"

	caisjobs "github.com/puppe1990/cais/pkg/cais/jobs"

	"github.com/puppe1990/atelie/internal/channels"
	"github.com/puppe1990/atelie/internal/models"
	"github.com/puppe1990/atelie/internal/store"
)

const KindSyncAtelier = "SyncAtelier"

type SyncAtelierPayload struct {
	ShopID int64 `json:"shop_id"`
}

func PerformSyncAtelier(s store.Store, cat channels.Catalog) caisjobs.Handler {
	return func(ctx context.Context, payload []byte) error {
		var p SyncAtelierPayload
		if err := json.Unmarshal(payload, &p); err != nil {
			return fmt.Errorf("decode SyncAtelier payload: %w", err)
		}
		if p.ShopID == 0 {
			return fmt.Errorf("sync atelier: shop_id required")
		}
		if _, err := findShopByID(s, p.ShopID); err != nil {
			return err
		}
		skus, err := s.ListSKUsByShop(p.ShopID)
		if err != nil {
			return err
		}
		byCode := map[string]models.SKU{}
		for _, sku := range skus {
			byCode[sku.Code] = sku
		}
		if err := pullOrders(ctx, s, p.ShopID, byCode, cat); err != nil {
			return err
		}
		if err := pullCampaigns(ctx, s, p.ShopID, cat); err != nil {
			return err
		}
		if err := pullSewn(ctx, s, p.ShopID, byCode, cat); err != nil {
			return err
		}
		return publishBriefs(ctx, s, p.ShopID, cat)
	}
}

func pullOrders(ctx context.Context, s store.Store, shopID int64, byCode map[string]models.SKU, cat channels.Catalog) error {
	orders, err := cat.ListOrders(ctx)
	if err != nil {
		return fmt.Errorf("list channel orders: %w", err)
	}
	for _, o := range orders {
		sku, ok := byCode[o.SKUCode]
		if !ok {
			continue
		}
		if _, err := s.UpsertSKUSale(models.SKUSale{
			ShopID: shopID, SKUID: sku.ID, ExternalID: o.ExternalID, Units: o.Units,
			Channel: o.Channel, SoldAt: o.SoldAt, GMVCents: o.GMVCents,
			CostCents: sku.CostCents * int64(o.Units),
		}); err != nil {
			return err
		}
		if _, err := s.UpsertCashEntry(models.CashEntry{
			ShopID: shopID, Kind: "inflow", Category: "venda", AmountCents: o.GMVCents,
			HappenedAt: o.SoldAt, Note: o.Channel + " " + o.SKUCode, Source: "sale:" + o.ExternalID,
		}); err != nil {
			return err
		}
	}
	return nil
}

func pullCampaigns(ctx context.Context, s store.Store, shopID int64, cat channels.Catalog) error {
	ads, err := cat.ListCampaigns(ctx)
	if err != nil {
		return fmt.Errorf("list channel campaigns: %w", err)
	}
	for _, a := range ads {
		if _, err := s.UpsertAd(models.Ad{
			ShopID: shopID, Channel: a.Channel, ExternalID: a.ExternalID, Name: a.Name,
			SpendCents: a.SpendCents, GMVCents: a.GMVCents, StartedAt: a.StartedAt,
		}); err != nil {
			return err
		}
		if _, err := s.UpsertCashEntry(models.CashEntry{
			ShopID: shopID, Kind: "outflow", Category: "anuncio", AmountCents: a.SpendCents,
			HappenedAt: a.StartedAt, Note: a.Name, Source: "ad:" + a.ExternalID,
		}); err != nil {
			return err
		}
	}
	return nil
}

func pullSewn(ctx context.Context, s store.Store, shopID int64, byCode map[string]models.SKU, cat channels.Catalog) error {
	lots, err := cat.ListSewnLots(ctx)
	if err != nil {
		return fmt.Errorf("list sewn lots: %w", err)
	}
	for _, lot := range lots {
		sku, ok := byCode[lot.SKUCode]
		if !ok {
			continue
		}
		if _, err := s.UpsertSewnLot(models.SewnLot{
			ShopID: shopID, SKUID: sku.ID, ExternalID: lot.ExternalID,
			Pieces: lot.Pieces, FinishedAt: lot.FinishedAt,
		}); err != nil {
			return err
		}
	}
	return nil
}

func publishBriefs(ctx context.Context, s store.Store, shopID int64, cat channels.Catalog) error {
	briefs, err := s.ListContentBriefs(shopID)
	if err != nil {
		return err
	}
	posts, err := s.ListContentPosts(shopID)
	if err != nil {
		return err
	}
	done := map[int64]bool{}
	for _, p := range posts {
		if p.BriefID != 0 {
			done[p.BriefID] = true
		}
	}
	for _, b := range briefs {
		if done[b.ID] {
			continue
		}
		pub, err := cat.Publish(ctx, b.Hook, b.Body, b.CTA)
		if err != nil {
			return fmt.Errorf("publish instagram: %w", err)
		}
		if _, err := s.UpsertContentPost(models.ContentPost{
			ShopID: shopID, SKUID: b.SKUID, BriefID: b.ID, Channel: "instagram",
			ExternalID: pub.ExternalID, Permalink: pub.Permalink, Hook: b.Hook, PublishedAt: pub.PublishedAt,
		}); err != nil {
			return err
		}
	}
	return nil
}
