package shopee

import (
	"os"
	"strconv"
)

type Config struct {
	PartnerID   int64
	PartnerKey  string
	APIBase     string
	RedirectURI string
}

func LoadConfig() Config {
	id, _ := strconv.ParseInt(os.Getenv("SHOPEE_PARTNER_ID"), 10, 64)
	cfg := Config{
		PartnerID:  id,
		PartnerKey: os.Getenv("SHOPEE_PARTNER_KEY"),
		APIBase:    envOr("SHOPEE_API_BASE", "https://partner.test-stable.shopeemobile.com"),
	}
	cfg.RedirectURI = os.Getenv("SHOPEE_REDIRECT_URI")
	if cfg.RedirectURI == "" {
		appURL := envOr("APP_URL", "http://127.0.0.1:8099")
		cfg.RedirectURI = trimSlash(appURL) + "/shopee/callback"
	}
	return cfg
}

func (c Config) Ready() bool {
	return c.PartnerID != 0 && c.PartnerKey != ""
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func trimSlash(s string) string {
	for len(s) > 0 && s[len(s)-1] == '/' {
		s = s[:len(s)-1]
	}
	return s
}
