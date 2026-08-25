package models

import "time"

type StoreStory struct {
	ShopID          int64  `json:"shopId"`
	ShopDescription string `json:"shopDescription"`
	Demonstrate     string `json:"demonstrate"`
}

type ContentBrief struct {
	ID        int64     `json:"id"`
	ShopID    int64     `json:"shopId"`
	SKUID     int64     `json:"skuId"`
	Channel   string    `json:"channel"`
	Hook      string    `json:"hook"`
	Body      string    `json:"body"`
	CTA       string    `json:"cta"`
	CreatedAt time.Time `json:"createdAt"`
}
