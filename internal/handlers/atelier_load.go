package handlers

import (
	"errors"
	"time"

	"github.com/puppe1990/atelie/internal/models"
	"github.com/puppe1990/atelie/internal/ops"
	"github.com/puppe1990/atelie/internal/store"
)

func loadCockpit(s store.Store, shop models.Shop, now time.Time) (ops.Cockpit, error) {
	skus, err := s.ListSKUsByShop(shop.ID)
	if err != nil {
		return ops.Cockpit{}, err
	}
	sales, err := s.ListSKUSales(shop.ID)
	if err != nil {
		return ops.Cockpit{}, err
	}
	ads, err := s.ListAds(shop.ID)
	if err != nil {
		return ops.Cockpit{}, err
	}
	cash, err := s.ListCashEntries(shop.ID)
	if err != nil {
		return ops.Cockpit{}, err
	}
	return ops.Build(skus, sales, ads, cash, loadBook(s, shop, now), 0), nil
}

func loadBook(s store.Store, shop models.Shop, now time.Time) models.MonthBook {
	ym := now.In(shopLocation(shop.Timezone)).Format("2006-01")
	book, err := s.FindMonthBook(shop.ID, ym)
	if errors.Is(err, store.ErrNotFound) {
		return models.MonthBook{ShopID: shop.ID, YearMonth: ym, WorkSecondsPerDay: 28800}
	}
	if err != nil {
		return models.MonthBook{ShopID: shop.ID, YearMonth: ym, WorkSecondsPerDay: 28800}
	}
	if book.WorkSecondsPerDay <= 0 {
		book.WorkSecondsPerDay = 28800
	}
	return book
}

func loadStory(s store.Store, shopID int64) models.StoreStory {
	st, err := s.FindStoreStory(shopID)
	if err != nil {
		return models.StoreStory{ShopID: shopID}
	}
	return st
}
