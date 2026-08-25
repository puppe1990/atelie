package models

import "time"

type Live struct {
	ID            int64
	ShopID        int64
	CreatorID     int64
	TikTokLiveID  string
	Title         string
	StartedAt     time.Time
	EndedAt       *time.Time
	GMVCents      int64
	OrdersCount   int64
	ViewersCount  int64
	LikesCount    int64
	CommentsCount int64
}
