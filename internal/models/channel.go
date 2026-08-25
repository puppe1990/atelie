package models

type ChannelAccount struct {
	ID           int64  `json:"id"`
	ShopID       int64  `json:"shopId"`
	Channel      string `json:"channel"`
	Status       string `json:"status"`
	AccessToken  string `json:"-"`
	RefreshToken string `json:"-"`
	ExternalID   string `json:"externalId"`
	LastError    string `json:"lastError"`
}
