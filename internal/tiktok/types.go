package tiktok

import "time"

type ShopAuth struct {
	ShopID       int64
	TikTokShopID string
	Token        string
	ShopCipher   string
	Connected    bool
}

type Period struct {
	Start time.Time
	End   time.Time
}

type Creator struct {
	TikTokCreatorID string
	Handle          string
	DisplayName     string
	AvatarURL       string
}

type Live struct {
	TikTokLiveID    string
	TikTokCreatorID string
	Title           string
	StartedAt       time.Time
	EndedAt         *time.Time
	GMVCents        int64
	OrdersCount     int64
	ViewersCount    int64
	LikesCount      int64
	CommentsCount   int64
}
