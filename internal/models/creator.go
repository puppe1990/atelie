package models

type Creator struct {
	ID              int64
	ShopID          int64
	TikTokCreatorID string
	Handle          string
	DisplayName     string
	AvatarURL       string
}
