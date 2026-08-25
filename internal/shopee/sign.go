package shopee

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
)

// Sign is Shopee Open API v2 HMAC-SHA256.
// partner_id + path + timestamp [+ access_token + shop_id]
func Sign(partnerKey string, partnerID int64, path string, timestamp int64, accessToken string, shopID int64) string {
	base := fmt.Sprintf("%d%s%d", partnerID, path, timestamp)
	if accessToken != "" {
		base = fmt.Sprintf("%d%s%d%s%d", partnerID, path, timestamp, accessToken, shopID)
	}
	mac := hmac.New(sha256.New, []byte(partnerKey))
	_, _ = mac.Write([]byte(base))
	return hex.EncodeToString(mac.Sum(nil))
}
