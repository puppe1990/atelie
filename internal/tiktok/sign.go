package tiktok

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/url"
	"sort"
	"strings"
)

// SignRequest builds the TikTok Shop HMAC-SHA256 signature.
// sign = hex(HMAC_SHA256(secret, secret + path + sorted(key+value) + body + secret))
// Query keys "sign" and "access_token" are excluded.
func SignRequest(secret, path string, query url.Values, body string) string {
	keys := make([]string, 0, len(query))
	for k := range query {
		if k == "sign" || k == "access_token" {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var b strings.Builder
	b.WriteString(secret)
	b.WriteString(path)
	for _, k := range keys {
		b.WriteString(k)
		b.WriteString(query.Get(k))
	}
	b.WriteString(body)
	b.WriteString(secret)
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(b.String()))
	return hex.EncodeToString(mac.Sum(nil))
}
