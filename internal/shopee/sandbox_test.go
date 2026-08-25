package shopee

import (
	"context"
	"testing"
	"time"
)

func TestSandbox_ordersUseOpenAPIItemSKU(t *testing.T) {
	s := Sandbox{Now: func() time.Time { return time.Date(2026, 8, 25, 15, 0, 0, 0, time.UTC) }}
	orders, err := s.GetOrderDetails(context.Background(), ShopAuth{}, 0, 0)
	if err != nil || len(orders) < 2 {
		t.Fatalf("orders=%v err=%v", orders, err)
	}
	if orders[0].OrderSN == "" || orders[0].ItemSKU != "MIDI" || orders[0].ModelDiscountedPrice != 129 {
		t.Fatalf("%+v", orders[0])
	}
}

func TestSandbox_cpcDailyUsesExpenseAndDirectGMV(t *testing.T) {
	s := Sandbox{Now: func() time.Time { return time.Date(2026, 8, 25, 15, 0, 0, 0, time.UTC) }}
	rows, err := s.GetCPCDailyPerformance(context.Background(), ShopAuth{}, "2026-08-18", "2026-08-25")
	if err != nil || len(rows) != 1 {
		t.Fatalf("%v err=%v", rows, err)
	}
	if rows[0].Expense != 150 || rows[0].DirectGMV != 300 {
		t.Fatalf("%+v", rows[0])
	}
}
