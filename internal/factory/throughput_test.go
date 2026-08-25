package factory

import "testing"

func TestPiecesPerDay(t *testing.T) {
	if got := PiecesPerDay(28800, 1080); got != 26 {
		t.Fatalf("got %d, want 26", got)
	}
	if got := PiecesPerDay(28800, 480); got != 60 {
		t.Fatalf("got %d, want 60", got)
	}
}

func TestPiecesPerDay_zeroSeconds(t *testing.T) {
	if got := PiecesPerDay(28800, 0); got != 0 {
		t.Fatalf("got %d", got)
	}
	if got := PiecesPerDay(28800, -1); got != 0 {
		t.Fatalf("got %d", got)
	}
}
