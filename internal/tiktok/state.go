package tiktok

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"time"
)

type oauthState struct {
	UserID int64 `json:"u"`
	Exp    int64 `json:"e"`
}

func SignState(secret string, userID int64, now time.Time) string {
	payload, _ := json.Marshal(oauthState{UserID: userID, Exp: now.Add(15 * time.Minute).Unix()})
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(payload)
	sig := mac.Sum(nil)
	return base64.RawURLEncoding.EncodeToString(payload) + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func ParseState(secret, raw string, now time.Time) (int64, error) {
	payloadB64, sigB64, ok := splitDot(raw)
	if !ok {
		return 0, fmt.Errorf("oauth state malformed")
	}
	payload, err := base64.RawURLEncoding.DecodeString(payloadB64)
	if err != nil {
		return 0, fmt.Errorf("oauth state payload: %w", err)
	}
	sig, err := base64.RawURLEncoding.DecodeString(sigB64)
	if err != nil {
		return 0, fmt.Errorf("oauth state sig: %w", err)
	}
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write(payload)
	if !hmac.Equal(sig, mac.Sum(nil)) {
		return 0, fmt.Errorf("oauth state invalid")
	}
	var st oauthState
	if err := json.Unmarshal(payload, &st); err != nil {
		return 0, err
	}
	if st.UserID == 0 || now.Unix() > st.Exp {
		return 0, fmt.Errorf("oauth state expired")
	}
	return st.UserID, nil
}

func splitDot(s string) (string, string, bool) {
	for i := 0; i < len(s); i++ {
		if s[i] == '.' {
			return s[:i], s[i+1:], true
		}
	}
	return "", "", false
}

func RegionTimezone(region string) string {
	switch region {
	case "BR":
		return "America/Sao_Paulo"
	case "US":
		return "America/New_York"
	default:
		return "America/Sao_Paulo"
	}
}

func ShopLabel(s AuthorizedShop) string {
	if s.Name != "" {
		return s.Name
	}
	if s.Code != "" {
		return s.Code
	}
	if s.ID != "" {
		return "TikTok Shop " + s.ID
	}
	return "TikTok Shop"
}
