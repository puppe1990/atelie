package tiktokads

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"time"
)

type Auth struct {
	AdvertiserID string
	AccessToken  string
	Connected    bool
}

// Row is open_api/v1.3/report/integrated/get list item.
type Row struct {
	Dimensions struct {
		CampaignID   string `json:"campaign_id"`
		CampaignName string `json:"campaign_name"`
	} `json:"dimensions"`
	Metrics struct {
		Spend                string `json:"spend"`
		TotalCompletePayment string `json:"total_complete_payment"`
	} `json:"metrics"`
}

type API interface {
	IntegratedReport(ctx context.Context, auth Auth, start, end string) ([]Row, error)
}

type Config struct {
	AppID   string
	Secret  string
	APIBase string
}

func LoadConfig() Config {
	return Config{
		AppID:   os.Getenv("TIKTOK_ADS_APP_ID"),
		Secret:  os.Getenv("TIKTOK_ADS_SECRET"),
		APIBase: envOr("TIKTOK_ADS_API_BASE", "https://sandbox-ads.tiktok.com"),
	}
}

func (c Config) Ready() bool { return c.AppID != "" && c.Secret != "" }

func envOr(k, fb string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fb
}

type Sandbox struct{}

func (Sandbox) IntegratedReport(ctx context.Context, auth Auth, start, end string) ([]Row, error) {
	_ = ctx
	_ = auth
	_ = start
	_ = end
	var row Row
	row.Dimensions.CampaignID = "ttads_spark_1"
	row.Dimensions.CampaignName = "Spark live"
	row.Metrics.Spend = "200.00"
	row.Metrics.TotalCompletePayment = "800.00"
	return []Row{row}, nil
}

type Official struct {
	Config Config
	HTTP   *http.Client
}

func NewOfficial(cfg Config) Official {
	return Official{Config: cfg, HTTP: &http.Client{Timeout: 20 * time.Second}}
}

func (o Official) IntegratedReport(ctx context.Context, auth Auth, start, end string) ([]Row, error) {
	if o.HTTP == nil {
		return nil, fmt.Errorf("tiktok ads client is nil")
	}
	q := url.Values{}
	q.Set("advertiser_id", auth.AdvertiserID)
	q.Set("report_type", "BASIC")
	q.Set("data_level", "AUCTION_CAMPAIGN")
	q.Set("dimensions", `["campaign_id","campaign_name"]`)
	q.Set("metrics", `["spend","total_complete_payment"]`)
	q.Set("start_date", start)
	q.Set("end_date", end)
	u := o.Config.APIBase + "/open_api/v1.3/report/integrated/get/?" + q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, bytes.NewReader(nil))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Access-Token", auth.AccessToken)
	resp, err := o.HTTP.Do(req)
	if err != nil {
		return nil, fmt.Errorf("tiktok ads report: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	var env struct {
		Code    int    `json:"code"`
		Message string `json:"message"`
		Data    struct {
			List []Row `json:"list"`
		} `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, fmt.Errorf("tiktok ads json: %w", err)
	}
	if env.Code != 0 {
		return nil, fmt.Errorf("tiktok ads: code=%d message=%s", env.Code, env.Message)
	}
	return env.Data.List, nil
}

type Router struct {
	Official API
	Sandbox  API
}

func (r Router) IntegratedReport(ctx context.Context, auth Auth, start, end string) ([]Row, error) {
	if auth.Connected && auth.AccessToken != "" && r.Official != nil {
		return r.Official.IntegratedReport(ctx, auth, start, end)
	}
	if r.Sandbox != nil {
		return r.Sandbox.IntegratedReport(ctx, auth, start, end)
	}
	return Sandbox{}.IntegratedReport(ctx, auth, start, end)
}
