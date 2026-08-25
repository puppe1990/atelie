package finance

import (
	"testing"

	"github.com/puppe1990/atelie/internal/models"
)

func TestClosingBalance(t *testing.T) {
	entries := []models.CashEntry{
		{Kind: "inflow", AmountCents: 50000},
		{Kind: "outflow", AmountCents: 20000},
		{Kind: "outflow", AmountCents: 5000},
	}
	if got := ClosingBalance(100000, entries); got != 125000 {
		t.Fatalf("got %d, want 125000", got)
	}
}

func TestClosingBalance_ignoresUnknownKind(t *testing.T) {
	entries := []models.CashEntry{{Kind: "ajuste", AmountCents: 999}}
	if got := ClosingBalance(10, entries); got != 10 {
		t.Fatalf("got %d", got)
	}
}
