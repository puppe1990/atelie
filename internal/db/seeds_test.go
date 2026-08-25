package db

import (
	"testing"

	"github.com/puppe1990/atelie/internal/store"
)

func TestSeedDemoShop_createsSandboxShopAndCreators(t *testing.T) {
	s, err := store.NewSQLiteStore(":memory:", "development")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = s.Close() })

	if err := SeedDemoShop(s); err != nil {
		t.Fatal(err)
	}

	user, err := s.FindUserByEmail("demo@example.com")
	if err != nil {
		t.Fatal(err)
	}
	shop, err := s.LatestShopForUser(user.ID)
	if err != nil {
		t.Fatalf("expected demo shop: %v", err)
	}

	creators, err := s.ListCreatorsByShop(shop.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(creators) != 3 {
		t.Fatalf("creators = %d, want 3", len(creators))
	}
	handles := map[string]bool{}
	for _, c := range creators {
		handles[c.Handle] = true
	}
	if !handles["ana_vendas"] {
		t.Fatalf("missing ana_vendas in %#v", creators)
	}

	skus, err := s.ListSKUsByShop(shop.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(skus) != 3 {
		t.Fatalf("skus = %d, want 3", len(skus))
	}
	sales, err := s.ListSKUSales(shop.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(sales) != 4 {
		t.Fatalf("sandbox sales = %d, want 4", len(sales))
	}
	posts, err := s.ListContentPosts(shop.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(posts) != 3 {
		t.Fatalf("instagram posts = %d, want 3", len(posts))
	}

	if err := SeedDemoShop(s); err != nil {
		t.Fatal(err)
	}
	var shops int
	if err := s.DB().QueryRow("SELECT COUNT(*) FROM shops").Scan(&shops); err != nil {
		t.Fatal(err)
	}
	if shops != 1 {
		t.Fatalf("shops = %d, want 1 after second seed", shops)
	}
}
