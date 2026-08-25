package tiktok

import (
	"testing"
	"time"
)

func TestSignAndParseState(t *testing.T) {
	now := time.Unix(1_710_000_000, 0)
	raw := SignState("sec", 42, now)
	uid, err := ParseState("sec", raw, now.Add(time.Minute))
	if err != nil || uid != 42 {
		t.Fatalf("uid=%d err=%v", uid, err)
	}
	if _, err := ParseState("wrong", raw, now); err == nil {
		t.Fatal("expected invalid sig")
	}
	if _, err := ParseState("sec", raw, now.Add(20*time.Minute)); err == nil {
		t.Fatal("expected expiry")
	}
}
