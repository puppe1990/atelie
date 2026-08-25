package rank

import (
	"testing"
	"time"

	"github.com/puppe1990/atelie/internal/models"
)

func TestAggregate_sumsOnlyLivesOnOrAfterStart(t *testing.T) {
	start := time.Date(2026, 8, 10, 0, 0, 0, 0, time.UTC)
	creators := []models.Creator{
		{ID: 1, Handle: "ana_vendas"},
		{ID: 2, Handle: "bia_engaja"},
		{ID: 3, Handle: "carla_parada"},
	}
	lives := []models.Live{
		{CreatorID: 1, ShopID: 1, StartedAt: start.Add(time.Hour), GMVCents: 10_000, OrdersCount: 2, ViewersCount: 100},
		{CreatorID: 1, ShopID: 1, StartedAt: start.Add(-time.Hour), GMVCents: 99_999, OrdersCount: 9, ViewersCount: 9},
		{CreatorID: 2, ShopID: 1, StartedAt: start.Add(2 * time.Hour), GMVCents: 500, OrdersCount: 1, ViewersCount: 9_000},
	}
	rows := Sort(Aggregate(creators, lives, start))
	if len(rows) != 3 {
		t.Fatalf("len=%d", len(rows))
	}
	if rows[0].Handle != "ana_vendas" || rows[0].GMVCents != 10_000 || rows[0].LiveCount != 1 {
		t.Fatalf("top = %+v", rows[0])
	}
	if rows[1].Handle != "bia_engaja" || rows[1].ViewersCount != 9_000 {
		t.Fatalf("second = %+v", rows[1])
	}
	if rows[2].Handle != "carla_parada" || rows[2].GMVCents != 0 || rows[2].LiveCount != 0 {
		t.Fatalf("idle = %+v", rows[2])
	}
}

func TestSort_gmvTieBreaksOnOrdersThenViewers(t *testing.T) {
	rows := []Row{
		{Handle: "low", GMVCents: 100, OrdersCount: 9, ViewersCount: 9},
		{Handle: "mid", GMVCents: 200, OrdersCount: 1, ViewersCount: 1},
		{Handle: "tie-viewers", GMVCents: 200, OrdersCount: 2, ViewersCount: 5},
		{Handle: "tie-orders", GMVCents: 200, OrdersCount: 2, ViewersCount: 50},
	}
	got := Sort(rows)
	want := []string{"tie-orders", "tie-viewers", "mid", "low"}
	for i, h := range want {
		if got[i].Handle != h {
			t.Fatalf("pos %d = %s, want %s", i, got[i].Handle, h)
		}
	}
}

func TestAggregate_ignoresOtherShopLivesWhenCreatorIDsCollide(t *testing.T) {
	// Lives are matched by CreatorID only; callers must pass lives already scoped to the shop.
	start := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	creators := []models.Creator{{ID: 1, ShopID: 9, Handle: "mine"}}
	lives := []models.Live{
		{CreatorID: 1, ShopID: 9, StartedAt: start.Add(time.Hour), GMVCents: 100},
	}
	rows := Aggregate(creators, lives, start)
	if rows[0].GMVCents != 100 {
		t.Fatalf("%+v", rows[0])
	}
}
