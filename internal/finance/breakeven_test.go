package finance

import "testing"

func TestUnitsToBreakEven(t *testing.T) {
	n, ok := UnitsToBreakEven(550000, 8400)
	if !ok || n != 66 {
		t.Fatalf("n=%d ok=%v, want 66 true", n, ok)
	}
}

func TestUnitsToBreakEven_unreachableWithoutContribution(t *testing.T) {
	n, ok := UnitsToBreakEven(550000, 0)
	if ok || n != 0 {
		t.Fatalf("n=%d ok=%v, want unreachable", n, ok)
	}
	n, ok = UnitsToBreakEven(1000, -10)
	if ok || n != 0 {
		t.Fatalf("negative contrib n=%d ok=%v", n, ok)
	}
}
