package jobs

import (
	"github.com/puppe1990/atelie/internal/factory"
	"github.com/puppe1990/atelie/internal/instagram"
	"github.com/puppe1990/atelie/internal/nini"
	"github.com/puppe1990/atelie/internal/shopee"
	"github.com/puppe1990/atelie/internal/tiktokads"
)

type Services struct {
	Shopee    shopee.API
	TikTokAds tiktokads.API
	Instagram instagram.API
	Nini      nini.API
	Floor     factory.Floor
}

func DefaultServices() Services {
	return Services{
		Shopee: shopee.Router{
			Official: shopee.NewOfficial(shopee.LoadConfig()),
			Sandbox:  shopee.Sandbox{},
		},
		TikTokAds: tiktokads.Router{
			Official: tiktokads.NewOfficial(tiktokads.LoadConfig()),
			Sandbox:  tiktokads.Sandbox{},
		},
		Instagram: instagram.Router{
			Official: instagram.NewOfficial(instagram.LoadConfig()),
			Sandbox:  instagram.Sandbox{},
		},
		Nini: nini.Router{
			Official: nini.NewOfficial(nini.LoadConfig()),
			Sandbox:  nini.Sandbox{},
		},
		Floor: factory.Sandbox{},
	}
}
