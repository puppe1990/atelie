package tiktok

import (
	"context"
	"time"
)

type Sandbox struct {
	Now func() time.Time
}

func (s Sandbox) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now().UTC()
}

func (s Sandbox) ListCreators(ctx context.Context, shop ShopAuth, period Period) ([]Creator, error) {
	_ = ctx
	_ = shop
	_ = period
	return []Creator{
		{TikTokCreatorID: "creator_ana", Handle: "ana_vendas", DisplayName: "Ana Vendas"},
		{TikTokCreatorID: "creator_bia", Handle: "bia_engaja", DisplayName: "Bia Engaja"},
		{TikTokCreatorID: "creator_carla", Handle: "carla_parada", DisplayName: "Carla Parada"},
	}, nil
}

func (s Sandbox) ListLives(ctx context.Context, shop ShopAuth, period Period) ([]Live, error) {
	_ = ctx
	_ = shop
	now := s.now()
	end := func(t time.Time) *time.Time { return &t }
	all := []Live{
		{
			TikTokLiveID: "live_ana_1", TikTokCreatorID: "creator_ana", Title: "Live skincare",
			StartedAt: now.Add(-6 * time.Hour), EndedAt: end(now.Add(-4 * time.Hour)),
			GMVCents: 150000, OrdersCount: 12, ViewersCount: 800, LikesCount: 200, CommentsCount: 40,
		},
		{
			TikTokLiveID: "live_ana_2", TikTokCreatorID: "creator_ana", Title: "Live restock",
			StartedAt: now.Add(-50 * time.Hour), EndedAt: end(now.Add(-48 * time.Hour)),
			GMVCents: 90000, OrdersCount: 7, ViewersCount: 400, LikesCount: 80, CommentsCount: 15,
		},
		{
			TikTokLiveID: "live_bia_1", TikTokCreatorID: "creator_bia", Title: "Live bate-papo",
			StartedAt: now.Add(-3 * time.Hour), EndedAt: end(now.Add(-1 * time.Hour)),
			GMVCents: 8000, OrdersCount: 1, ViewersCount: 5000, LikesCount: 900, CommentsCount: 300,
		},
		{
			TikTokLiveID: "live_carla_old", TikTokCreatorID: "creator_carla", Title: "Live antiga",
			StartedAt: now.Add(-20 * 24 * time.Hour), EndedAt: end(now.Add(-20*24*time.Hour + 2*time.Hour)),
			GMVCents: 30000, OrdersCount: 3, ViewersCount: 200,
		},
	}
	out := make([]Live, 0, len(all))
	for _, l := range all {
		if !period.Start.IsZero() && l.StartedAt.Before(period.Start) {
			continue
		}
		if !period.End.IsZero() && l.StartedAt.After(period.End) {
			continue
		}
		out = append(out, l)
	}
	return out, nil
}

func (s Sandbox) atShopHour(daysAgo, hour int) time.Time {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		loc = time.UTC
	}
	now := s.now().In(loc)
	return time.Date(now.Year(), now.Month(), now.Day(), hour, 12, 0, 0, loc).AddDate(0, 0, -daysAgo)
}

func (s Sandbox) ListOrders(ctx context.Context, shop ShopAuth, period Period) ([]Order, error) {
	_ = ctx
	_ = shop
	all := []Order{
		{TikTokOrderID: "ord_ana_1", TikTokCreatorID: "creator_ana", Handle: "ana_vendas", ProductID: "sku_serum", ProductName: "Sérum Glow", Channel: "LIVE", LiveID: "live_ana_1", Title: "Live skincare", Status: "COMPLETED", CreatedAt: s.atShopHour(1, 21), GMVCents: 8900},
		{TikTokOrderID: "ord_ana_2", TikTokCreatorID: "creator_ana", Handle: "ana_vendas", ProductID: "sku_serum", ProductName: "Sérum Glow", Channel: "LIVE", LiveID: "live_ana_1", Title: "Live skincare", Status: "COMPLETED", CreatedAt: s.atShopHour(1, 21), GMVCents: 8900},
		{TikTokOrderID: "ord_ana_3", TikTokCreatorID: "creator_ana", Handle: "ana_vendas", ProductID: "sku_kit", ProductName: "Kit restock", Channel: "LIVE", LiveID: "live_ana_2", Title: "Live restock", Status: "COMPLETED", CreatedAt: s.atShopHour(2, 12), GMVCents: 12900},
		{TikTokOrderID: "ord_ana_4", TikTokCreatorID: "creator_ana", Handle: "ana_vendas", ProductID: "sku_serum", ProductName: "Sérum Glow", Channel: "LIVE", LiveID: "live_ana_1", Title: "Live skincare", Status: "COMPLETED", CreatedAt: s.atShopHour(1, 22), GMVCents: 8900},
		{TikTokOrderID: "ord_ana_x", TikTokCreatorID: "creator_ana", Handle: "ana_vendas", ProductID: "sku_kit", ProductName: "Kit restock", Channel: "LIVE", LiveID: "live_ana_1", Title: "Live skincare", Status: "CANCELLED", CreatedAt: s.atShopHour(1, 22), GMVCents: 12900},
		{TikTokOrderID: "ord_bia_1", TikTokCreatorID: "creator_bia", Handle: "bia_engaja", ProductID: "sku_lip", ProductName: "Lip oil", Channel: "LIVE", LiveID: "live_bia_1", Title: "Live bate-papo", Status: "COMPLETED", CreatedAt: s.atShopHour(1, 15), GMVCents: 4900},
		{TikTokOrderID: "ord_bia_2", TikTokCreatorID: "creator_bia", Handle: "bia_engaja", ProductID: "sku_mask", ProductName: "Máscara night", Channel: "VIDEO", LiveID: "", Title: "Review máscara", Status: "COMPLETED", CreatedAt: s.atShopHour(3, 11), GMVCents: 5900},
		{TikTokOrderID: "ord_bia_3", TikTokCreatorID: "creator_bia", Handle: "bia_engaja", ProductID: "sku_serum", ProductName: "Sérum Glow", Channel: "SHOWCASE", LiveID: "", Title: "Vitrine", Status: "COMPLETED", CreatedAt: s.atShopHour(2, 10), GMVCents: 8900},
		{TikTokOrderID: "ord_bia_4", TikTokCreatorID: "creator_bia", Handle: "bia_engaja", ProductID: "sku_lip", ProductName: "Lip oil", Channel: "LIVE", LiveID: "live_bia_1", Title: "Live bate-papo", Status: "COMPLETED", CreatedAt: s.atShopHour(1, 15), GMVCents: 4900},
	}
	out := make([]Order, 0, len(all))
	for _, o := range all {
		if !period.Start.IsZero() && o.CreatedAt.Before(period.Start) {
			continue
		}
		if !period.End.IsZero() && o.CreatedAt.After(period.End) {
			continue
		}
		out = append(out, o)
	}
	return out, nil
}
