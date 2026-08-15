package catalog_test

import (
	"testing"

	"robot4s/internal/catalog"
	"robot4s/internal/model"
	"robot4s/internal/seed"
)

// body returns the products of a page without the promo slot at its end.
func body(page catalog.Page) []model.Product {
	if page.PromoID == "" {
		return page.Products
	}
	return page.Products[:len(page.Products)-1]
}

func TestPageIntegrityBodyHoldsTheMatchesInOrder(t *testing.T) {
	service, _ := newService(t)
	filter := catalog.Filter{Category: model.CategoryDance}
	all := service.Find(filter)

	pages, err := service.Pages(filter, 5)
	if err != nil {
		t.Fatalf("Pages returned %v", err)
	}

	at := 0
	for _, page := range pages {
		for i, product := range body(page) {
			if at >= len(all) {
				t.Fatalf("page %d position %d holds %s, which is past the end of the result",
					page.Index, i, product.ID)
			}
			if product.ID != all[at].ID {
				t.Errorf("page %d position %d holds %s, want %s", page.Index, i, product.ID, all[at].ID)
			}
			at++
		}
	}
	if at != len(all) {
		t.Errorf("the pages hold %d matches, want %d", at, len(all))
	}
}

func TestPageIntegrityBodyOnlyHoldsMatchingProducts(t *testing.T) {
	service, _ := newService(t)
	for _, size := range []int{1, 5, 20, 50} {
		pages, err := service.Pages(catalog.Filter{Category: model.CategoryDance}, size)
		if err != nil {
			t.Fatalf("Pages(size=%d) returned %v", size, err)
		}
		for _, page := range pages {
			for i, product := range body(page) {
				if product.Category != model.CategoryDance {
					t.Errorf("size %d: page %d position %d holds %s, which is a %s model",
						size, page.Index, i, product.ID, product.Category)
				}
			}
		}
	}
}

func TestPageIntegrityNoProductIsLostOrRepeated(t *testing.T) {
	service, _ := newService(t)
	filter := catalog.Filter{Category: model.CategoryDance}
	all := service.Find(filter)

	want := make(map[string]struct{}, len(all))
	for _, product := range all {
		want[product.ID] = struct{}{}
	}

	for _, size := range []int{1, 3, 5, 20} {
		pages, err := service.Pages(filter, size)
		if err != nil {
			t.Fatalf("Pages(size=%d) returned %v", size, err)
		}
		seen := map[string]int{}
		for _, page := range pages {
			for _, product := range body(page) {
				seen[product.ID]++
			}
		}
		for id := range want {
			switch seen[id] {
			case 1:
			case 0:
				t.Errorf("size %d: %s is on no page", size, id)
			default:
				t.Errorf("size %d: %s is on %d pages", size, id, seen[id])
			}
		}
		for id := range seen {
			if _, ok := want[id]; !ok {
				t.Errorf("size %d: %s is on a page but does not match the filter", size, id)
			}
		}
	}
}

func TestPageIntegrityPromoSlotSitsAtTheEnd(t *testing.T) {
	service, _ := newService(t)
	pages, err := service.Pages(catalog.Filter{Category: model.CategoryDance}, 5)
	if err != nil {
		t.Fatalf("Pages returned %v", err)
	}
	if len(pages) < 2 {
		t.Fatalf("the test needs at least two pages, got %d", len(pages))
	}
	for _, page := range pages {
		if page.PromoID != seed.PromoProductID {
			t.Errorf("page %d pushes %q, want %q", page.Index, page.PromoID, seed.PromoProductID)
		}
		last := page.Products[len(page.Products)-1]
		if last.ID != seed.PromoProductID {
			t.Errorf("page %d ends with %s, want the promo model %s", page.Index, last.ID, seed.PromoProductID)
		}
		if len(page.Products) != len(body(page))+1 {
			t.Errorf("page %d holds %d entries but %d in its body", page.Index, len(page.Products), len(body(page)))
		}
	}
}

func TestPageIntegrityFullPagesCarryTheirSize(t *testing.T) {
	service, _ := newService(t)
	const size = 5
	filter := catalog.Filter{Category: model.CategoryDance}
	matches := service.Count(filter)

	pages, err := service.Pages(filter, size)
	if err != nil {
		t.Fatalf("Pages returned %v", err)
	}
	for i, page := range pages {
		wantBody := size
		if i == len(pages)-1 {
			wantBody = matches - i*size
		}
		if got := len(body(page)); got != wantBody {
			t.Errorf("page %d holds %d matches in its body, want %d", page.Index, got, wantBody)
		}
	}
}

