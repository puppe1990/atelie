package models

import "time"

type SKU struct {
	ID              int64     `json:"id"`
	ShopID          int64     `json:"shopId"`
	Code            string    `json:"code"`
	Name            string    `json:"name"`
	Story           string    `json:"story"`
	CostCents       int64     `json:"costCents"`
	PriceCents      int64     `json:"priceCents"`
	SecondsPerPiece int       `json:"secondsPerPiece"`
	CreatedAt       time.Time `json:"createdAt"`
}

type SKUSale struct {
	ID         int64     `json:"id"`
	ShopID     int64     `json:"shopId"`
	SKUID      int64     `json:"skuId"`
	ExternalID string    `json:"externalId"`
	Units      int       `json:"units"`
	Channel    string    `json:"channel"`
	SoldAt     time.Time `json:"soldAt"`
	GMVCents   int64     `json:"gmvCents"`
	CostCents  int64     `json:"costCents"`
}
