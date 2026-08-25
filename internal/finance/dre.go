package finance

import "github.com/puppe1990/atelie/internal/models"

type DRE struct {
	RevenueCents      int64 `json:"revenueCents"`
	COGSCents         int64 `json:"cogsCents"`
	GrossProfitCents  int64 `json:"grossProfitCents"`
	VariableCents     int64 `json:"variableCents"`
	ContributionCents int64 `json:"contributionCents"`
	FixedCents        int64 `json:"fixedCents"`
	ResultCents       int64 `json:"resultCents"`
}

func BuildDRE(sales []models.SKUSale, variableCents, fixedCents int64) DRE {
	var revenue, cogs int64
	for _, s := range sales {
		revenue += s.GMVCents
		cogs += s.CostCents
	}
	gross := revenue - cogs
	contrib := gross - variableCents
	return DRE{
		RevenueCents:      revenue,
		COGSCents:         cogs,
		GrossProfitCents:  gross,
		VariableCents:     variableCents,
		ContributionCents: contrib,
		FixedCents:        fixedCents,
		ResultCents:       contrib - fixedCents,
	}
}
