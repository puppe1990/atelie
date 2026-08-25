package catalog

func UnitContribution(priceCents, costCents int64) int64 {
	return priceCents - costCents
}

func ContributionBps(priceCents, costCents int64) int {
	if priceCents <= 0 {
		return 0
	}
	return int((priceCents - costCents) * 10000 / priceCents)
}
