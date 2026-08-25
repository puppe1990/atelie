package rank

import (
	"sort"
	"time"

	"github.com/puppe1990/atelie/internal/models"
)

type ChannelRow struct {
	Channel      string `json:"channel"`
	OrderCount   int    `json:"orderCount"`
	GMVCents     int64  `json:"gmvCents"`
	CreatorCount int    `json:"creatorCount"`
}

type ProductRow struct {
	ProductID   string `json:"productId"`
	Name        string `json:"name"`
	OrderCount  int    `json:"orderCount"`
	GMVCents    int64  `json:"gmvCents"`
	TopHandle   string `json:"topHandle"`
	ChannelHint string `json:"channelHint"`
}

func inPeriod(ts, start time.Time) bool {
	if start.IsZero() {
		return true
	}
	return !ts.Before(start)
}

func ChannelMix(orders []models.AffiliateOrder, start time.Time) []ChannelRow {
	type agg struct {
		orders   int
		gmv      int64
		creators map[string]struct{}
	}
	by := map[string]*agg{}
	for _, o := range orders {
		if !inPeriod(o.CreatedAt, start) {
			continue
		}
		ch := o.Channel
		if ch == "" {
			ch = "LIVE"
		}
		a, ok := by[ch]
		if !ok {
			a = &agg{creators: map[string]struct{}{}}
			by[ch] = a
		}
		a.orders++
		a.gmv += o.GMVCents
		if o.Handle != "" {
			a.creators[o.Handle] = struct{}{}
		}
	}
	out := make([]ChannelRow, 0, len(by))
	for ch, a := range by {
		out = append(out, ChannelRow{Channel: ch, OrderCount: a.orders, GMVCents: a.gmv, CreatorCount: len(a.creators)})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].GMVCents > out[j].GMVCents })
	return out
}

func ProductRank(orders []models.AffiliateOrder, start time.Time) []ProductRow {
	type agg struct {
		name     string
		orders   int
		gmv      int64
		byHandle map[string]int64
		byChan   map[string]int
	}
	by := map[string]*agg{}
	for _, o := range orders {
		if !inPeriod(o.CreatedAt, start) {
			continue
		}
		key := o.ProductID
		if key == "" {
			key = o.ProductName
		}
		if key == "" {
			continue
		}
		a, ok := by[key]
		if !ok {
			a = &agg{name: o.ProductName, byHandle: map[string]int64{}, byChan: map[string]int{}}
			if a.name == "" {
				a.name = key
			}
			by[key] = a
		}
		a.orders++
		a.gmv += o.GMVCents
		if o.Handle != "" {
			a.byHandle[o.Handle] += o.GMVCents
		}
		ch := o.Channel
		if ch == "" {
			ch = "LIVE"
		}
		a.byChan[ch]++
	}
	out := make([]ProductRow, 0, len(by))
	for id, a := range by {
		row := ProductRow{ProductID: id, Name: a.name, OrderCount: a.orders, GMVCents: a.gmv}
		var top int64
		for h, g := range a.byHandle {
			if g > top {
				top = g
				row.TopHandle = h
			}
		}
		var n int
		for ch, c := range a.byChan {
			if c > n {
				n = c
				row.ChannelHint = ch
			}
		}
		out = append(out, row)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].GMVCents > out[j].GMVCents })
	return out
}

func OrdersInPeriod(orders []models.AffiliateOrder, start time.Time) []models.AffiliateOrder {
	out := make([]models.AffiliateOrder, 0, len(orders))
	for _, o := range orders {
		if inPeriod(o.CreatedAt, start) {
			out = append(out, o)
		}
	}
	return out
}
