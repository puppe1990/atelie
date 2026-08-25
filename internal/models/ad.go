package models

import "time"

type Ad struct {
	ID         int64     `json:"id"`
	ShopID     int64     `json:"shopId"`
	Channel    string    `json:"channel"`
	Name       string    `json:"name"`
	SpendCents int64     `json:"spendCents"`
	GMVCents   int64     `json:"gmvCents"`
	StartedAt  time.Time `json:"startedAt"`
}
