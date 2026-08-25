package shopee

import (
	"context"
	"time"
)

type Sandbox struct {
	Now func() time.Time
}

func (s Sandbox) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now().UTC()
}

func (s Sandbox) GetOrderDetails(ctx context.Context, auth ShopAuth, createTimeFrom, createTimeTo int64) ([]Order, error) {
	_ = ctx
	_ = auth
	now := s.now().Unix()
	all := []Order{
		{OrderSN: "260825MIDI0001", OrderStatus: "COMPLETED", ItemSKU: "MIDI", ItemName: "Vestido Midi", ModelQuantityPurchased: 10, ModelDiscountedPrice: 129, CreateTime: now - 7200},
		{OrderSN: "260825LINHO0001", OrderStatus: "COMPLETED", ItemSKU: "LINHO", ItemName: "Conjunto Linho", ModelQuantityPurchased: 5, ModelDiscountedPrice: 189, CreateTime: now - 93600},
	}
	out := make([]Order, 0, len(all))
	for _, o := range all {
		if createTimeFrom != 0 && o.CreateTime < createTimeFrom {
			continue
		}
		if createTimeTo != 0 && o.CreateTime > createTimeTo {
			continue
		}
		out = append(out, o)
	}
	return out, nil
}

func (s Sandbox) GetCPCDailyPerformance(ctx context.Context, auth ShopAuth, startDate, endDate string) ([]CPCDaily, error) {
	_ = ctx
	_ = auth
	_ = startDate
	_ = endDate
	day := s.now().UTC().Add(-24 * time.Hour).Format("2006-01-02")
	return []CPCDaily{{
		Date: day, Impression: 12000, Clicks: 340, Expense: 150, DirectGMV: 300, DirectROAS: 2,
	}}, nil
}
