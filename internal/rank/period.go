package rank

import "time"

const (
	PeriodToday = "today"
	Period7d    = "7d"
)

func NormalizePeriod(raw string) string {
	if raw == PeriodToday {
		return PeriodToday
	}
	return Period7d
}

func Window(now time.Time, loc *time.Location, period string) (start, end time.Time) {
	if loc == nil {
		loc = time.UTC
	}
	now = now.In(loc)
	end = now
	if NormalizePeriod(period) == PeriodToday {
		start = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc)
		return start, end
	}
	return now.Add(-7 * 24 * time.Hour), end
}
