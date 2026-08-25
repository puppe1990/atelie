package shopee

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestOfficial_parsesGetOrderDetailEnvelope(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/api/v2/order/get_order_list":
			_, _ = w.Write([]byte(`{"error":"","response":{"order_list":[{"order_sn":"260825MIDI0001"}]}}`))
		case "/api/v2/order/get_order_detail":
			_, _ = w.Write([]byte(`{"error":"","response":{"order_list":[{"order_sn":"260825MIDI0001","order_status":"COMPLETED","create_time":1756100000,"item_list":[{"item_sku":"MIDI","item_name":"Vestido Midi","model_quantity_purchased":2,"model_discounted_price":129}]}]}}`))
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	api := Official{Client: NewClient(Config{PartnerID: 1, PartnerKey: "k", APIBase: srv.URL})}
	api.Client.Now = func() time.Time { return time.Unix(1600000000, 0) }
	orders, err := api.GetOrderDetails(context.Background(), ShopAuth{ShopID: 9, AccessToken: "tok", Connected: true}, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(orders) != 1 || orders[0].ItemSKU != "MIDI" || orders[0].ModelQuantityPurchased != 2 {
		t.Fatalf("%+v", orders)
	}
}
