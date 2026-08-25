package models

import "time"

type SewnLot struct {
	ID         int64     `json:"id"`
	ShopID     int64     `json:"shopId"`
	SKUID      int64     `json:"skuId"`
	ExternalID string    `json:"externalId"`
	Pieces     int       `json:"pieces"`
	FinishedAt time.Time `json:"finishedAt"`
}

type ContentPost struct {
	ID          int64     `json:"id"`
	ShopID      int64     `json:"shopId"`
	SKUID       int64     `json:"skuId"`
	BriefID     int64     `json:"briefId"`
	Channel     string    `json:"channel"`
	ExternalID  string    `json:"externalId"`
	Permalink   string    `json:"permalink"`
	Hook        string    `json:"hook"`
	PublishedAt time.Time `json:"publishedAt"`
}
