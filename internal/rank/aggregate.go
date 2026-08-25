package rank

import (
	"sort"
	"time"

	"github.com/puppe1990/atelie/internal/models"
)

type Row struct {
	CreatorID    int64      `json:"creatorId"`
	Handle       string     `json:"handle"`
	DisplayName  string     `json:"displayName"`
	AvatarURL    string     `json:"avatarUrl"`
	LiveCount    int        `json:"liveCount"`
	GMVCents     int64      `json:"gmvCents"`
	OrdersCount  int64      `json:"ordersCount"`
	ViewersCount int64      `json:"viewersCount"`
	LastLiveAt   *time.Time `json:"lastLiveAt"`
}

func Aggregate(creators []models.Creator, lives []models.Live, start time.Time) []Row {
	byID := make(map[int64]*Row, len(creators))
	out := make([]Row, 0, len(creators))
	for _, c := range creators {
		row := Row{
			CreatorID:   c.ID,
			Handle:      c.Handle,
			DisplayName: c.DisplayName,
			AvatarURL:   c.AvatarURL,
		}
		out = append(out, row)
		byID[c.ID] = &out[len(out)-1]
	}
	for _, live := range lives {
		row, ok := byID[live.CreatorID]
		if !ok {
			continue
		}
		if live.StartedAt.Before(start) {
			continue
		}
		row.LiveCount++
		row.GMVCents += live.GMVCents
		row.OrdersCount += live.OrdersCount
		row.ViewersCount += live.ViewersCount
		if row.LastLiveAt == nil || live.StartedAt.After(*row.LastLiveAt) {
			t := live.StartedAt
			row.LastLiveAt = &t
		}
	}
	return out
}

func Sort(rows []Row) []Row {
	sort.SliceStable(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if a.GMVCents != b.GMVCents {
			return a.GMVCents > b.GMVCents
		}
		if a.OrdersCount != b.OrdersCount {
			return a.OrdersCount > b.OrdersCount
		}
		return a.ViewersCount > b.ViewersCount
	})
	return rows
}
