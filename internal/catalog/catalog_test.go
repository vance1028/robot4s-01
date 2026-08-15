package catalog_test

import (
	"errors"
	"strings"
	"testing"

	"robot4s/internal/catalog"
	"robot4s/internal/errs"
	"robot4s/internal/model"
	"robot4s/internal/seed"
)

func TestBrandsAreOrderedByTier(t *testing.T) {
	service, _ := newService(t)
	brands := service.Brands()
	if len(brands) != seed.Brands {
		t.Fatalf("the store carries %d brands, want %d", len(brands), seed.Brands)
	}
	for i := 1; i < len(brands); i++ {
		previous, current := brands[i-1], brands[i]
		if previous.Tier > current.Tier {
			t.Fatalf("brands are not ordered by tier: %s (%d) before %s (%d)",
				previous.ID, previous.Tier, current.ID, current.Tier)
		}
		if previous.Tier == current.Tier && previous.ID >= current.ID {
			t.Fatalf("brands of the same tier are not ordered by id: %s before %s", previous.ID, current.ID)
		}
	}
	if brands[0].Tier != 1 {
		t.Fatalf("the front row tier is %d, want 1", brands[0].Tier)
	}
}

func TestFindWithoutAFilterReturnsTheWholeCatalogue(t *testing.T) {
	service, _ := newService(t)
	if got := len(service.Find(catalog.Filter{})); got != seed.Products {
		t.Fatalf("the catalogue holds %d products, want %d", got, seed.Products)
	}
	if got := service.Count(catalog.Filter{}); got != seed.Products {
		t.Fatalf("Count = %d, want %d", got, seed.Products)
	}
}

func TestFindIsSortedByID(t *testing.T) {
	service, _ := newService(t)
	products := service.Find(catalog.Filter{Category: model.CategoryDance})
	for i := 1; i < len(products); i++ {
		if products[i-1].ID >= products[i].ID {
			t.Fatalf("products are not sorted: %s before %s", products[i-1].ID, products[i].ID)
		}
	}
}

func TestFindByBrand(t *testing.T) {
	service, _ := newService(t)
	products := service.Find(catalog.Filter{BrandID: "B-UNITREE"})
	if len(products) != 8 {
		t.Fatalf("B-UNITREE has %d products, want 8", len(products))
	}
	for _, product := range products {
		if product.BrandID != "B-UNITREE" {
			t.Fatalf("the filter leaked %s of %s", product.ID, product.BrandID)
		}
	}
	if got := len(service.Find(catalog.Filter{BrandID: "B-NOPE"})); got != 0 {
		t.Fatalf("an unknown brand returned %d products", got)
	}
}

func TestFindByCategory(t *testing.T) {
	service, _ := newService(t)
	total := 0
	for _, category := range model.Categories() {
		products := service.Find(catalog.Filter{Category: category})
		if len(products) == 0 {
			t.Fatalf("scene %s has no products", category)
		}
		for _, product := range products {
			if product.Category != category {
				t.Fatalf("the filter leaked %s of scene %s", product.ID, product.Category)
			}
		}
		total += len(products)
	}
	if total != seed.Products {
		t.Fatalf("the scenes add up to %d products, want %d", total, seed.Products)
	}
}

func TestFindRentableOnly(t *testing.T) {
	service, _ := newService(t)
	products := service.Find(catalog.Filter{RentableOnly: true})
	if len(products) == 0 || len(products) == seed.Products {
		t.Fatalf("the rentable filter returned %d products", len(products))
	}
	for _, product := range products {
		if !product.Rentable() {
			t.Fatalf("the filter leaked %s, which is not for rent", product.ID)
		}
	}
}

func TestFindByMaxPrice(t *testing.T) {
	service, _ := newService(t)
	const cap = 300_000
	products := service.Find(catalog.Filter{MaxPriceFen: cap})
	if len(products) == 0 {
		t.Fatal("no product is at or below the price cap")
	}
	for _, product := range products {
		if product.ListPriceFen > cap {
			t.Fatalf("%s costs %d, above the cap %d", product.ID, product.ListPriceFen, cap)
		}
	}
}

func TestFindByQuery(t *testing.T) {
	service, _ := newService(t)
	products := service.Find(catalog.Filter{Query: "机器狗"})
	if len(products) == 0 {
		t.Fatal("no product matches 机器狗")
	}
	for _, product := range products {
		if !strings.Contains(product.Name, "机器狗") {
			t.Fatalf("the query leaked %s (%s)", product.ID, product.Name)
		}
	}
	if got := len(service.Find(catalog.Filter{Query: "NOTHING"})); got != 0 {
		t.Fatalf("a query nothing matches returned %d products", got)
	}
}

func TestFindCombinesFilters(t *testing.T) {
	service, _ := newService(t)
	products := service.Find(catalog.Filter{BrandID: "B-UNITREE", Category: model.CategoryDance})
	if len(products) != 2 {
		t.Fatalf("B-UNITREE has %d dance products, want 2", len(products))
	}
	for _, product := range products {
		if product.BrandID != "B-UNITREE" || product.Category != model.CategoryDance {
			t.Fatalf("the combined filter leaked %+v", product)
		}
	}
}

