package catalog

import "testing"

func TestUnitContribution(t *testing.T) {
	if got := UnitContribution(12900, 4500); got != 8400 {
		t.Fatalf("got %d, want 8400", got)
	}
	if got := UnitContribution(8900, 9000); got != -100 {
		t.Fatalf("negative margin got %d", got)
	}
}

func TestContributionBps(t *testing.T) {
	if got := ContributionBps(12900, 4500); got != 6511 {
		t.Fatalf("got %d, want 6511", got)
	}
	if got := ContributionBps(0, 100); got != 0 {
		t.Fatalf("zero price got %d", got)
	}
}
