package rank

import (
	"testing"
	"time"
)

func TestNormalizePeriod_blankIs7d(t *testing.T) {
	if got := NormalizePeriod(""); got != Period7d {
		t.Fatalf("got %q", got)
	}
	if got := NormalizePeriod("nope"); got != Period7d {
		t.Fatalf("got %q", got)
	}
	if got := NormalizePeriod(PeriodToday); got != PeriodToday {
		t.Fatalf("got %q", got)
	}
}

func TestWindow_todayStartsAtMidnightInShopTZ(t *testing.T) {
	loc, err := time.LoadLocation("America/Sao_Paulo")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 8, 16, 21, 30, 0, 0, loc)
	start, end := Window(now, loc, PeriodToday)
	wantStart := time.Date(2026, 8, 16, 0, 0, 0, 0, loc)
	if !start.Equal(wantStart) {
		t.Fatalf("start = %v, want %v", start, wantStart)
	}
	if !end.Equal(now) {
		t.Fatalf("end = %v, want %v", end, now)
	}
}

func TestWindow_7dIs168Hours(t *testing.T) {
	loc := time.UTC
	now := time.Date(2026, 8, 16, 12, 0, 0, 0, loc)
	start, _ := Window(now, loc, Period7d)
	if !start.Equal(now.Add(-7 * 24 * time.Hour)) {
		t.Fatalf("start = %v", start)
	}
}
