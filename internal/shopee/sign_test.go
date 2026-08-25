package shopee

import "testing"

func TestSign_partnerOnly(t *testing.T) {
	// HMAC-SHA256(key, partner_id + path + timestamp)
	got := Sign("secret", 12345, "/api/v2/order/get_order_list", 1600000000, "", 0)
	if len(got) != 64 {
		t.Fatalf("sign len=%d got=%s", len(got), got)
	}
	again := Sign("secret", 12345, "/api/v2/order/get_order_list", 1600000000, "", 0)
	if got != again {
		t.Fatal("sign must be stable")
	}
	other := Sign("secret", 12345, "/api/v2/order/get_order_list", 1600000001, "", 0)
	if got == other {
		t.Fatal("timestamp must change sign")
	}
}

func TestSign_includesAccessTokenAndShopID(t *testing.T) {
	a := Sign("secret", 1, "/api/v2/order/get_order_list", 10, "", 0)
	b := Sign("secret", 1, "/api/v2/order/get_order_list", 10, "tok", 99)
	if a == b {
		t.Fatal("token+shop must be in the base string")
	}
}
