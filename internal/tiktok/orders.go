package tiktok

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"
)

type orderPage struct {
	Orders        []json.RawMessage `json:"orders"`
	NextPageToken string            `json:"next_page_token"`
	TotalCount    int               `json:"total_count"`
}

type affiliateOrder struct {
	OrderID     string
	CreatorID   string
	Handle      string
	DisplayName string
	LiveID      string
	Title       string
	ContentType string
	ProductID   string
	ProductName string
	Status      string
	CreatedAt   time.Time
	GMVCents    int64
}

func parseAffiliateOrders(raws []json.RawMessage) []affiliateOrder {
	out := make([]affiliateOrder, 0, len(raws))
	for _, raw := range raws {
		var m map[string]any
		if err := json.Unmarshal(raw, &m); err != nil {
			continue
		}
		o := affiliateOrder{
			OrderID:     firstString(m, "id", "order_id"),
			CreatorID:   firstString(m, "creator_id", "creator_open_id", "open_id"),
			Handle:      firstString(m, "creator_username", "username"),
			DisplayName: firstString(m, "creator_nickname", "nickname"),
			LiveID:      firstString(m, "live_id", "room_id", "content_id"),
			Title:       firstString(m, "live_title", "content_title", "product_name"),
			ContentType: strings.ToUpper(firstString(m, "content_type", "delivery_source")),
			ProductID:   firstString(m, "product_id", "sku_id"),
			ProductName: firstString(m, "product_name", "sku_name"),
			Status:      firstString(m, "order_status", "status"),
			CreatedAt:   unixOrRFC(m, "create_time", "create_timestamp"),
			GMVCents:    moneyCents(m),
		}
		if product, ok := m["product"].(map[string]any); ok {
			if o.ProductID == "" {
				o.ProductID = firstString(product, "id", "product_id")
			}
			if o.ProductName == "" {
				o.ProductName = firstString(product, "name", "title")
			}
		}
		if creator, ok := m["creator"].(map[string]any); ok {
			if o.CreatorID == "" {
				o.CreatorID = firstString(creator, "id", "open_id", "creator_id")
			}
			if o.Handle == "" {
				o.Handle = firstString(creator, "username", "handle")
			}
			if o.DisplayName == "" {
				o.DisplayName = firstString(creator, "nickname", "name")
			}
		}
		if o.Handle == "" {
			o.Handle = o.CreatorID
		}
		if o.CreatorID == "" {
			o.CreatorID = o.Handle
		}
		if o.CreatorID == "" {
			continue
		}
		out = append(out, o)
	}
	return out
}

func ordersToCatalog(orders []affiliateOrder) ([]Creator, []Live) {
	creatorsByID := map[string]Creator{}
	livesByID := map[string]*Live{}
	for _, o := range orders {
		if _, ok := creatorsByID[o.CreatorID]; !ok {
			creatorsByID[o.CreatorID] = Creator{
				TikTokCreatorID: o.CreatorID,
				Handle:          o.Handle,
				DisplayName:     o.DisplayName,
			}
		}
		if !isLiveContent(o.ContentType) && o.LiveID == "" {
			o.LiveID = "orders-" + o.CreatorID
			if o.Title == "" {
				o.Title = "Pedidos afiliados"
			}
		}
		if o.LiveID == "" {
			o.LiveID = "live-" + o.CreatorID
		}
		if o.Title == "" {
			o.Title = "Live"
		}
		live, ok := livesByID[o.LiveID]
		if !ok {
			started := o.CreatedAt
			livesByID[o.LiveID] = &Live{
				TikTokLiveID:    o.LiveID,
				TikTokCreatorID: o.CreatorID,
				Title:           o.Title,
				StartedAt:       started,
				GMVCents:        o.GMVCents,
				OrdersCount:     1,
			}
			continue
		}
		live.GMVCents += o.GMVCents
		live.OrdersCount++
		if !o.CreatedAt.IsZero() && o.CreatedAt.Before(live.StartedAt) {
			live.StartedAt = o.CreatedAt
		}
	}
	creators := make([]Creator, 0, len(creatorsByID))
	for _, c := range creatorsByID {
		creators = append(creators, c)
	}
	lives := make([]Live, 0, len(livesByID))
	for _, l := range livesByID {
		lives = append(lives, *l)
	}
	return creators, lives
}

