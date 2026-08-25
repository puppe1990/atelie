package finance

import (
	"testing"

	"github.com/puppe1990/atelie/internal/models"
)

func TestBuildDRE(t *testing.T) {
	sales := []models.SKUSale{
		{GMVCents: 400000, CostCents: 140000},
		{GMVCents: 250000, CostCents: 90000},
		{GMVCents: 150000, CostCents: 50000},
	}
	got := BuildDRE(sales, 40000, 250000)
	if got.RevenueCents != 800000 {
		t.Fatalf("revenue %d", got.RevenueCents)
	}
	if got.COGSCents != 280000 {
		t.Fatalf("cogs %d", got.COGSCents)
	}
	if got.GrossProfitCents != 520000 {
		t.Fatalf("gross %d", got.GrossProfitCents)
	}
	if got.VariableCents != 40000 {
		t.Fatalf("variable %d", got.VariableCents)
	}
	if got.ContributionCents != 480000 {
		t.Fatalf("contribution %d", got.ContributionCents)
	}
	if got.FixedCents != 250000 {
		t.Fatalf("fixed %d", got.FixedCents)
	}
	if got.ResultCents != 230000 {
		t.Fatalf("result %d", got.ResultCents)
	}
}
