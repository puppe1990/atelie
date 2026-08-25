package channels

import (
	"context"
	"testing"
	"time"
)

func TestSandbox_listsOrdersAcrossLiveShopeeTikTokNini(t *testing.T) {
	cat := Sandbox{Now: func() time.Time { return time.Date(2026, 8, 25, 15, 0, 0, 0, time.UTC) }}
	orders, err := cat.ListOrders(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	by := map[string]Order{}
	for _, o := range orders {
		by[o.ExternalID] = o
	}
	if by["live-midi-1"].SKUCode != "MIDI" || by["live-midi-1"].Channel != "live" {
		t.Fatalf("live midi %+v", by["live-midi-1"])
	}
	if by["shopee-linho-1"].Channel != "shopee" || by["tiktok-over-1"].Channel != "tiktok" || by["nini-midi-1"].Channel != "nini" {
		t.Fatalf("channels %+v", by)
	}
}

func TestSandbox_listsCampaignsForThreeAdChannels(t *testing.T) {
	cat := Sandbox{}
	ads, err := cat.ListCampaigns(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(ads) != 3 {
		t.Fatalf("ads=%d", len(ads))
	}
	seen := map[string]bool{}
	for _, a := range ads {
		seen[a.Channel] = true
		if a.SpendCents <= 0 || a.ExternalID == "" {
			t.Fatalf("%+v", a)
		}
	}
	if !seen["shopee"] || !seen["tiktok"] || !seen["nini"] {
		t.Fatalf("seen=%v", seen)
	}
}

func TestSandbox_listsSewnLotsForThreeSKUs(t *testing.T) {
	cat := Sandbox{}
	lots, err := cat.ListSewnLots(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(lots) != 3 {
		t.Fatalf("lots=%d", len(lots))
	}
}

func TestSandbox_publishReturnsPermalink(t *testing.T) {
	cat := Sandbox{}
	post, err := cat.Publish(context.Background(), "hook", "body", "cta")
	if err != nil {
		t.Fatal(err)
	}
	if post.ExternalID == "" || post.Permalink == "" {
		t.Fatalf("%+v", post)
	}
}
