// Package catalog browses the 73 brands and the eleven hundred odd products the
// store carries.
//
// The showroom terminals page through the catalogue, and every page carries the
// promo slot of the week at its end, so a visitor sees this week's headline
// robot no matter which page is on screen.
package catalog

import (
	"fmt"
	"sort"
	"strings"

	"robot4s/internal/errs"
	"robot4s/internal/model"
	"robot4s/internal/store"
)

// DefaultPageSize is the page size the showroom terminals use.
const DefaultPageSize = 20

// Filter narrows a catalogue listing.
type Filter struct {
	BrandID  string         `json:"brand_id,omitempty"`
	Category model.Category `json:"category,omitempty"`
	// Query matches against the product name, case insensitively.
	Query string `json:"query,omitempty"`
	// RentableOnly keeps only the models that can be rented.
	RentableOnly bool `json:"rentable_only,omitempty"`
	// MaxPriceFen keeps only the models at or below this sticker price. Zero
	// means no bound.
	MaxPriceFen int `json:"max_price_fen,omitempty"`
}

func (f Filter) matches(product model.Product) bool {
	if f.BrandID != "" && product.BrandID != f.BrandID {
		return false
	}
	if f.Category != "" && product.Category != f.Category {
		return false
	}
	if f.RentableOnly && !product.Rentable() {
		return false
	}
	if f.MaxPriceFen > 0 && product.ListPriceFen > f.MaxPriceFen {
		return false
	}
	if f.Query != "" && !strings.Contains(strings.ToLower(product.Name), strings.ToLower(f.Query)) {
		return false
	}
	return true
}

// Page is one screen of a catalogue listing.
type Page struct {
	// Index is the one based page number.
	Index int `json:"index"`
	// Products are the models on this page, the promo slot included at the end.
	Products []model.Product `json:"products"`
	// PromoID is the model the promo slot of this page shows, empty when the
	// promo model is already part of the page body.
	PromoID string `json:"promo_id,omitempty"`
}

// Service browses the catalogue.
type Service struct {
	store *store.Store
	// promoID is the model the store pushes this week.
	promoID string
}

// New builds a catalogue service. promoID may be empty.
func New(st *store.Store, promoID string) *Service {
	return &Service{store: st, promoID: promoID}
}

// PromoID returns the model the store pushes this week.
func (s *Service) PromoID() string { return s.promoID }

// Brands returns every brand, the front row first.
func (s *Service) Brands() []model.Brand {
	brands := s.store.ListBrands()
	sort.SliceStable(brands, func(i, j int) bool {
		if brands[i].Tier != brands[j].Tier {
			return brands[i].Tier < brands[j].Tier
		}
		return brands[i].ID < brands[j].ID
	})
	return brands
}

// Find returns the products that match the filter, sorted by identifier.
//
// The returned slice is freshly built on every call, so a caller may sort or
// reslice it without disturbing the store or another caller.
func (s *Service) Find(filter Filter) []model.Product {
	all := s.store.ListProducts()
	out := make([]model.Product, 0, len(all))
	for _, product := range all {
		if filter.matches(product) {
			out = append(out, product)
		}
	}
	return out
}

// Count returns how many products match the filter.
func (s *Service) Count(filter Filter) int {
	return len(s.Find(filter))
}

