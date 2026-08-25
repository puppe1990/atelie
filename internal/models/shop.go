package models

import "time"

type Shop struct {
	ID            int64
	UserID        int64
	Name          string
	TikTokShopID  string
	Status        string
	Timezone      string
	TokenCipher   string
	LastSyncAt    *time.Time
	LastSyncError string
	CreatedAt     time.Time
}
