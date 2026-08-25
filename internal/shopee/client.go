package shopee

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

type Client struct {
	Config Config
	HTTP   *http.Client
	Now    func() time.Time
}

func NewClient(cfg Config) *Client {
	return &Client{Config: cfg, HTTP: &http.Client{Timeout: 20 * time.Second}, Now: time.Now}
}

type envelope struct {
	Error     string          `json:"error"`
	Message   string          `json:"message"`
	RequestID string          `json:"request_id"`
	Response  json.RawMessage `json:"response"`
}

func (c *Client) do(ctx context.Context, method, path string, query url.Values, auth ShopAuth, dest any) error {
	if query == nil {
		query = url.Values{}
	}
	ts := time.Now().Unix()
	if c.Now != nil {
		ts = c.Now().Unix()
	}
	query.Set("partner_id", strconv.FormatInt(c.Config.PartnerID, 10))
	query.Set("timestamp", strconv.FormatInt(ts, 10))
	if auth.AccessToken != "" {
		query.Set("access_token", auth.AccessToken)
		query.Set("shop_id", strconv.FormatInt(auth.ShopID, 10))
	}
	query.Set("sign", Sign(c.Config.PartnerKey, c.Config.PartnerID, path, ts, auth.AccessToken, auth.ShopID))

	u := c.Config.APIBase + path
	if enc := query.Encode(); enc != "" {
		u += "?" + enc
	}
	req, err := http.NewRequestWithContext(ctx, method, u, bytes.NewReader(nil))
	if err != nil {
		return err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("shopee %s %s: %w", method, path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	var env envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return fmt.Errorf("shopee json %s: %w body=%s", path, err, truncate(raw, 240))
	}
	if env.Error != "" {
		return fmt.Errorf("shopee %s: %s %s", path, env.Error, env.Message)
	}
	if dest == nil || len(env.Response) == 0 || string(env.Response) == "null" {
		return nil
	}
	if err := json.Unmarshal(env.Response, dest); err != nil {
		return fmt.Errorf("shopee decode %s: %w", path, err)
	}
	return nil
}

func truncate(b []byte, n int) string {
	if len(b) <= n {
		return string(b)
	}
	return string(b[:n]) + "…"
}