// Pages splits the matching products into pages of size and hangs the promo
// slot of the week at the end of every page.
//
// The promo model is skipped on a page that already shows it in its body, so no
// page ever lists the same model twice. Every page owns its own list: paging
// never changes what another page holds and never changes the catalogue itself.
func (s *Service) Pages(filter Filter, size int) ([]Page, error) {
	if size <= 0 {
		return nil, fmt.Errorf("pages: size must be positive: %w", errs.ErrInvalid)
	}

	items := s.Find(filter)
	promo, hasPromo := s.promo()

	pages := make([]Page, 0, len(items)/size+1)
	for start := 0; start < len(items); start += size {
		end := start + size
		if end > len(items) {
			end = len(items)
		}

		// Copy the body onto its own slice. Find hands out one shared view of
		// the catalogue, so appending the promo slot to a reslice of it would
		// write back into the array and clobber the first item of the next page.
		body := make([]model.Product, end-start)
		copy(body, items[start:end])

		page := Page{Index: len(pages) + 1}
		// Hang the promo slot at the end, unless the page already lists the
		// promo model in its body: a page never shows the same model twice.
		if hasPromo && !bodyLists(body, promo.ID) {
			page.PromoID = promo.ID
			body = append(body, promo)
		}
		page.Products = body
		pages = append(pages, page)
	}
	return pages, nil
}

// bodyLists reports whether the page body already holds the model id.
func bodyLists(body []model.Product, id string) bool {
	for _, product := range body {
		if product.ID == id {
			return true
		}
	}
	return false
}

// Page returns one page of a catalogue listing.
func (s *Service) Page(filter Filter, size, index int) (Page, error) {
	pages, err := s.Pages(filter, size)
	if err != nil {
		return Page{}, err
	}
	if index < 1 || index > len(pages) {
		return Page{}, fmt.Errorf("page %d of %d: %w", index, len(pages), errs.ErrNotFound)
	}
	return pages[index-1], nil
}

// promo returns the model the store pushes this week.
func (s *Service) promo() (model.Product, bool) {
	if s.promoID == "" {
		return model.Product{}, false
	}
	product, err := s.store.Product(s.promoID)
	if err != nil {
		return model.Product{}, false
	}
	return product, true
}

// BrandRow is one brand with the size of its catalogue.
type BrandRow struct {
	BrandID  string `json:"brand_id"`
	Name     string `json:"name"`
	Tier     int    `json:"tier"`
	Products int    `json:"products"`
	// RentableProducts counts the models of the brand that can be rented.
	RentableProducts int `json:"rentable_products"`
	// CheapestFen is the lowest sticker price of the brand, in fen.
	CheapestFen int `json:"cheapest_fen"`
}

// ByBrand breaks the catalogue down by brand, the front row first.
func (s *Service) ByBrand() []BrandRow {
	rows := map[string]*BrandRow{}
	for _, brand := range s.store.ListBrands() {
		rows[brand.ID] = &BrandRow{BrandID: brand.ID, Name: brand.Name, Tier: brand.Tier}
	}
	for _, product := range s.store.ListProducts() {
		row, ok := rows[product.BrandID]
		if !ok {
			continue
		}
		row.Products++
		if product.Rentable() {
			row.RentableProducts++
		}
		if row.CheapestFen == 0 || product.ListPriceFen < row.CheapestFen {
			row.CheapestFen = product.ListPriceFen
		}
	}

	out := make([]BrandRow, 0, len(rows))
	for _, row := range rows {
		out = append(out, *row)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Tier != out[j].Tier {
			return out[i].Tier < out[j].Tier
		}
		return out[i].BrandID < out[j].BrandID
	})
	return out
}

// CategoryRow is one demo scene with the size of its catalogue.
type CategoryRow struct {
	Category model.Category `json:"category"`
	Products int            `json:"products"`
	Brands   int            `json:"brands"`
}

// ByCategory breaks the catalogue down by demo scene, in display order.
func (s *Service) ByCategory() []CategoryRow {
	counts := map[model.Category]int{}
	brands := map[model.Category]map[string]struct{}{}
	for _, product := range s.store.ListProducts() {
		counts[product.Category]++
		if brands[product.Category] == nil {
			brands[product.Category] = map[string]struct{}{}
		}
		brands[product.Category][product.BrandID] = struct{}{}
	}

	out := make([]CategoryRow, 0, len(model.Categories()))
	for _, category := range model.Categories() {
		out = append(out, CategoryRow{
			Category: category,
			Products: counts[category],
			Brands:   len(brands[category]),
		})
	}
	return out
}
