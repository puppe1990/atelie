package channels

import (
	"context"
	"crypto/sha1"
	"fmt"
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

func (s Sandbox) ListOrders(ctx context.Context) ([]Order, error) {
	_ = ctx
	now := s.now()
	return []Order{
		{ExternalID: "live-midi-1", SKUCode: "MIDI", Channel: "live", Units: 10, GMVCents: 129000, SoldAt: now.Add(-2 * time.Hour)},
		{ExternalID: "shopee-linho-1", SKUCode: "LINHO", Channel: "shopee", Units: 5, GMVCents: 94500, SoldAt: now.Add(-26 * time.Hour)},
		{ExternalID: "tiktok-over-1", SKUCode: "OVER", Channel: "tiktok", Units: 8, GMVCents: 71200, SoldAt: now.Add(-5 * time.Hour)},
		{ExternalID: "nini-midi-1", SKUCode: "MIDI", Channel: "nini", Units: 3, GMVCents: 38700, SoldAt: now.Add(-30 * time.Hour)},
	}, nil
}

func (s Sandbox) ListCampaigns(ctx context.Context) ([]Campaign, error) {
	_ = ctx
	now := s.now()
	return []Campaign{
		{ExternalID: "shopee-cat", Channel: "shopee", Name: "Catálogo Shopee", SpendCents: 15000, GMVCents: 30000, StartedAt: now.Add(-48 * time.Hour)},
		{ExternalID: "tiktok-spark", Channel: "tiktok", Name: "Spark live", SpendCents: 20000, GMVCents: 80000, StartedAt: now.Add(-10 * time.Hour)},
		{ExternalID: "nini-atacado", Channel: "nini", Name: "Nini atacado", SpendCents: 5000, GMVCents: 10000, StartedAt: now.Add(-72 * time.Hour)},
	}, nil
}

func (s Sandbox) ListSewnLots(ctx context.Context) ([]SewnLot, error) {
	_ = ctx
	now := s.now()
	return []SewnLot{
		{ExternalID: "sewn-midi-1", SKUCode: "MIDI", Pieces: 18, FinishedAt: now.Add(-3 * time.Hour)},
		{ExternalID: "sewn-linho-1", SKUCode: "LINHO", Pieces: 8, FinishedAt: now.Add(-4 * time.Hour)},
		{ExternalID: "sewn-over-1", SKUCode: "OVER", Pieces: 40, FinishedAt: now.Add(-1 * time.Hour)},
	}, nil
}

func (s Sandbox) Publish(ctx context.Context, hook, body, cta string) (PublishedPost, error) {
	_ = ctx
	_ = body
	_ = cta
	sum := sha1.Sum([]byte(hook + s.now().UTC().Format(time.RFC3339)))
	id := fmt.Sprintf("ig-%x", sum[:6])
	return PublishedPost{
		ExternalID:  id,
		Permalink:   "https://instagram.sandbox/p/" + id,
		PublishedAt: s.now(),
	}, nil
}
