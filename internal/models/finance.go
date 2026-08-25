package models

import "time"

type CashEntry struct {
	ID          int64     `json:"id"`
	ShopID      int64     `json:"shopId"`
	Kind        string    `json:"kind"`
	Category    string    `json:"category"`
	AmountCents int64     `json:"amountCents"`
	HappenedAt  time.Time `json:"happenedAt"`
	Note        string    `json:"note"`
	Source      string    `json:"source"`
}

type MonthBook struct {
	ShopID              int64  `json:"shopId"`
	YearMonth           string `json:"yearMonth"`
	FixedRentCents      int64  `json:"fixedRentCents"`
	FixedProlaboreCents int64  `json:"fixedProlaboreCents"`
	FixedToolsCents     int64  `json:"fixedToolsCents"`
	WorkSecondsPerDay   int    `json:"workSecondsPerDay"`
}

func (b MonthBook) FixedCents() int64 {
	return b.FixedRentCents + b.FixedProlaboreCents + b.FixedToolsCents
}
