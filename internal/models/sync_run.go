package models

import "time"

type SyncRun struct {
	ID               int64
	ShopID           int64
	Status           string
	CreatorsUpserted int
	LivesUpserted    int
	ErrorMessage     string
	StartedAt        time.Time
	FinishedAt       *time.Time
}
