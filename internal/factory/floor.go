package factory

import (
	"context"
	"time"
)

type Lot struct {
	ExternalID string
	SKUCode    string
	Pieces     int
	FinishedAt time.Time
}

type Floor interface {
	ListLots(ctx context.Context) ([]Lot, error)
}

type Sandbox struct {
	Now func() time.Time
}

func (s Sandbox) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now().UTC()
}

func (s Sandbox) ListLots(ctx context.Context) ([]Lot, error) {
	_ = ctx
	now := s.now()
	return []Lot{
		{ExternalID: "sewn-midi-1", SKUCode: "MIDI", Pieces: 18, FinishedAt: now.Add(-3 * time.Hour)},
		{ExternalID: "sewn-linho-1", SKUCode: "LINHO", Pieces: 8, FinishedAt: now.Add(-4 * time.Hour)},
		{ExternalID: "sewn-over-1", SKUCode: "OVER", Pieces: 40, FinishedAt: now.Add(-1 * time.Hour)},
	}, nil
}
