package shopee

import (
	"context"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
)

type Official struct {
	Client *Client
}

func NewOfficial(cfg Config) Official {
	return Official{Client: NewClient(cfg)}
}

func (o Official) GetOrderDetails(ctx context.Context, auth ShopAuth, createTimeFrom, createTimeTo int64) ([]Order, error) {
	if o.Client == nil {
		return nil, fmt.Errorf("shopee official client is nil")
	}
	q := url.Values{}
	q.Set("time_range_field", "create_time")
	q.Set("time_from", strconv.FormatInt(createTimeFrom, 10))
	q.Set("time_to", strconv.FormatInt(createTimeTo, 10))
	q.Set("page_size", "50")
	var list struct {
		OrderList []struct {
			OrderSN string `json:"order_sn"`
		} `json:"order_list"`
	}
	if err := o.Client.do(ctx, http.MethodGet, "/api/v2/order/get_order_list", q, auth, &list); err != nil {
		return nil, err
	}
	if len(list.OrderList) == 0 {
		return nil, nil
	}
	sns := make([]string, 0, len(list.OrderList))
	for _, row := range list.OrderList {
		sns = append(sns, row.OrderSN)
	}
	detailQ := url.Values{}
	detailQ.Set("order_sn_list", joinComma(sns))
	detailQ.Set("response_optional_fields", "item_list")
	var detail struct {
		OrderList []struct {
			OrderSN     string `json:"order_sn"`
			OrderStatus string `json:"order_status"`
			CreateTime  int64  `json:"create_time"`
			ItemList    []struct {
				ItemSKU                string  `json:"item_sku"`
				ItemName               string  `json:"item_name"`
				ModelQuantityPurchased int     `json:"model_quantity_purchased"`
				ModelDiscountedPrice   float64 `json:"model_discounted_price"`
			} `json:"item_list"`
		} `json:"order_list"`
	}
	if err := o.Client.do(ctx, http.MethodGet, "/api/v2/order/get_order_detail", detailQ, auth, &detail); err != nil {
		return nil, err
	}
	var out []Order
	for _, ord := range detail.OrderList {
		for _, item := range ord.ItemList {
			out = append(out, Order{
				OrderSN: ord.OrderSN, OrderStatus: ord.OrderStatus, CreateTime: ord.CreateTime,
				ItemSKU: item.ItemSKU, ItemName: item.ItemName,
				ModelQuantityPurchased: item.ModelQuantityPurchased,
				ModelDiscountedPrice:   item.ModelDiscountedPrice,
			})
		}
	}
	return out, nil
}

func (o Official) GetCPCDailyPerformance(ctx context.Context, auth ShopAuth, startDate, endDate string) ([]CPCDaily, error) {
	if o.Client == nil {
		return nil, fmt.Errorf("shopee official client is nil")
	}
	q := url.Values{}
	q.Set("start_date", startDate)
	q.Set("end_date", endDate)
	var rows []CPCDaily
	if err := o.Client.do(ctx, http.MethodGet, "/api/v2/ads/get_all_cpc_ads_daily_performance", q, auth, &rows); err != nil {
		return nil, err
	}
	return rows, nil
}

func joinComma(ids []string) string {
	out := ""
	for i, id := range ids {
		if i > 0 {
			out += ","
		}
		out += id
	}
	return out
}

type Router struct {
	Official API
	Sandbox  API
}

func (r Router) GetOrderDetails(ctx context.Context, auth ShopAuth, from, to int64) ([]Order, error) {
	return r.pick(auth).GetOrderDetails(ctx, auth, from, to)
}

func (r Router) GetCPCDailyPerformance(ctx context.Context, auth ShopAuth, start, end string) ([]CPCDaily, error) {
	return r.pick(auth).GetCPCDailyPerformance(ctx, auth, start, end)
}

func (r Router) pick(auth ShopAuth) API {
	if auth.Connected && auth.AccessToken != "" && r.Official != nil {
		return r.Official
	}
	if r.Sandbox != nil {
		return r.Sandbox
	}
	return Sandbox{}
}
