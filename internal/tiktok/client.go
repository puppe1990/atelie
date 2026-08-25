package tiktok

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

func (c *Client) now() time.Time {
	if c.Now != nil {
		return c.Now()
	}
	return time.Now()
}

type apiEnvelope struct {
	Code      int             `json:"code"`
	Message   string          `json:"message"`
	RequestID string          `json:"request_id"`
	Data      json.RawMessage `json:"data"`
}

func (c *Client) doSigned(ctx context.Context, method, path string, query url.Values, token, body string, dest any) error {
	if query == nil {
		query = url.Values{}
	}
	query.Set("app_key", c.Config.AppKey)
	query.Set("timestamp", strconv.FormatInt(c.now().Unix(), 10))
	query.Del("sign")
	query.Set("sign", SignRequest(c.Config.AppSecret, path, query, body))

	u := c.Config.APIBase + path
	if enc := query.Encode(); enc != "" {
		u += "?" + enc
	}
	req, err := http.NewRequestWithContext(ctx, method, u, bytes.NewReader([]byte(body)))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("x-tts-access-token", token)
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return fmt.Errorf("tiktok %s %s: %w", method, path, err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("tiktok read: %w", err)
	}
	var env apiEnvelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return fmt.Errorf("tiktok json %s: %w body=%s", path, err, truncate(raw, 300))
	}
	if env.Code != 0 {
		return fmt.Errorf("tiktok %s: code=%d message=%s", path, env.Code, env.Message)
	}
	if dest == nil || len(env.Data) == 0 || string(env.Data) == "null" {
		return nil
	}
	if err := json.Unmarshal(env.Data, dest); err != nil {
		return fmt.Errorf("tiktok decode %s: %w", path, err)
	}
	return nil
}

func truncate(b []byte, n int) string {
	if len(b) <= n {
		return string(b)
	}
	return string(b[:n]) + "…"
}

type TokenResponse struct {
	AccessToken   string `json:"access_token"`
	RefreshToken  string `json:"refresh_token"`
	AccessExpire  int64  `json:"access_token_expire_in"`
	RefreshExpire int64  `json:"refresh_token_expire_in"`
	OpenID        string `json:"open_id"`
	SellerName    string `json:"seller_name"`
}

func (c *Client) ExchangeAuthCode(ctx context.Context, authCode string) (TokenResponse, error) {
	return c.tokenCall(ctx, "/api/v2/token/get", url.Values{
		"app_key":    {c.Config.AppKey},
		"app_secret": {c.Config.AppSecret},
		"auth_code":  {authCode},
		"grant_type": {"authorized_code"},
	})
}

func (c *Client) RefreshToken(ctx context.Context, refresh string) (TokenResponse, error) {
	return c.tokenCall(ctx, "/api/v2/token/refresh", url.Values{
		"app_key":       {c.Config.AppKey},
		"app_secret":    {c.Config.AppSecret},
		"refresh_token": {refresh},
		"grant_type":    {"refresh_token"},
	})
}

func (c *Client) tokenCall(ctx context.Context, path string, q url.Values) (TokenResponse, error) {
	u := c.Config.AuthBase + path + "?" + q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return TokenResponse{}, err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return TokenResponse{}, fmt.Errorf("tiktok token: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return TokenResponse{}, err
	}
	var env struct {
		Code    int           `json:"code"`
		Message string        `json:"message"`
		Data    TokenResponse `json:"data"`
	}
	if err := json.Unmarshal(raw, &env); err != nil {
		return TokenResponse{}, fmt.Errorf("tiktok token json: %w body=%s", err, truncate(raw, 300))
	}
	if env.Code != 0 || env.Data.AccessToken == "" {
		return TokenResponse{}, fmt.Errorf("tiktok token: code=%d message=%s", env.Code, env.Message)
	}
	return env.Data, nil
}

type AuthorizedShop struct {
	ID     string `json:"id"`
	Cipher string `json:"cipher"`
	Code   string `json:"code"`
	Name   string `json:"name"`
	Region string `json:"region"`
}

func (c *Client) GetAuthorizedShops(ctx context.Context, accessToken string) ([]AuthorizedShop, error) {
	var data struct {
		Shops []AuthorizedShop `json:"shops"`
	}
	if err := c.doSigned(ctx, http.MethodGet, "/authorization/202309/shops", nil, accessToken, "", &data); err != nil {
		return nil, err
	}
	return data.Shops, nil
}

func (c *Client) SearchAffiliateOrders(ctx context.Context, auth ShopAuth, start, end time.Time, pageToken string) (orderPage, error) {
	bodyMap := map[string]any{
		"create_time_ge": start.Unix(),
		"create_time_lt": end.Unix(),
	}
	if pageToken != "" {
		bodyMap["page_token"] = pageToken
	}
	raw, err := json.Marshal(bodyMap)
	if err != nil {
		return orderPage{}, err
	}
	q := url.Values{}
	q.Set("shop_cipher", auth.ShopCipher)
	q.Set("page_size", "50")
	var page orderPage
	err = c.doSigned(ctx, http.MethodPost, "/affiliate_seller/202405/orders/search", q, auth.Token, string(raw), &page)
	return page, err
}

func AuthorizeURL(cfg Config, state string) string {
	u, err := url.Parse("https://services.tiktokshop.com/open/authorize")
	if err != nil {
		return ""
	}
	q := u.Query()
	q.Set("service_id", cfg.ServiceID)
	q.Set("state", state)
	u.RawQuery = q.Encode()
	return u.String()
}
