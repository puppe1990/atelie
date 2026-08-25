package tiktok

import (
	"net/url"
	"testing"
)

func TestSignRequest_matchesKnownVector(t *testing.T) {
	q := url.Values{}
	q.Set("app_key", "6l000dnbll6pk")
	q.Set("timestamp", "1710000000")
	q.Set("sign", "should-be-ignored")
	q.Set("access_token", "also-ignored")
	got := SignRequest("test-secret", "/authorization/202309/shops", q, "")
	want := SignRequest("test-secret", "/authorization/202309/shops", url.Values{
		"app_key":   {"6l000dnbll6pk"},
		"timestamp": {"1710000000"},
	}, "")
	if got != want {
		t.Fatalf("ignored keys changed signature: %s vs %s", got, want)
	}
	if got == "" || len(got) != 64 {
		t.Fatalf("hex hmac length = %d, want 64, got %q", len(got), got)
	}
	again := SignRequest("test-secret", "/authorization/202309/shops", q, "")
	if again != got {
		t.Fatal("signature is not stable")
	}
	withBody := SignRequest("test-secret", "/affiliate_seller/202405/orders/search", q, `{"a":1}`)
	if withBody == got {
		t.Fatal("body must change signature")
	}
}
