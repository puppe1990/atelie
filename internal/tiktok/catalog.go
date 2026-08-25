package tiktok

import (
	"context"
	"time"
)

type Catalog interface {
	ListCreators(ctx context.Context, shop ShopAuth, period Period) ([]Creator, error)
	ListLives(ctx context.Context, shop ShopAuth, period Period) ([]Live, error)
	ListOrders(ctx context.Context, shop ShopAuth, period Period) ([]Order, error)
}

type Order struct {
	TikTokOrderID   string
	TikTokCreatorID string
	Handle          string
	ProductID       string
	ProductName     string
	Channel         string
	LiveID          string
	Title           string
	Status          string
	CreatedAt       time.Time
	GMVCents        int64
}
