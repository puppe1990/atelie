package tiktok

import "os"

type Config struct {
	AppKey      string
	AppSecret   string
	AuthBase    string
	APIBase     string
	ServiceID   string
	RedirectURI string
}

func LoadConfig() Config {
	cfg := Config{
		AppKey:    os.Getenv("TIKTOK_APP_KEY"),
		AppSecret: os.Getenv("TIKTOK_APP_SECRET"),
		AuthBase:  envOr("TIKTOK_AUTH_BASE", "https://auth.tiktok-shops.com"),
		APIBase:   envOr("TIKTOK_API_BASE", "https://open-api.tiktokglobalshop.com"),
		ServiceID: os.Getenv("TIKTOK_SERVICE_ID"),
	}
	if cfg.ServiceID == "" {
		cfg.ServiceID = cfg.AppKey
	}
	cfg.RedirectURI = os.Getenv("TIKTOK_REDIRECT_URI")
	if cfg.RedirectURI == "" {
		appURL := os.Getenv("APP_URL")
		if appURL == "" {
			appURL = "http://127.0.0.1:8081"
		}
		cfg.RedirectURI = stringsTrimSlash(appURL) + "/tiktok/callback"
	}
	return cfg
}

func (c Config) Ready() bool {
	return c.AppKey != "" && c.AppSecret != ""
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func stringsTrimSlash(s string) string {
	for len(s) > 0 && s[len(s)-1] == '/' {
		s = s[:len(s)-1]
	}
	return s
}
