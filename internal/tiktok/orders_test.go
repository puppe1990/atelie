package tiktok

import (
	"encoding/json"
	"testing"
	"time"
)

func TestParseAffiliateOrders_mapsCreatorAndLiveGMV(t *testing.T) {
	raw := []json.RawMessage{
		json.RawMessage(`{
			"creator": {"id": "c1", "username": "ana_vendas", "nickname": "Ana"},
			"content_type": "LIVE",
			"live_id": "L1",
			"live_title": "Live skincare",
			"create_time": 1710000000,
			"commission_base": 1500.50
		}`),
		json.RawMessage(`{
			"creator_id": "c1",
			"creator_username": "ana_vendas",
			"content_type": "LIVE",
			"live_id": "L1",
			"create_time": 1710003600,
			"commission_base": 900
		}`),
	}
	orders := parseAffiliateOrders(raw)
	if len(orders) != 2 {
		t.Fatalf("orders=%d", len(orders))
	}
	creators, lives := ordersToCatalog(orders)
	if len(creators) != 1 || creators[0].Handle != "ana_vendas" {
		t.Fatalf("creators=%+v", creators)
	}
	if len(lives) != 1 || lives[0].TikTokLiveID != "L1" {
		t.Fatalf("lives=%+v", lives)
	}
	if lives[0].OrdersCount != 2 {
		t.Fatalf("orders count=%d", lives[0].OrdersCount)
	}
	if lives[0].GMVCents < 900 {
		t.Fatalf("gmv=%d", lives[0].GMVCents)
	}
}

func TestOrdersToCatalog_nonLiveBecomesSyntheticLive(t *testing.T) {
	orders := []affiliateOrder{{
		CreatorID: "c2", Handle: "bia_engaja", ContentType: "VIDEO",
		GMVCents: 8000, CreatedAt: time.Date(2026, 8, 16, 12, 0, 0, 0, time.UTC),
	}}
	creators, lives := ordersToCatalog(orders)
	if len(creators) != 1 || len(lives) != 1 {
		t.Fatalf("c=%d l=%d", len(creators), len(lives))
	}
	if lives[0].TikTokLiveID != "orders-c2" {
		t.Fatalf("id=%s", lives[0].TikTokLiveID)
	}
}
