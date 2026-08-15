package seed_test

import (
	"testing"

	"robot4s/internal/model"
	"robot4s/internal/seed"
	"robot4s/internal/store"
)

func loaded(t *testing.T) *store.Store {
	t.Helper()
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("Load returned %v", err)
	}
	return st
}

func TestLoadFillsTheStore(t *testing.T) {
	st := loaded(t)
	if got := len(st.ListBrands()); got != seed.Brands {
		t.Errorf("the store carries %d brands, want %d", got, seed.Brands)
	}
	if got := len(st.ListProducts()); got != seed.Products {
		t.Errorf("the catalogue holds %d products, want %d", got, seed.Products)
	}
	if got := len(st.ListZones()); got != 7 {
		t.Errorf("the showroom has %d zones, want 7", got)
	}
	if got := len(st.ListUnits(store.UnitFilter{})); got != 22 {
		t.Errorf("the store holds %d robots, want 22", got)
	}
	if got := len(st.ListParts()); got != 7 {
		t.Errorf("the shelf holds %d part kinds, want 7", got)
	}
	if got := len(st.ListSlots(store.SlotFilter{})); got != 14 {
		t.Errorf("the timetable holds %d demos, want 14", got)
	}
}

func TestLoadIsIdempotent(t *testing.T) {
	st := loaded(t)
	if err := seed.Load(st); err != nil {
		t.Fatalf("the second Load returned %v", err)
	}
	if got := len(st.ListProducts()); got != seed.Products {
		t.Fatalf("the catalogue holds %d products after a second load, want %d", got, seed.Products)
	}
	if got := len(st.ListUnits(store.UnitFilter{})); got != 22 {
		t.Fatalf("the store holds %d robots after a second load, want 22", got)
	}
}

func TestTheStoreCarriesSeventyThreeBrands(t *testing.T) {
	brands := seed.BrandList()
	if len(brands) != 73 {
		t.Fatalf("BrandList returned %d brands, want 73", len(brands))
	}
	seen := map[string]struct{}{}
	for _, brand := range brands {
		if brand.ID == "" || brand.Name == "" {
			t.Errorf("brand %+v is incomplete", brand)
		}
		if brand.Tier <= 0 {
			t.Errorf("brand %s has tier %d", brand.ID, brand.Tier)
		}
		if _, dup := seen[brand.ID]; dup {
			t.Errorf("brand id %s appears twice", brand.ID)
		}
		seen[brand.ID] = struct{}{}
	}
}

func TestTheCatalogueHoldsElevenHundredOddProducts(t *testing.T) {
	products := seed.ProductList()
	if len(products) != 1104 {
		t.Fatalf("ProductList returned %d products, want 1104", len(products))
	}
	if len(products) < 1100 {
		t.Fatalf("the catalogue holds %d products, the store advertises more than 1100", len(products))
	}

	brands := map[string]struct{}{}
	for _, brand := range seed.BrandList() {
		brands[brand.ID] = struct{}{}
	}

	seen := map[string]struct{}{}
	for _, product := range products {
		if product.ID == "" || product.Name == "" {
			t.Errorf("product %+v is incomplete", product)
		}
		if _, dup := seen[product.ID]; dup {
			t.Errorf("product id %s appears twice", product.ID)
		}
		seen[product.ID] = struct{}{}
		if _, ok := brands[product.BrandID]; !ok {
			t.Errorf("%s belongs to the unknown brand %s", product.ID, product.BrandID)
		}
		if !model.KnownCategory(product.Category) {
			t.Errorf("%s is in the unknown scene %s", product.ID, product.Category)
		}
		if product.ListPriceFen <= 0 {
			t.Errorf("%s has a sticker price of %d", product.ID, product.ListPriceFen)
		}
		if product.Rentable() && product.DepositFen <= 0 {
			t.Errorf("%s is for rent but asks for no deposit", product.ID)
		}
		if !product.Rentable() && (product.DepositFen != 0 || product.InsurancePerDayFen != 0) {
			t.Errorf("%s is not for rent but carries rental figures: %+v", product.ID, product)
		}
	}
}

