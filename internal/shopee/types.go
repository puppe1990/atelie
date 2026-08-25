package shopee

import "context"

// ShopAuth is the seller shop authorized on Open Platform.
type ShopAuth struct {
	ShopID      int64
	AccessToken string
	Connected   bool
}

// Order is v2.order.get_order_detail item_list row, plus order_sn.
type Order struct {
	OrderSN                string  `json:"order_sn"`
	OrderStatus            string  `json:"order_status"`
	ItemSKU                string  `json:"item_sku"`
	ItemName               string  `json:"item_name"`
	ModelQuantityPurchased int     `json:"model_quantity_purchased"`
	ModelDiscountedPrice   float64 `json:"model_discounted_price"`
	CreateTime             int64   `json:"create_time"`
}

// CPCDaily is v2.ads.get_all_cpc_ads_daily_performance row.
type CPCDaily struct {
	Date       string  `json:"date"`
	Impression int64   `json:"impression"`
	Clicks     int64   `json:"clicks"`
	Expense    float64 `json:"expense"`
	DirectGMV  float64 `json:"direct_gmv"`
	DirectROAS float64 `json:"direct_roas"`
}

type API interface {
	GetOrderDetails(ctx context.Context, auth ShopAuth, createTimeFrom, createTimeTo int64) ([]Order, error)
	GetCPCDailyPerformance(ctx context.Context, auth ShopAuth, startDate, endDate string) ([]CPCDaily, error)
}
