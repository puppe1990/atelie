package tiktok

import (
	"context"
	"testing"
	"time"
)

func TestSandbox_threeCreatorArchetypes(t *testing.T) {
	now := time.Date(2026, 8, 16, 18, 0, 0, 0, time.UTC)
	cat := Sandbox{Now: func() time.Time { return now }}
	period := Period{Start: now.Add(-7 * 24 * time.Hour), End: now}
	creators, err := cat.ListCreators(context.Background(), ShopAuth{ShopID: 1}, period)
	if err != nil {
		t.Fatal(err)
	}
	if len(creators) != 3 {
		t.Fatalf("creators=%d", len(creators))
	}
	handles := map[string]bool{}
	for _, c := range creators {
		handles[c.Handle] = true
		if c.TikTokCreatorID == "" {
			t.Fatalf("missing id: %+v", c)
		}
	}
	for _, h := range []string{"ana_vendas", "bia_engaja", "carla_parada"} {
		if !handles[h] {
			t.Fatalf("missing %s", h)
		}
	}
	lives, err := cat.ListLives(context.Background(), ShopAuth{ShopID: 1}, period)
	if err != nil {
		t.Fatal(err)
	}
	var anaGMV, biaGMV, biaViewers int64
	var carlaInPeriod bool
	for _, l := range lives {
		if l.StartedAt.Before(period.Start) || l.StartedAt.After(period.End) {
			continue
		}
		switch l.TikTokCreatorID {
		case "creator_ana":
			anaGMV += l.GMVCents
		case "creator_bia":
			biaGMV += l.GMVCents
			biaViewers += l.ViewersCount
		case "creator_carla":
			carlaInPeriod = true
		}
	}
	if anaGMV <= biaGMV {
		t.Fatalf("ana GMV %d should beat bia %d", anaGMV, biaGMV)
	}
	if biaViewers <= 0 || biaGMV <= 0 {
		t.Fatalf("bia should have engagement and some GMV")
	}
	if carlaInPeriod {
		t.Fatal("carla must have no live in the 7d window")
	}
}
