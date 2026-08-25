package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"
	"time"

	caisjobs "github.com/puppe1990/cais/pkg/cais/jobs"

	"github.com/puppe1990/atelie/internal/instagram"
	"github.com/puppe1990/atelie/internal/models"
	"github.com/puppe1990/atelie/internal/nini"
	"github.com/puppe1990/atelie/internal/shopee"
	"github.com/puppe1990/atelie/internal/store"
	"github.com/puppe1990/atelie/internal/tiktokads"
)

const KindSyncAtelier = "SyncAtelier"

type SyncAtelierPayload struct {
	ShopID int64 `json:"shop_id"`
}

func PerformSyncAtelier(s store.Store, svc Services) caisjobs.Handler {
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
		if err := pullShopee(ctx, s, p.ShopID, byCode, svc); err != nil {
			return err
		}
		if err := pullNini(ctx, s, p.ShopID, byCode, svc); err != nil {
			return err
		}
		if err := pullTikTokAds(ctx, s, p.ShopID, svc); err != nil {
			return err
		}
		if err := pullFloor(ctx, s, p.ShopID, byCode, svc); err != nil {
			return err
		}
		return publishInstagram(ctx, s, p.ShopID, svc)
	}
}

func pullShopee(ctx context.Context, s store.Store, shopID int64, byCode map[string]models.SKU, svc Services) error {
	if svc.Shopee == nil {
		return nil
	}
	acc := channelAuth(s, shopID, "shopee")
	auth := shopee.ShopAuth{AccessToken: acc.AccessToken, Connected: acc.Status == "connected"}
	auth.ShopID, _ = strconv.ParseInt(acc.ExternalID, 10, 64)
	end := time.Now().Unix()
	orders, err := svc.Shopee.GetOrderDetails(ctx, auth, end-14*86400, end)
	if err != nil {
		return fmt.Errorf("shopee orders: %w", err)
	}
	for _, o := range orders {
		sku, ok := byCode[o.ItemSKU]
		if !ok {
			continue
		}
		gmv := brlToCents(o.ModelDiscountedPrice * float64(o.ModelQuantityPurchased))
		if err := upsertSaleAndCash(s, shopID, sku, "shopee-"+o.OrderSN, "shopee", o.ModelQuantityPurchased, gmv, time.Unix(o.CreateTime, 0)); err != nil {
			return err
		}
	}
	start := time.Now().UTC().Add(-7 * 24 * time.Hour).Format("2006-01-02")
	endDay := time.Now().UTC().Format("2006-01-02")
	rows, err := svc.Shopee.GetCPCDailyPerformance(ctx, auth, start, endDay)
	if err != nil {
		return fmt.Errorf("shopee ads: %w", err)
	}
	var spend, gmv float64
	for _, row := range rows {
		spend += row.Expense
		gmv += row.DirectGMV
	}
	if spend > 0 || gmv > 0 {
		if err := upsertAdAndCash(s, shopID, "shopee", "cpc-7d", "CPC Shopee", brlToCents(spend), brlToCents(gmv), time.Now().UTC()); err != nil {
			return err
		}
	}
	return nil
}

func pullNini(ctx context.Context, s store.Store, shopID int64, byCode map[string]models.SKU, svc Services) error {
	if svc.Nini == nil {
		return nil
	}
	acc := channelAuth(s, shopID, "nini")
	auth := nini.Auth{UserID: acc.ExternalID, AccessToken: acc.AccessToken, Connected: acc.Status == "connected"}
	orders, err := svc.Nini.SearchOrders(ctx, auth)
	if err != nil {
		return fmt.Errorf("nini orders: %w", err)
	}
	for _, o := range orders {
		soldAt, _ := time.Parse(time.RFC3339, o.DateCreated)
		for i, item := range o.OrderItems {
			sku, ok := byCode[item.Item.SellerSKU]
			if !ok {
				continue
			}
			ext := fmt.Sprintf("nini-%d-%d", o.ID, i)
			gmv := brlToCents(item.UnitPrice * float64(item.Quantity))
			if err := upsertSaleAndCash(s, shopID, sku, ext, "nini", item.Quantity, gmv, soldAt); err != nil {
				return err
			}
		}
	}
	campaigns, err := svc.Nini.ListCampaigns(ctx, auth)
	if err != nil {
		return fmt.Errorf("nini ads: %w", err)
	}
	for _, c := range campaigns {
		if err := upsertAdAndCash(s, shopID, "nini", c.ID, c.Name, brlToCents(c.Cost), brlToCents(c.Amount), time.Now().UTC()); err != nil {
			return err
		}
	}
	return nil
}

