package tiktok

import (
	"context"
	"encoding/json"
	"fmt"
)

// Router picks official API for connected shops and sandbox otherwise.
type Router struct {
	Official Catalog
	Sandbox  Catalog
}

func (r Router) ListCreators(ctx context.Context, shop ShopAuth, period Period) ([]Creator, error) {
	return r.pick(shop).ListCreators(ctx, shop, period)
}

func (r Router) ListLives(ctx context.Context, shop ShopAuth, period Period) ([]Live, error) {
	return r.pick(shop).ListLives(ctx, shop, period)
}

func (r Router) ListOrders(ctx context.Context, shop ShopAuth, period Period) ([]Order, error) {
	return r.pick(shop).ListOrders(ctx, shop, period)
}

func (r Router) pick(shop ShopAuth) Catalog {
	if shop.Connected && shop.Token != "" && shop.ShopCipher != "" && r.Official != nil {
		return r.Official
	}
	if r.Sandbox != nil {
		return r.Sandbox
	}
	return Sandbox{}
}

type Official struct {
	Client *Client
}

func NewOfficial(cfg Config) Official {
	return Official{Client: NewClient(cfg)}
}

func (o Official) ListCreators(ctx context.Context, shop ShopAuth, period Period) ([]Creator, error) {
	creators, _, err := o.fetch(ctx, shop, period)
	return creators, err
}

func (o Official) ListLives(ctx context.Context, shop ShopAuth, period Period) ([]Live, error) {
	_, lives, err := o.fetch(ctx, shop, period)
	return lives, err
}

func (o Official) ListOrders(ctx context.Context, shop ShopAuth, period Period) ([]Order, error) {
	raw, err := o.fetchRaw(ctx, shop, period)
	if err != nil {
		return nil, err
	}
	return affiliateToOrders(parseAffiliateOrders(raw)), nil
}

func (o Official) fetch(ctx context.Context, shop ShopAuth, period Period) ([]Creator, []Live, error) {
	raw, err := o.fetchRaw(ctx, shop, period)
	if err != nil {
		return nil, nil, err
	}
	creators, lives := ordersToCatalog(parseAffiliateOrders(raw))
	return creators, lives, nil
}

func (o Official) fetchRaw(ctx context.Context, shop ShopAuth, period Period) ([]json.RawMessage, error) {
	if o.Client == nil {
		return nil, fmt.Errorf("tiktok official client is nil")
	}
	if shop.Token == "" || shop.ShopCipher == "" {
		return nil, fmt.Errorf("tiktok shop missing access token or cipher")
	}
	var raw []json.RawMessage
	token := ""
	for i := 0; i < 20; i++ {
		page, err := o.Client.SearchAffiliateOrders(ctx, shop, period.Start, period.End, token)
		if err != nil {
			return nil, err
		}
		raw = append(raw, page.Orders...)
		if page.NextPageToken == "" {
			break
		}
		token = page.NextPageToken
	}
	return raw, nil
}