func affiliateToOrders(in []affiliateOrder) []Order {
	out := make([]Order, 0, len(in))
	for i, o := range in {
		id := o.OrderID
		if id == "" {
			id = o.CreatorID + "-" + o.LiveID + "-" + strconv.Itoa(i)
		}
		ch := normalizeChannel(o.ContentType)
		name := o.ProductName
		if name == "" {
			name = o.Title
		}
		if name == "" {
			name = "Produto"
		}
		out = append(out, Order{
			TikTokOrderID:   id,
			TikTokCreatorID: o.CreatorID,
			Handle:          o.Handle,
			ProductID:       o.ProductID,
			ProductName:     name,
			Channel:         ch,
			LiveID:          o.LiveID,
			Title:           o.Title,
			Status:          o.Status,
			CreatedAt:       o.CreatedAt,
			GMVCents:        o.GMVCents,
		})
	}
	return out
}

func normalizeChannel(t string) string {
	u := strings.ToUpper(t)
	switch {
	case isLiveContent(u):
		return "LIVE"
	case strings.Contains(u, "SHOW") || strings.Contains(u, "CARD") || strings.Contains(u, "VITRINE"):
		return "SHOWCASE"
	case u == "":
		return "LIVE"
	default:
		return "VIDEO"
	}
}

func isLiveContent(t string) bool {
	t = strings.ToUpper(t)
	return t == "LIVE" || t == "LIVESTREAM" || t == "LIVE_STREAM" || strings.Contains(t, "LIVE")
}

func firstString(m map[string]any, keys ...string) string {
	for _, k := range keys {
		if v, ok := m[k]; ok {
			switch t := v.(type) {
			case string:
				if t != "" {
					return t
				}
			case float64:
				return strconv.FormatInt(int64(t), 10)
			case json.Number:
				return t.String()
			}
		}
	}
	return ""
}

func unixOrRFC(m map[string]any, keys ...string) time.Time {
	for _, k := range keys {
		v, ok := m[k]
		if !ok {
			continue
		}
		switch t := v.(type) {
		case float64:
			if t > 1e12 {
				return time.UnixMilli(int64(t)).UTC()
			}
			if t > 0 {
				return time.Unix(int64(t), 0).UTC()
			}
		case string:
			if n, err := strconv.ParseInt(t, 10, 64); err == nil && n > 0 {
				if n > 1e12 {
					return time.UnixMilli(n).UTC()
				}
				return time.Unix(n, 0).UTC()
			}
			if tm, err := time.Parse(time.RFC3339, t); err == nil {
				return tm.UTC()
			}
		}
	}
	return time.Time{}
}

func moneyCents(m map[string]any) int64 {
	if n := numberCents(m["commission_base"]); n > 0 {
		return n
	}
	if n := numberCents(m["estimated_commission_base"]); n > 0 {
		return n
	}
	if pay, ok := m["payment"].(map[string]any); ok {
		if n := numberCents(pay["total_amount"]); n > 0 {
			return n
		}
		if n := numberCents(pay["original_total_product_price"]); n > 0 {
			return n
		}
	}
	if n := numberCents(m["total_amount"]); n > 0 {
		return n
	}
	return 0
}

func numberCents(v any) int64 {
	switch t := v.(type) {
	case float64:
		if t > 1000 {
			return int64(t)
		}
		return int64(t * 100)
	case string:
		if f, err := strconv.ParseFloat(t, 64); err == nil {
			if f > 1000 {
				return int64(f)
			}
			return int64(f * 100)
		}
	case map[string]any:
		if n := numberCents(t["amount"]); n > 0 {
			return n
		}
		if n := numberCents(t["value"]); n > 0 {
			return n
		}
	}
	return 0
}
