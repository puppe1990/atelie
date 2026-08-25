package finance

import "github.com/puppe1990/atelie/internal/models"

func ClosingBalance(openingCents int64, entries []models.CashEntry) int64 {
	bal := openingCents
	for _, e := range entries {
		switch e.Kind {
		case "inflow":
			bal += e.AmountCents
		case "outflow":
			bal -= e.AmountCents
		}
	}
	return bal
}
