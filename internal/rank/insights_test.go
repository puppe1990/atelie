package rank

import (
	"testing"
	"time"

	"github.com/puppe1990/atelie/internal/models"
)

func TestChannelMix_andProductRank(t *testing.T) {
	start := time.Date(2026, 8, 10, 0, 0, 0, 0, time.UTC)
	orders := []models.AffiliateOrder{
		{Handle: "ana_vendas", ProductID: "serum", ProductName: "Sérum", Channel: "LIVE", GMVCents: 10000, CreatedAt: start.Add(time.Hour)},
		{Handle: "ana_vendas", ProductID: "serum", ProductName: "Sérum", Channel: "LIVE", GMVCents: 5000, CreatedAt: start.Add(2 * time.Hour)},
		{Handle: "bia_engaja", ProductID: "lip", ProductName: "Lip", Channel: "VIDEO", GMVCents: 3000, CreatedAt: start.Add(3 * time.Hour)},
		{Handle: "old", ProductID: "x", ProductName: "X", Channel: "LIVE", GMVCents: 99999, CreatedAt: start.Add(-time.Hour)},
	}
	mix := ChannelMix(orders, start)
	if len(mix) != 2 || mix[0].Channel != "LIVE" || mix[0].GMVCents != 15000 || mix[0].OrderCount != 2 {
		t.Fatalf("mix=%+v", mix)
	}
	prods := ProductRank(orders, start)
	if len(prods) != 2 || prods[0].Name != "Sérum" || prods[0].TopHandle != "ana_vendas" {
		t.Fatalf("prods=%+v", prods)
	}
}
