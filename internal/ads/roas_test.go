package ads

import (
	"testing"

	"github.com/puppe1990/atelie/internal/models"
)

func TestROASBps(t *testing.T) {
	if got := ROASBps(45000, 10000); got != 45000 {
		t.Fatalf("got %d, want 45000", got)
	}
	if got := ROASBps(100, 0); got != 0 {
		t.Fatalf("zero spend got %d", got)
	}
}

func TestBestChannel(t *testing.T) {
	list := []models.Ad{
		{Channel: "shopee", SpendCents: 10000, GMVCents: 20000},
		{Channel: "tiktok", SpendCents: 8000, GMVCents: 40000},
		{Channel: "nini", SpendCents: 5000, GMVCents: 5000},
	}
	if got := BestChannel(list); got != "tiktok" {
		t.Fatalf("got %s, want tiktok", got)
	}
}

func TestBestChannel_empty(t *testing.T) {
	if got := BestChannel(nil); got != "" {
		t.Fatalf("got %s", got)
	}
}
