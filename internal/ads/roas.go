package ads

import "github.com/puppe1990/atelie/internal/models"

func ROASBps(gmvCents, spendCents int64) int {
	if spendCents <= 0 {
		return 0
	}
	return int(gmvCents * 10000 / spendCents)
}

func BestChannel(list []models.Ad) string {
	best := ""
	bestROAS := -1
	for _, ad := range list {
		r := ROASBps(ad.GMVCents, ad.SpendCents)
		if ad.SpendCents <= 0 {
			continue
		}
		if r > bestROAS {
			bestROAS = r
			best = ad.Channel
		}
	}
	return best
}
