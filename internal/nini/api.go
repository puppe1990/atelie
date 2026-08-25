package nini

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"
)

// Auth is a Nini seller (Open API partner + shop token).
type Auth struct {
	UserID      string
	AccessToken string
	Connected   bool
}

// Order follows Mercado Libre GET /orders/search resource (Nini uses this envelope in sandbox).
type Order struct {
	ID          int64       `json:"id"`
	DateCreated string      `json:"date_created"`
	Status      string      `json:"status"`
	OrderItems  []OrderItem `json:"order_items"`
}

type OrderItem struct {
	Quantity  int     `json:"quantity"`
	UnitPrice float64 `json:"unit_price"`
	Item      struct {
		SellerSKU string `json:"seller_sku"`
		Title     string `json:"title"`
	} `json:"item"`
}

// Campaign follows MELI product ads campaign metrics.
type Campaign struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	Cost   float64 `json:"cost"`
	Amount float64 `json:"total_amount"`
}

type API interface {
	SearchOrders(ctx context.Context, auth Auth) ([]Order, error)
	ListCampaigns(ctx context.Context, auth Auth) ([]Campaign, error)
}

type Config struct {
	AppID    string
	Secret   string
	APIBase  string
	AuthBase string
}

func LoadConfig() Config {
	return Config{
		AppID:    os.Getenv("NINI_APP_ID"),
		Secret:   os.Getenv("NINI_APP_SECRET"),
		APIBase:  envOr("NINI_API_BASE", "https://api.mercadolibre.com"),
		AuthBase: envOr("NINI_AUTH_BASE", "https://auth.mercadolivre.com.br"),
	}
}

func (c Config) Ready() bool { return c.AppID != "" && c.Secret != "" }

func envOr(k, fb string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fb
}

type Sandbox struct {
	Now func() time.Time
}

func (s Sandbox) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now().UTC()
}

func (s Sandbox) SearchOrders(ctx context.Context, auth Auth) ([]Order, error) {
	_ = ctx
	_ = auth
	midi := OrderItem{Quantity: 3, UnitPrice: 129}
	midi.Item.SellerSKU = "MIDI"
	midi.Item.Title = "Vestido Midi"
	over := OrderItem{Quantity: 8, UnitPrice: 89}
	over.Item.SellerSKU = "OVER"
	over.Item.Title = "Camisa Oversized"
	now := s.now()
	return []Order{
		{ID: 2608250001, DateCreated: now.Add(-30 * time.Hour).Format(time.RFC3339), Status: "paid", OrderItems: []OrderItem{midi}},
		{ID: 2608250002, DateCreated: now.Add(-5 * time.Hour).Format(time.RFC3339), Status: "paid", OrderItems: []OrderItem{over}},
	}, nil
}

func (s Sandbox) ListCampaigns(ctx context.Context, auth Auth) ([]Campaign, error) {
	_ = ctx
	_ = auth
	return []Campaign{{ID: "nini-atacado", Name: "Nini atacado", Cost: 50, Amount: 100}}, nil
}

type Official struct {
	Config Config
	HTTP   *http.Client
}

func NewOfficial(cfg Config) Official {
	return Official{Config: cfg, HTTP: &http.Client{Timeout: 20 * time.Second}}
}

func (o Official) SearchOrders(ctx context.Context, auth Auth) ([]Order, error) {
	q := url.Values{}
	q.Set("seller", auth.UserID)
	var box struct {
		Results []Order `json:"results"`
	}
	if err := o.get(ctx, "/orders/search", q, auth.AccessToken, &box); err != nil {
		return nil, err
	}
	return box.Results, nil
}

func (o Official) ListCampaigns(ctx context.Context, auth Auth) ([]Campaign, error) {
	q := url.Values{}
	var box struct {
		Results []Campaign `json:"results"`
	}
	if err := o.get(ctx, "/advertising/advertisers/"+auth.UserID+"/product_ads/campaigns", q, auth.AccessToken, &box); err != nil {
		return nil, err
	}
	return box.Results, nil
}

func (o Official) get(ctx context.Context, path string, q url.Values, token string, dest any) error {
	if o.HTTP == nil {
		return fmt.Errorf("nini client is nil")
	}
	u := o.Config.APIBase + path
	if enc := q.Encode(); enc != "" {
		u += "?" + enc
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return err
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := o.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("nini %s: %w", path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	if resp.StatusCode >= 300 {
		return fmt.Errorf("nini %s: %s %s", path, resp.Status, string(raw))
	}
	return json.Unmarshal(raw, dest)
}

type Router struct {
	Official API
	Sandbox  API
}

func (r Router) SearchOrders(ctx context.Context, auth Auth) ([]Order, error) {
	return r.pick(auth).SearchOrders(ctx, auth)
}

func (r Router) ListCampaigns(ctx context.Context, auth Auth) ([]Campaign, error) {
	return r.pick(auth).ListCampaigns(ctx, auth)
}

func (r Router) pick(auth Auth) API {
	if auth.Connected && auth.AccessToken != "" && r.Official != nil {
		return r.Official
	}
	if r.Sandbox != nil {
		return r.Sandbox
	}
	return Sandbox{}
}
