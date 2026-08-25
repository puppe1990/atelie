package models

import "time"

type AffiliateOrder struct {
	ID              int64     `json:"id"`
	ShopID          int64     `json:"shopId"`
	TikTokOrderID   string    `json:"tiktokOrderId"`
	TikTokCreatorID string    `json:"tiktokCreatorId"`
	Handle          string    `json:"handle"`
	ProductID       string    `json:"productId"`
	ProductName     string    `json:"productName"`
	Channel         string    `json:"channel"`
	LiveID          string    `json:"liveId"`
	Title           string    `json:"title"`
	Status          string    `json:"status"`
	CreatedAt       time.Time `json:"createdAt"`
	GMVCents        int64     `json:"gmvCents"`
}