func TestPageIntegrityPagingDoesNotDisturbTheCatalogue(t *testing.T) {
	service, _ := newService(t)
	filter := catalog.Filter{Category: model.CategoryDance}

	before := service.Find(filter)
	if _, err := service.Pages(filter, 5); err != nil {
		t.Fatalf("Pages returned %v", err)
	}
	after := service.Find(filter)

	if len(before) != len(after) {
		t.Fatalf("the result changed from %d to %d products", len(before), len(after))
	}
	for i := range before {
		if before[i] != after[i] {
			t.Errorf("position %d changed from %s to %s", i, before[i].ID, after[i].ID)
		}
	}
}

func TestPageIntegrityOnePageIsNotDisturbedByTheNext(t *testing.T) {
	service, _ := newService(t)
	filter := catalog.Filter{Category: model.CategoryDance}
	const size = 5

	pages, err := service.Pages(filter, size)
	if err != nil {
		t.Fatalf("Pages returned %v", err)
	}
	if len(pages) < 3 {
		t.Fatalf("the test needs at least three pages, got %d", len(pages))
	}

	// Reading a page on its own has to give the same body as reading all pages
	// at once.
	for _, index := range []int{1, 2, 3, len(pages)} {
		single, err := service.Page(filter, size, index)
		if err != nil {
			t.Fatalf("Page(%d) returned %v", index, err)
		}
		batch := pages[index-1]
		if len(body(single)) != len(body(batch)) {
			t.Fatalf("page %d holds %d matches alone and %d in a batch",
				index, len(body(single)), len(body(batch)))
		}
		for i := range body(single) {
			if body(single)[i].ID != body(batch)[i].ID {
				t.Errorf("page %d position %d is %s alone and %s in a batch",
					index, i, body(single)[i].ID, body(batch)[i].ID)
			}
		}
	}
}

func TestPageIntegrityWithoutAPromoModel(t *testing.T) {
	service := newServiceWithoutPromo(t)
	filter := catalog.Filter{Category: model.CategoryDance}
	all := service.Find(filter)

	pages, err := service.Pages(filter, 5)
	if err != nil {
		t.Fatalf("Pages returned %v", err)
	}
	at := 0
	for _, page := range pages {
		if page.PromoID != "" {
			t.Errorf("page %d pushes %q even though the store pushes nothing", page.Index, page.PromoID)
		}
		for i, product := range page.Products {
			if product.ID != all[at].ID {
				t.Errorf("page %d position %d holds %s, want %s", page.Index, i, product.ID, all[at].ID)
			}
			at++
		}
	}
	if at != len(all) {
		t.Errorf("the pages hold %d matches, want %d", at, len(all))
	}
}

func TestPageIntegrityWhenThePromoModelIsInTheBody(t *testing.T) {
	service, _ := newService(t)
	// Every model of the promo brand fits on one page, and the promo model is one
	// of them, so the page must not repeat it.
	page, err := service.Page(catalog.Filter{BrandID: "B-UNITREE"}, 20, 1)
	if err != nil {
		t.Fatalf("Page returned %v", err)
	}
	if page.PromoID != "" {
		t.Errorf("PromoID = %q, want empty: the promo model is already in the body", page.PromoID)
	}
	if len(page.Products) != 8 {
		t.Fatalf("the page holds %d products, want 8", len(page.Products))
	}
	seen := 0
	for _, product := range page.Products {
		if product.ID == seed.PromoProductID {
			seen++
		}
	}
	if seen != 1 {
		t.Errorf("the promo model appears %d times on the page, want once", seen)
	}
}

func TestPageIntegrityOfASinglePageResult(t *testing.T) {
	service, _ := newService(t)
	filter := catalog.Filter{BrandID: "B-UBTECH"}
	all := service.Find(filter)

	pages, err := service.Pages(filter, 50)
	if err != nil {
		t.Fatalf("Pages returned %v", err)
	}
	if len(pages) != 1 {
		t.Fatalf("Pages returned %d pages, want 1", len(pages))
	}
	if got := len(body(pages[0])); got != len(all) {
		t.Fatalf("the only page holds %d matches, want %d", got, len(all))
	}
	for i := range all {
		if body(pages[0])[i].ID != all[i].ID {
			t.Errorf("position %d holds %s, want %s", i, body(pages[0])[i].ID, all[i].ID)
		}
	}
}

func TestPageIntegrityAcrossTheWholeCatalogue(t *testing.T) {
	service, _ := newService(t)
	filter := catalog.Filter{}
	all := service.Find(filter)

	pages, err := service.Pages(filter, catalog.DefaultPageSize)
	if err != nil {
		t.Fatalf("Pages returned %v", err)
	}

	at := 0
	for _, page := range pages {
		for i, product := range body(page) {
			if product.ID != all[at].ID {
				t.Fatalf("page %d position %d holds %s, want %s", page.Index, i, product.ID, all[at].ID)
			}
			at++
		}
	}
	if at != seed.Products {
		t.Fatalf("the pages hold %d products, want %d", at, seed.Products)
	}
}
