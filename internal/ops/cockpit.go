package ops

import (
	adstats "github.com/puppe1990/atelie/internal/ads"
	"github.com/puppe1990/atelie/internal/catalog"
	"github.com/puppe1990/atelie/internal/factory"
	"github.com/puppe1990/atelie/internal/finance"
	"github.com/puppe1990/atelie/internal/models"
)

type SKUCard struct {
	SKU               models.SKU `json:"sku"`
	ContributionCents int64      `json:"contributionCents"`
	ContributionBps   int        `json:"contributionBps"`
	PiecesPerDay      int        `json:"piecesPerDay"`
	BreakEvenUnits    int        `json:"breakEvenUnits"`
	BreakEvenOK       bool       `json:"breakEvenOk"`
}

type Cockpit struct {
	Cards          []SKUCard   `json:"cards"`
	DRE            finance.DRE `json:"dre"`
	CashCents      int64       `json:"cashCents"`
	BestAdChannel  string      `json:"bestAdChannel"`
	BlendBreakEven int         `json:"blendBreakEven"`
	BlendOK        bool        `json:"blendOk"`
}

func Build(skus []models.SKU, sales []models.SKUSale, ads []models.Ad, entries []models.CashEntry, book models.MonthBook, openingCents int64) Cockpit {
	work := book.WorkSecondsPerDay
	if work <= 0 {
		work = 28800
	}
	fixed := book.FixedCents()
	cards := make([]SKUCard, 0, len(skus))
	var contribSum, contribN int64
	for _, sku := range skus {
		unit := catalog.UnitContribution(sku.PriceCents, sku.CostCents)
		n, ok := finance.UnitsToBreakEven(fixed, unit)
		cards = append(cards, SKUCard{
			SKU:               sku,
			ContributionCents: unit,
			ContributionBps:   catalog.ContributionBps(sku.PriceCents, sku.CostCents),
			PiecesPerDay:      factory.PiecesPerDay(work, sku.SecondsPerPiece),
			BreakEvenUnits:    n,
			BreakEvenOK:       ok,
		})
		if unit > 0 {
			contribSum += unit
			contribN++
		}
	}
	var blend int
	var blendOK bool
	if contribN > 0 {
		blend, blendOK = finance.UnitsToBreakEven(fixed, contribSum/contribN)
	}
	var adSpend int64
	for _, a := range ads {
		adSpend += a.SpendCents
	}
	return Cockpit{
		Cards:          cards,
		DRE:            finance.BuildDRE(sales, adSpend, fixed),
		CashCents:      finance.ClosingBalance(openingCents, entries),
		BestAdChannel:  adstats.BestChannel(ads),
		BlendBreakEven: blend,
		BlendOK:        blendOK,
	}
}
