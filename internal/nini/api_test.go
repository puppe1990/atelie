package nini

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestSandbox_ordersUseSellerSKU(t *testing.T) {
	orders, err := Sandbox{}.SearchOrders(context.Background(), Auth{})
	if err != nil || len(orders) != 2 {
		t.Fatalf("%v err=%v", orders, err)
	}
	if orders[0].OrderItems[0].Item.SellerSKU != "MIDI" {
		t.Fatalf("%+v", orders[0])
	}
}

func TestOfficial_parsesOrdersSearch(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/orders/search" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte(`{"results":[{"id":1,"date_created":"2026-08-24T12:00:00Z","status":"paid","order_items":[{"quantity":1,"unit_price":89,"item":{"seller_sku":"OVER","title":"Camisa"}}]}]}`))
	}))
	t.Cleanup(srv.Close)
	api := Official{Config: Config{APIBase: srv.URL}, HTTP: srv.Client()}
	orders, err := api.SearchOrders(context.Background(), Auth{UserID: "u", AccessToken: "t", Connected: true})
	if err != nil || len(orders) != 1 || orders[0].OrderItems[0].Item.SellerSKU != "OVER" {
		t.Fatalf("%v err=%v", orders, err)
	}
}
