package channels

import (
	"context"
	"time"
)

type Order struct {
	ExternalID string
	SKUCode    string
	Channel    string
	Units      int
	GMVCents   int64
	SoldAt     time.Time
}

type Campaign struct {
	ExternalID string
	Channel    string
	Name       string
	SpendCents int64
	GMVCents   int64
	StartedAt  time.Time
}

type SewnLot struct {
	ExternalID string
	SKUCode    string
	Pieces     int
	FinishedAt time.Time
}

type PublishedPost struct {
	ExternalID  string
	Permalink   string
	PublishedAt time.Time
}

type Catalog interface {
	ListOrders(ctx context.Context) ([]Order, error)
	ListCampaigns(ctx context.Context) ([]Campaign, error)
	ListSewnLots(ctx context.Context) ([]SewnLot, error)
	Publish(ctx context.Context, hook, body, cta string) (PublishedPost, error)
}