func TestEveryBrandHasProducts(t *testing.T) {
	counts := map[string]int{}
	for _, product := range seed.ProductList() {
		counts[product.BrandID]++
	}
	for _, brand := range seed.BrandList() {
		if counts[brand.ID] == 0 {
			t.Errorf("brand %s has no products", brand.ID)
		}
	}
}

func TestEverySceneHasProducts(t *testing.T) {
	counts := map[model.Category]int{}
	for _, product := range seed.ProductList() {
		counts[product.Category]++
	}
	for _, category := range model.Categories() {
		if counts[category] == 0 {
			t.Errorf("scene %s has no products", category)
		}
	}
}

func TestTheShowroomIsSixteenHundredSquareMetres(t *testing.T) {
	total := 0
	for _, zone := range seed.Zones() {
		total += zone.AreaSqm
	}
	if total != seed.ShowroomSqm {
		t.Fatalf("the zones add up to %d square metres, want %d", total, seed.ShowroomSqm)
	}
	if total != 1600 {
		t.Fatalf("the showroom is %d square metres, want 1600", total)
	}
}

func TestEveryZoneIsUsable(t *testing.T) {
	seenID := map[string]struct{}{}
	for _, zone := range seed.Zones() {
		if zone.ID == "" || zone.Name == "" {
			t.Errorf("zone %+v is incomplete", zone)
		}
		if _, dup := seenID[zone.ID]; dup {
			t.Errorf("zone id %s appears twice", zone.ID)
		}
		seenID[zone.ID] = struct{}{}
		if zone.AreaSqm <= 0 {
			t.Errorf("%s covers %d square metres", zone.ID, zone.AreaSqm)
		}
		if zone.OpenHours() <= 0 {
			t.Errorf("%s is never staffed: %02d:00-%02d:00", zone.ID, zone.OpenHour, zone.ShutHour)
		}
		if zone.Seats <= 0 {
			t.Errorf("%s seats nobody", zone.ID)
		}
		if !model.KnownCategory(zone.Category) {
			t.Errorf("%s runs the unknown scene %s", zone.ID, zone.Category)
		}
	}
}

func TestOneZoneIsUnderRenovationAndStillCarriesDemos(t *testing.T) {
	st := loaded(t)
	zone, err := st.Zone("Z-COOK")
	if err != nil {
		t.Fatalf("Zone returned %v", err)
	}
	if zone.Open() {
		t.Fatal("the wok station should be under renovation")
	}
	slots := st.ListSlots(store.SlotFilter{ZoneID: "Z-COOK", Date: seed.DemoDate})
	if len(slots) != 3 {
		t.Fatalf("the wok station carries %d demos, want 3", len(slots))
	}
	booked := 0
	for _, slot := range slots {
		booked += slot.Booked
	}
	if booked != 52 {
		t.Fatalf("the wok station demos hold %d visitors, want 52", booked)
	}
}

func TestTwoZonesAreClosed(t *testing.T) {
	open, closed := 0, 0
	for _, zone := range seed.Zones() {
		if zone.Open() {
			open++
			continue
		}
		closed++
	}
	if open != 5 || closed != 2 {
		t.Fatalf("%d zones are open and %d are closed, want 5 and 2", open, closed)
	}
}

func TestEveryRobotPointsAtAKnownModelAndZone(t *testing.T) {
	st := loaded(t)
	for _, unit := range st.ListUnits(store.UnitFilter{}) {
		if _, err := st.Product(unit.ProductID); err != nil {
			t.Errorf("%s points at the unknown model %s", unit.ID, unit.ProductID)
		}
		if unit.ZoneID == "" {
			if unit.State == model.UnitOnDisplay {
				t.Errorf("%s is on display without a zone", unit.ID)
			}
			continue
		}
		if unit.State != model.UnitOnDisplay {
			t.Errorf("%s is %s but stands in %s", unit.ID, unit.State, unit.ZoneID)
		}
		if _, err := st.Zone(unit.ZoneID); err != nil {
			t.Errorf("%s stands in the unknown zone %s", unit.ID, unit.ZoneID)
		}
	}
}

