package tiktok

import (
	"encoding/json"
	"time"

	"github.com/puppe1990/atelie/internal/models"
)

type ShopCreds struct {
	AccessToken  string    `json:"access_token"`
	RefreshToken string    `json:"refresh_token"`
	ShopCipher   string    `json:"shop_cipher"`
	ExpiresAt    time.Time `json:"expires_at"`
}

func ParseShopCreds(raw string) ShopCreds {
	if raw == "" {
		return ShopCreds{}
	}
	var c ShopCreds
	if err := json.Unmarshal([]byte(raw), &c); err != nil {
		return ShopCreds{AccessToken: raw}
	}
	return c
}

func EncodeShopCreds(c ShopCreds) string {
	b, err := json.Marshal(c)
	if err != nil {
		return ""
	}
	return string(b)
}

func AuthFromShop(shop models.Shop) ShopAuth {
	creds := ParseShopCreds(shop.TokenCipher)
	return ShopAuth{
		ShopID:       shop.ID,
		TikTokShopID: shop.TikTokShopID,
		Token:        creds.AccessToken,
		ShopCipher:   creds.ShopCipher,
		Connected:    shop.Status == "connected" && creds.AccessToken != "",
	}
}
