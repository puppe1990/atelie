package tiktok

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestClient_GetAuthorizedShops_signedAndDecoded(t *testing.T) {
	var sawToken, sawSign, sawKey bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/authorization/202309/shops" {
			http.NotFound(w, r)
			return
		}
		sawToken = r.Header.Get("x-tts-access-token") == "tok-1"
		sawSign = r.URL.Query().Get("sign") != ""
		sawKey = r.URL.Query().Get("app_key") == "app-1"
		_ = json.NewEncoder(w).Encode(map[string]any{
			"code": 0,
			"data": map[string]any{
				"shops": []map[string]any{{
					"id": "91", "cipher": "CIPH", "code": "BR123", "name": "Loja Real", "region": "BR",
				}},
			},
		})
	}))
	t.Cleanup(srv.Close)
	c := NewClient(Config{AppKey: "app-1", AppSecret: "sec-1", APIBase: srv.URL})
	c.Now = func() time.Time { return time.Unix(1710000000, 0) }
	shops, err := c.GetAuthorizedShops(context.Background(), "tok-1")
	if err != nil {
		t.Fatal(err)
	}
	if !sawToken || !sawSign || !sawKey {
		t.Fatalf("headers/query missing token=%v sign=%v key=%v", sawToken, sawSign, sawKey)
	}
	if len(shops) != 1 || shops[0].Cipher != "CIPH" || shops[0].Name != "Loja Real" {
		t.Fatalf("%+v", shops)
	}
}

func TestClient_GetAuthorizedShops_errorCode(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]any{"code": 36004004, "message": "signature is invalid"})
	}))
	t.Cleanup(srv.Close)
	c := NewClient(Config{AppKey: "a", AppSecret: "b", APIBase: srv.URL})
	_, err := c.GetAuthorizedShops(context.Background(), "tok")
	if err == nil || !strings.Contains(err.Error(), "signature is invalid") {
		t.Fatalf("err=%v", err)
	}
}