func TestFindHandsOutAFreshSlice(t *testing.T) {
	service, _ := newService(t)
	first := service.Find(catalog.Filter{BrandID: "B-UNITREE"})
	first[0].Name = "mutated"
	second := service.Find(catalog.Filter{BrandID: "B-UNITREE"})
	if second[0].Name == "mutated" {
		t.Fatal("Find handed out a shared slice")
	}
}

func TestPagesRejectsABadSize(t *testing.T) {
	service, _ := newService(t)
	for _, size := range []int{0, -1, -20} {
		if _, err := service.Pages(catalog.Filter{}, size); !errors.Is(err, errs.ErrInvalid) {
			t.Fatalf("Pages(size=%d) returned %v, want ErrInvalid", size, err)
		}
	}
}

func TestPagesOfAnEmptyResult(t *testing.T) {
	service, _ := newService(t)
	pages, err := service.Pages(catalog.Filter{BrandID: "B-NOPE"}, 20)
	if err != nil {
		t.Fatalf("Pages returned %v", err)
	}
	if len(pages) != 0 {
		t.Fatalf("Pages returned %d pages, want none", len(pages))
	}
}

func TestPagesCoverEveryMatch(t *testing.T) {
	service, _ := newService(t)
	filter := catalog.Filter{Category: model.CategoryDance}
	matches := service.Count(filter)

	pages, err := service.Pages(filter, 20)
	if err != nil {
		t.Fatalf("Pages returned %v", err)
	}
	wantPages := (matches + 19) / 20
	if len(pages) != wantPages {
		t.Fatalf("Pages returned %d pages for %d matches, want %d", len(pages), matches, wantPages)
	}
	for i, page := range pages {
		if page.Index != i+1 {
			t.Fatalf("page %d carries index %d", i, page.Index)
		}
	}
}

func TestPageLookup(t *testing.T) {
	service, _ := newService(t)
	filter := catalog.Filter{BrandID: "B-UNITREE"}
	page, err := service.Page(filter, 5, 1)
	if err != nil {
		t.Fatalf("Page returned %v", err)
	}
	if page.Index != 1 {
		t.Fatalf("Index = %d, want 1", page.Index)
	}
	if _, err := service.Page(filter, 5, 0); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("page 0 returned %v, want ErrNotFound", err)
	}
	if _, err := service.Page(filter, 5, 99); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("page 99 returned %v, want ErrNotFound", err)
	}
	if _, err := service.Page(filter, 0, 1); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("size 0 returned %v, want ErrInvalid", err)
	}
}

func TestPromoID(t *testing.T) {
	service, _ := newService(t)
	if got := service.PromoID(); got != seed.PromoProductID {
		t.Fatalf("PromoID = %q, want %q", got, seed.PromoProductID)
	}
	if got := newServiceWithoutPromo(t).PromoID(); got != "" {
		t.Fatalf("PromoID = %q, want empty", got)
	}
}

func TestByBrandCoversEveryBrand(t *testing.T) {
	service, _ := newService(t)
	rows := service.ByBrand()
	if len(rows) != seed.Brands {
		t.Fatalf("ByBrand returned %d rows, want %d", len(rows), seed.Brands)
	}
	total := 0
	for _, row := range rows {
		if row.Products <= 0 {
			t.Errorf("%s has %d products", row.BrandID, row.Products)
		}
		if row.RentableProducts > row.Products {
			t.Errorf("%s has %d rentable of %d products", row.BrandID, row.RentableProducts, row.Products)
		}
		if row.CheapestFen <= 0 {
			t.Errorf("%s has no cheapest price", row.BrandID)
		}
		total += row.Products
	}
	if total != seed.Products {
		t.Fatalf("the brands add up to %d products, want %d", total, seed.Products)
	}
	for i := 1; i < len(rows); i++ {
		if rows[i-1].Tier > rows[i].Tier {
			t.Fatalf("rows are not ordered by tier: %s before %s", rows[i-1].BrandID, rows[i].BrandID)
		}
	}
}

func TestByCategoryCoversEveryScene(t *testing.T) {
	service, _ := newService(t)
	rows := service.ByCategory()
	if len(rows) != len(model.Categories()) {
		t.Fatalf("ByCategory returned %d rows, want %d", len(rows), len(model.Categories()))
	}
	total := 0
	for i, row := range rows {
		if row.Category != model.Categories()[i] {
			t.Fatalf("row %d is for %s, want %s", i, row.Category, model.Categories()[i])
		}
		if row.Products <= 0 || row.Brands <= 0 {
			t.Errorf("scene %s reports %d products of %d brands", row.Category, row.Products, row.Brands)
		}
		total += row.Products
	}
	if total != seed.Products {
		t.Fatalf("the scenes add up to %d products, want %d", total, seed.Products)
	}
}
