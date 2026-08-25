package finance

func UnitsToBreakEven(fixedCents, contribPerUnit int64) (int, bool) {
	if contribPerUnit <= 0 {
		return 0, false
	}
	n := (fixedCents + contribPerUnit - 1) / contribPerUnit
	return int(n), true
}