func pullTikTokAds(ctx context.Context, s store.Store, shopID int64, svc Services) error {
	if svc.TikTokAds == nil {
		return nil
	}
	acc := channelAuth(s, shopID, "tiktok_ads")
	auth := tiktokads.Auth{AdvertiserID: acc.ExternalID, AccessToken: acc.AccessToken, Connected: acc.Status == "connected"}
	start := time.Now().UTC().Add(-7 * 24 * time.Hour).Format("2006-01-02")
	end := time.Now().UTC().Format("2006-01-02")
	rows, err := svc.TikTokAds.IntegratedReport(ctx, auth, start, end)
	if err != nil {
		return fmt.Errorf("tiktok ads: %w", err)
	}
	for _, row := range rows {
		if err := upsertAdAndCash(s, shopID, "tiktok", row.Dimensions.CampaignID, row.Dimensions.CampaignName, parseMoney(row.Metrics.Spend), parseMoney(row.Metrics.TotalCompletePayment), time.Now().UTC()); err != nil {
			return err
		}
	}
	return nil
}

func pullFloor(ctx context.Context, s store.Store, shopID int64, byCode map[string]models.SKU, svc Services) error {
	if svc.Floor == nil {
		return nil
	}
	lots, err := svc.Floor.ListLots(ctx)
	if err != nil {
		return err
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

func publishInstagram(ctx context.Context, s store.Store, shopID int64, svc Services) error {
	if svc.Instagram == nil {
		return nil
	}
	acc := channelAuth(s, shopID, "instagram")
	auth := instagram.Auth{IGUserID: acc.ExternalID, AccessToken: acc.AccessToken, Connected: acc.Status == "connected"}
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
		cap := b.Hook + "\n\n" + b.Body + "\n\n" + b.CTA
		container, err := svc.Instagram.CreateMedia(ctx, auth, cap, "https://placehold.co/1080x1350.jpg?text="+b.Hook)
		if err != nil {
			return fmt.Errorf("instagram media: %w", err)
		}
		pub, err := svc.Instagram.PublishMedia(ctx, auth, container.ID)
		if err != nil {
			return fmt.Errorf("instagram publish: %w", err)
		}
		if _, err := s.UpsertContentPost(models.ContentPost{
			ShopID: shopID, SKUID: b.SKUID, BriefID: b.ID, Channel: "instagram",
			ExternalID: pub.ID, Permalink: pub.Permalink, Hook: b.Hook, PublishedAt: time.Now().UTC(),
		}); err != nil {
			return err
		}
	}
	return nil
}

func upsertSaleAndCash(s store.Store, shopID int64, sku models.SKU, ext, channel string, units int, gmv int64, at time.Time) error {
	if at.IsZero() {
		at = time.Now().UTC()
	}
	if _, err := s.UpsertSKUSale(models.SKUSale{
		ShopID: shopID, SKUID: sku.ID, ExternalID: ext, Units: units, Channel: channel,
		SoldAt: at, GMVCents: gmv, CostCents: sku.CostCents * int64(units),
	}); err != nil {
		return err
	}
	_, err := s.UpsertCashEntry(models.CashEntry{
		ShopID: shopID, Kind: "inflow", Category: "venda", AmountCents: gmv,
		HappenedAt: at, Note: channel + " " + sku.Code, Source: "sale:" + ext,
	})
	return err
}

func upsertAdAndCash(s store.Store, shopID int64, channel, ext, name string, spend, gmv int64, at time.Time) error {
	if _, err := s.UpsertAd(models.Ad{
		ShopID: shopID, Channel: channel, ExternalID: ext, Name: name,
		SpendCents: spend, GMVCents: gmv, StartedAt: at,
	}); err != nil {
		return err
	}
	_, err := s.UpsertCashEntry(models.CashEntry{
		ShopID: shopID, Kind: "outflow", Category: "anuncio", AmountCents: spend,
		HappenedAt: at, Note: name, Source: "ad:" + ext,
	})
	return err
}

func channelAuth(s store.Store, shopID int64, channel string) models.ChannelAccount {
	a, err := s.FindChannelAccount(shopID, channel)
	if err != nil {
		return models.ChannelAccount{ShopID: shopID, Channel: channel, Status: "sandbox"}
	}
	return a
}

func brlToCents(v float64) int64 {
	if v < 0 {
		return int64(v*100 - 0.5)
	}
	return int64(v*100 + 0.5)
}

func parseMoney(s string) int64 {
	var f float64
	_, _ = fmt.Sscanf(s, "%f", &f)
	return brlToCents(f)
}