func TestRobotsOnDisplayMatchTheirZoneScene(t *testing.T) {
	st := loaded(t)
	for _, unit := range st.ListUnits(store.UnitFilter{State: model.UnitOnDisplay}) {
		product, err := st.Product(unit.ProductID)
		if err != nil {
			t.Fatalf("Product returned %v", err)
		}
		zone, err := st.Zone(unit.ZoneID)
		if err != nil {
			t.Fatalf("Zone returned %v", err)
		}
		if product.Category != zone.Category {
			t.Errorf("%s is a %s model but stands in %s, which runs %s",
				unit.ID, product.Category, zone.ID, zone.Category)
		}
	}
}

func TestTheShelfIsStocked(t *testing.T) {
	total := 0
	seen := map[string]struct{}{}
	for _, part := range seed.Parts() {
		if part.ID == "" || part.Name == "" {
			t.Errorf("part %+v is incomplete", part)
		}
		if _, dup := seen[part.ID]; dup {
			t.Errorf("part id %s appears twice", part.ID)
		}
		seen[part.ID] = struct{}{}
		if part.OnShelf <= 0 {
			t.Errorf("%s holds %d on the shelf", part.ID, part.OnShelf)
		}
		if part.Reserved != 0 {
			t.Errorf("%s starts with %d reserved", part.ID, part.Reserved)
		}
		if part.PriceFen <= 0 {
			t.Errorf("%s costs %d", part.ID, part.PriceFen)
		}
		total += part.OnShelf
	}
	if total != 40 {
		t.Fatalf("the shelf holds %d parts, want 40", total)
	}
}

func TestEveryDemoPointsAtAKnownZoneAndModel(t *testing.T) {
	st := loaded(t)
	for _, slot := range st.ListSlots(store.SlotFilter{}) {
		zone, err := st.Zone(slot.ZoneID)
		if err != nil {
			t.Errorf("%s runs in the unknown zone %s", slot.ID, slot.ZoneID)
			continue
		}
		product, err := st.Product(slot.ProductID)
		if err != nil {
			t.Errorf("%s shows the unknown model %s", slot.ID, slot.ProductID)
			continue
		}
		if product.Category != zone.Category {
			t.Errorf("%s shows a %s model in %s, which runs %s",
				slot.ID, product.Category, zone.ID, zone.Category)
		}
		if slot.Title == "" {
			t.Errorf("%s carries no title", slot.ID)
		}
		if slot.Booked < 0 || slot.Booked > zone.Seats {
			t.Errorf("%s holds %d visitors of %d seats", slot.ID, slot.Booked, zone.Seats)
		}
		if slot.StartHour < zone.OpenHour || slot.StartHour >= zone.ShutHour {
			t.Errorf("%s starts at %02d:00 but %s is staffed %02d:00-%02d:00",
				slot.ID, slot.StartHour, zone.ID, zone.OpenHour, zone.ShutHour)
		}
	}
}

func TestTheSeededDayHoldsThreeHundredAndEightyVisitors(t *testing.T) {
	st := loaded(t)
	booked := 0
	for _, slot := range st.ListSlots(store.SlotFilter{Date: seed.DemoDate}) {
		booked += slot.Booked
	}
	if booked != 380 {
		t.Fatalf("the seeded day holds %d visitors, want 380", booked)
	}
}

func TestThePromoModelIsInTheCatalogue(t *testing.T) {
	st := loaded(t)
	product, err := st.Product(seed.PromoProductID)
	if err != nil {
		t.Fatalf("the promo model is not in the catalogue: %v", err)
	}
	if !product.Rentable() {
		t.Fatalf("the promo model %s is not for rent", product.ID)
	}
}
