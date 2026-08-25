package rank

import (
	"sort"
	"strings"
	"time"

	"github.com/puppe1990/atelie/internal/models"
)

type RiskShareResult struct {
	TotalGMVCents     int64          `json:"totalGmvCents"`
	TopHandle         string         `json:"topHandle"`
	Top1GMVCents      int64          `json:"top1GmvCents"`
	Top1ShareBps      int            `json:"top1ShareBps"`
	Top3ShareBps      int            `json:"top3ShareBps"`
	CancelledGMVCents int64          `json:"cancelledGmvCents"`
	CancelledCount    int            `json:"cancelledCount"`
	Creators          []CreatorShare `json:"creators"`
}

type CreatorShare struct {
	Handle     string `json:"handle"`
	OrderCount int    `json:"orderCount"`
	GMVCents   int64  `json:"gmvCents"`
	ShareBps   int    `json:"shareBps"`
	AOVCents   int64  `json:"aovCents"`
}

type HourRow struct {
	Hour       int   `json:"hour"`
	OrderCount int   `json:"orderCount"`
	GMVCents   int64 `json:"gmvCents"`
}

type LiveSessionRow struct {
	LiveID     string    `json:"liveId"`
	Title      string    `json:"title"`
	Handle     string    `json:"handle"`
	OrderCount int       `json:"orderCount"`
	GMVCents   int64     `json:"gmvCents"`
	StartedAt  time.Time `json:"startedAt"`
}

type PairRow struct {
	Handle      string `json:"handle"`
	ProductID   string `json:"productId"`
	ProductName string `json:"productName"`
	OrderCount  int    `json:"orderCount"`
	GMVCents    int64  `json:"gmvCents"`
}

func countsTowardGMV(status string) bool {
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case "CANCELLED", "CANCELED", "REFUNDED", "RETURNED":
		return false
	default:
		return true
	}
}

func shareBps(part, total int64) int {
	if total <= 0 {
		return 0
	}
	return int(part * 10000 / total)
}

func RiskShare(orders []models.AffiliateOrder, start time.Time) RiskShareResult {
	type agg struct {
		orders int
		gmv    int64
	}
	by := map[string]*agg{}
	var out RiskShareResult
	for _, o := range orders {
		if !inPeriod(o.CreatedAt, start) {
			continue
		}
		if !countsTowardGMV(o.Status) {
			out.CancelledGMVCents += o.GMVCents
			out.CancelledCount++
			continue
		}
		handle := o.Handle
		if handle == "" {
			handle = o.TikTokCreatorID
		}
		if handle == "" {
			continue
		}
		a, ok := by[handle]
		if !ok {
			a = &agg{}
			by[handle] = a
		}
		a.orders++
		a.gmv += o.GMVCents
		out.TotalGMVCents += o.GMVCents
	}
	out.Creators = make([]CreatorShare, 0, len(by))
	for handle, a := range by {
		row := CreatorShare{
			Handle: handle, OrderCount: a.orders, GMVCents: a.gmv,
			ShareBps: shareBps(a.gmv, out.TotalGMVCents),
		}
		if a.orders > 0 {
			row.AOVCents = a.gmv / int64(a.orders)
		}
		out.Creators = append(out.Creators, row)
	}
	sort.Slice(out.Creators, func(i, j int) bool { return out.Creators[i].GMVCents > out.Creators[j].GMVCents })
	if len(out.Creators) > 0 {
		out.TopHandle = out.Creators[0].Handle
		out.Top1GMVCents = out.Creators[0].GMVCents
		out.Top1ShareBps = out.Creators[0].ShareBps
	}
	var top3 int64
	for i, c := range out.Creators {
		if i == 3 {
			break
		}
		top3 += c.GMVCents
	}
	out.Top3ShareBps = shareBps(top3, out.TotalGMVCents)
	return out
}

func HourHeatmap(orders []models.AffiliateOrder, start time.Time, loc *time.Location) []HourRow {
	if loc == nil {
		loc = time.UTC
	}
	hours := make([]HourRow, 24)
	for i := range hours {
		hours[i].Hour = i
	}
	for _, o := range orders {
		if !inPeriod(o.CreatedAt, start) || !countsTowardGMV(o.Status) {
			continue
		}
		h := o.CreatedAt.In(loc).Hour()
		hours[h].OrderCount++
		hours[h].GMVCents += o.GMVCents
	}
	return hours
}

func LiveSessions(orders []models.AffiliateOrder, start time.Time) []LiveSessionRow {
	type agg struct {
		title   string
		handle  string
		orders  int
		gmv     int64
		started time.Time
	}
	by := map[string]*agg{}
	for _, o := range orders {
		if !inPeriod(o.CreatedAt, start) || o.LiveID == "" || !countsTowardGMV(o.Status) {
			continue
		}
		ch := strings.ToUpper(o.Channel)
		if ch != "" && ch != "LIVE" {
			continue
		}
		a, ok := by[o.LiveID]
		if !ok {
			a = &agg{title: o.Title, handle: o.Handle, started: o.CreatedAt}
			by[o.LiveID] = a
		}
		a.orders++
		a.gmv += o.GMVCents
		if o.CreatedAt.Before(a.started) {
			a.started = o.CreatedAt
		}
		if a.title == "" {
			a.title = o.Title
		}
		if a.handle == "" {
			a.handle = o.Handle
		}
	}
	out := make([]LiveSessionRow, 0, len(by))
	for id, a := range by {
		title := a.title
		if title == "" {
			title = "Live"
		}
		out = append(out, LiveSessionRow{
			LiveID: id, Title: title, Handle: a.handle,
			OrderCount: a.orders, GMVCents: a.gmv, StartedAt: a.started,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].GMVCents > out[j].GMVCents })
	return out
}

func ProductPairs(orders []models.AffiliateOrder, start time.Time) []PairRow {
	type agg struct {
		name   string
		orders int
		gmv    int64
	}
	by := map[string]*agg{}
	for _, o := range orders {
		if !inPeriod(o.CreatedAt, start) || !countsTowardGMV(o.Status) {
			continue
		}
		handle := o.Handle
		if handle == "" {
			continue
		}
		pid := o.ProductID
		if pid == "" {
			pid = o.ProductName
		}
		if pid == "" {
			continue
		}
		key := handle + "\x00" + pid
		a, ok := by[key]
		if !ok {
			name := o.ProductName
			if name == "" {
				name = pid
			}
			a = &agg{name: name}
			by[key] = a
		}
		a.orders++
		a.gmv += o.GMVCents
	}
	out := make([]PairRow, 0, len(by))
	for key, a := range by {
		handle, pid, _ := strings.Cut(key, "\x00")
		out = append(out, PairRow{
			Handle: handle, ProductID: pid, ProductName: a.name,
			OrderCount: a.orders, GMVCents: a.gmv,
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].GMVCents > out[j].GMVCents })
	return out
}
