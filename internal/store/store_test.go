package store_test

import (
	"errors"
	"fmt"
	"sync"
	"testing"

	"robot4s/internal/errs"
	"robot4s/internal/model"
	"robot4s/internal/store"
)

func newStore(t *testing.T) *store.Store {
	t.Helper()
	st := store.New()
	if err := st.PutBrand(model.Brand{ID: "B-UNITREE", Name: "宇树科技", Tier: 1}); err != nil {
		t.Fatalf("put brand: %v", err)
	}
	if err := st.PutProduct(model.Product{
		ID: "P-1", BrandID: "B-UNITREE", Name: "机器狗", Category: model.CategoryCompanion,
		ListPriceFen: 998_000, DailyRentFen: 19_900, DepositFen: 200_000, Serviceable: true,
	}); err != nil {
		t.Fatalf("put product: %v", err)
	}
	if err := st.PutZone(model.Zone{
		ID: "Z-DOG", Name: "陪伴机器狗互动区", AreaSqm: 260,
		Category: model.CategoryCompanion, Status: model.ZoneOpen,
		OpenHour: 9, ShutHour: 18, Seats: 40,
	}); err != nil {
		t.Fatalf("put zone: %v", err)
	}
	if err := st.PutUnit(&model.Unit{ID: "U-1", ProductID: "P-1", Serial: "SN-1", State: model.UnitInStock}); err != nil {
		t.Fatalf("put unit: %v", err)
	}
	if err := st.PutPart(model.Part{ID: "SP-JOINT", Name: "关节模组", PriceFen: 128_000, OnShelf: 3}); err != nil {
		t.Fatalf("put part: %v", err)
	}
	return st
}

func TestBrandLifecycle(t *testing.T) {
	st := newStore(t)
	brand, err := st.Brand("B-UNITREE")
	if err != nil {
		t.Fatalf("Brand returned %v", err)
	}
	if brand.Name != "宇树科技" {
		t.Fatalf("name = %q", brand.Name)
	}
	if _, err := st.Brand("B-NOPE"); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("missing brand returned %v, want ErrNotFound", err)
	}
	if err := st.PutBrand(model.Brand{}); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("PutBrand without an id returned %v, want ErrInvalid", err)
	}
}

func TestListBrandsIsSorted(t *testing.T) {
	st := store.New()
	for _, id := range []string{"B-C", "B-A", "B-B"} {
		if err := st.PutBrand(model.Brand{ID: id}); err != nil {
			t.Fatalf("put brand %s: %v", id, err)
		}
	}
	brands := st.ListBrands()
	want := []string{"B-A", "B-B", "B-C"}
	if len(brands) != len(want) {
		t.Fatalf("ListBrands returned %d brands, want %d", len(brands), len(want))
	}
	for i := range want {
		if brands[i].ID != want[i] {
			t.Fatalf("order = %v, want %v", brands, want)
		}
	}
}

func TestPutProductRequiresBrand(t *testing.T) {
	st := store.New()
	if err := st.PutProduct(model.Product{}); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("PutProduct without an id returned %v, want ErrInvalid", err)
	}
	if err := st.PutProduct(model.Product{ID: "P-1"}); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("PutProduct without a brand returned %v, want ErrInvalid", err)
	}
}

func TestPutProductOverwrites(t *testing.T) {
	st := newStore(t)
	if err := st.PutProduct(model.Product{ID: "P-1", BrandID: "B-UNITREE", Name: "改名后"}); err != nil {
		t.Fatalf("PutProduct returned %v", err)
	}
	product, err := st.Product("P-1")
	if err != nil {
		t.Fatalf("Product returned %v", err)
	}
	if product.Name != "改名后" {
		t.Fatalf("name = %q", product.Name)
	}
	if len(st.ListProducts()) != 1 {
		t.Fatal("overwriting a product should not add a second record")
	}
}

func TestUnitStoredAsClone(t *testing.T) {
	st := newStore(t)
	unit := &model.Unit{ID: "U-2", ProductID: "P-1", Serial: "SN-2", State: model.UnitInStock}
	if err := st.PutUnit(unit); err != nil {
		t.Fatalf("PutUnit returned %v", err)
	}

	unit.State = model.UnitRetired

	stored, err := st.Unit("U-2")
	if err != nil {
		t.Fatalf("Unit returned %v", err)
	}
	if stored.State != model.UnitInStock {
		t.Fatalf("the store kept the caller's pointer: state = %s", stored.State)
	}

	stored.State = model.UnitRetired
	again, err := st.Unit("U-2")
	if err != nil {
		t.Fatalf("Unit returned %v", err)
	}
	if again.State != model.UnitInStock {
		t.Fatalf("a read handed out the stored pointer: state = %s", again.State)
	}
}

func TestPutUnitValidates(t *testing.T) {
	st := newStore(t)
	if err := st.PutUnit(nil); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("PutUnit(nil) returned %v, want ErrInvalid", err)
	}
	if err := st.PutUnit(&model.Unit{}); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("PutUnit without an id returned %v, want ErrInvalid", err)
	}
	if err := st.PutUnit(&model.Unit{ID: "U-9", State: "flying"}); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("PutUnit with a bad state returned %v, want ErrInvalid", err)
	}
}

func TestListUnitsFilters(t *testing.T) {
	st := store.New()
	units := []*model.Unit{
		{ID: "U-3", ProductID: "P-1", State: model.UnitOnDisplay, ZoneID: "Z-DOG"},
		{ID: "U-1", ProductID: "P-1", State: model.UnitInStock},
		{ID: "U-2", ProductID: "P-2", State: model.UnitOnDisplay, ZoneID: "Z-DANCE"},
	}
	for _, unit := range units {
		if err := st.PutUnit(unit); err != nil {
			t.Fatalf("put unit %s: %v", unit.ID, err)
		}
	}

	all := st.ListUnits(store.UnitFilter{})
	if len(all) != 3 || all[0].ID != "U-1" {
		t.Fatalf("unfiltered list = %d units, first %s", len(all), all[0].ID)
	}

	cases := []struct {
		name   string
		filter store.UnitFilter
		want   int
	}{
		{"by product", store.UnitFilter{ProductID: "P-1"}, 2},
		{"by zone", store.UnitFilter{ZoneID: "Z-DOG"}, 1},
		{"by state", store.UnitFilter{State: model.UnitOnDisplay}, 2},
		{"by state and zone", store.UnitFilter{State: model.UnitOnDisplay, ZoneID: "Z-DANCE"}, 1},
		{"no match", store.UnitFilter{State: model.UnitRetired}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := len(st.ListUnits(tc.filter)); got != tc.want {
				t.Fatalf("filter %+v returned %d units, want %d", tc.filter, got, tc.want)
			}
		})
	}
}

func TestSetUnitState(t *testing.T) {
	st := newStore(t)
	if err := st.SetUnitState("U-1", model.UnitOnDisplay, "Z-DOG"); err != nil {
		t.Fatalf("SetUnitState returned %v", err)
	}
	unit, err := st.Unit("U-1")
	if err != nil {
		t.Fatalf("Unit returned %v", err)
	}
	if unit.State != model.UnitOnDisplay || unit.ZoneID != "Z-DOG" {
		t.Fatalf("unit = %+v", unit)
	}

	if err := st.SetUnitState("U-1", model.UnitInStock, ""); err != nil {
		t.Fatalf("SetUnitState returned %v", err)
	}
	unit, _ = st.Unit("U-1")
	if unit.ZoneID != "" {
		t.Fatalf("leaving the floor should clear the zone: %+v", unit)
	}

	if err := st.SetUnitState("U-NOPE", model.UnitInStock, ""); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("SetUnitState of an unknown unit returned %v, want ErrNotFound", err)
	}
	if err := st.SetUnitState("U-1", "flying", ""); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("SetUnitState with a bad state returned %v, want ErrInvalid", err)
	}
}

func TestZoneLifecycle(t *testing.T) {
	st := newStore(t)
	zone, err := st.Zone("Z-DOG")
	if err != nil {
		t.Fatalf("Zone returned %v", err)
	}
	if zone.AreaSqm != 260 {
		t.Fatalf("area = %d", zone.AreaSqm)
	}
	if _, err := st.Zone("Z-NOPE"); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("missing zone returned %v, want ErrNotFound", err)
	}
	if err := st.PutZone(model.Zone{}); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("PutZone without an id returned %v, want ErrInvalid", err)
	}
}

func TestSlotLifecycle(t *testing.T) {
	st := newStore(t)
	slot := &model.DemoSlot{ID: "S-1", ZoneID: "Z-DOG", ProductID: "P-1", Date: "2026-04-18", StartHour: 10}
	if err := st.PutSlot(slot); err != nil {
		t.Fatalf("PutSlot returned %v", err)
	}
	slot.Booked = 99
	stored, err := st.Slot("S-1")
	if err != nil {
		t.Fatalf("Slot returned %v", err)
	}
	if stored.Booked != 0 {
		t.Fatalf("the store kept the caller's pointer: booked = %d", stored.Booked)
	}
	if err := st.DeleteSlot("S-1"); err != nil {
		t.Fatalf("DeleteSlot returned %v", err)
	}
	if _, err := st.Slot("S-1"); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("the slot survived deletion: %v", err)
	}
	if err := st.DeleteSlot("S-1"); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("deleting twice returned %v, want ErrNotFound", err)
	}
	if err := st.PutSlot(nil); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("PutSlot(nil) returned %v, want ErrInvalid", err)
	}
}

func TestListSlotsIsSortedAndFiltered(t *testing.T) {
	st := store.New()
	slots := []*model.DemoSlot{
		{ID: "S-3", ZoneID: "Z-B", ProductID: "P-1", Date: "2026-04-18", StartHour: 15},
		{ID: "S-1", ZoneID: "Z-A", ProductID: "P-1", Date: "2026-04-18", StartHour: 10},
		{ID: "S-2", ZoneID: "Z-A", ProductID: "P-2", Date: "2026-04-17", StartHour: 12},
	}
	for _, slot := range slots {
		if err := st.PutSlot(slot); err != nil {
			t.Fatalf("put slot %s: %v", slot.ID, err)
		}
	}
	all := st.ListSlots(store.SlotFilter{})
	want := []string{"S-2", "S-1", "S-3"}
	if len(all) != len(want) {
		t.Fatalf("ListSlots returned %d slots, want %d", len(all), len(want))
	}
	for i := range want {
		if all[i].ID != want[i] {
			t.Fatalf("order = %v, want %v", all, want)
		}
	}

	cases := []struct {
		name   string
		filter store.SlotFilter
		want   int
	}{
		{"by zone", store.SlotFilter{ZoneID: "Z-A"}, 2},
		{"by product", store.SlotFilter{ProductID: "P-2"}, 1},
		{"by date", store.SlotFilter{Date: "2026-04-18"}, 2},
		{"by zone and date", store.SlotFilter{ZoneID: "Z-A", Date: "2026-04-18"}, 1},
		{"no match", store.SlotFilter{ZoneID: "Z-C"}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := len(st.ListSlots(tc.filter)); got != tc.want {
				t.Fatalf("filter %+v returned %d slots, want %d", tc.filter, got, tc.want)
			}
		})
	}
}

func TestRentalLifecycle(t *testing.T) {
	st := newStore(t)
	rental := &model.Rental{ID: "R-1", UnitID: "U-1", Customer: "wang", State: model.RentalOut}
	if err := st.PutRental(rental); err != nil {
		t.Fatalf("PutRental returned %v", err)
	}
	rental.Customer = "mutated"
	stored, err := st.Rental("R-1")
	if err != nil {
		t.Fatalf("Rental returned %v", err)
	}
	if stored.Customer != "wang" {
		t.Fatalf("the store kept the caller's pointer: customer = %s", stored.Customer)
	}
	if got := len(st.ListRentals("U-1")); got != 1 {
		t.Fatalf("ListRentals(U-1) returned %d orders, want 1", got)
	}
	if got := len(st.ListRentals("U-9")); got != 0 {
		t.Fatalf("ListRentals(U-9) returned %d orders, want 0", got)
	}
	if _, err := st.Rental("R-9"); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("missing rental returned %v, want ErrNotFound", err)
	}
	if err := st.PutRental(nil); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("PutRental(nil) returned %v, want ErrInvalid", err)
	}
}

func TestTicketLifecycle(t *testing.T) {
	st := newStore(t)
	ticket := &model.Ticket{ID: "W-1", UnitID: "U-1", PartIDs: []string{"SP-JOINT"}, State: model.TicketReceived}
	if err := st.PutTicket(ticket); err != nil {
		t.Fatalf("PutTicket returned %v", err)
	}
	ticket.PartIDs[0] = "SP-WOK"
	stored, err := st.Ticket("W-1")
	if err != nil {
		t.Fatalf("Ticket returned %v", err)
	}
	if stored.PartIDs[0] != "SP-JOINT" {
		t.Fatalf("the store shares the part list: %v", stored.PartIDs)
	}
	if got := len(st.ListTickets("")); got != 1 {
		t.Fatalf("ListTickets returned %d tickets, want 1", got)
	}
	if err := st.PutTicket(nil); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("PutTicket(nil) returned %v, want ErrInvalid", err)
	}
}

func TestSequences(t *testing.T) {
	st := store.New()
	for _, want := range []string{"R-000001", "R-000002"} {
		if got := st.NextRentalID(); got != want {
			t.Fatalf("NextRentalID = %q, want %q", got, want)
		}
	}
	for _, want := range []string{"W-000001", "W-000002"} {
		if got := st.NextTicketID(); got != want {
			t.Fatalf("NextTicketID = %q, want %q", got, want)
		}
	}
}

func TestSequencesAreUniqueUnderConcurrency(t *testing.T) {
	st := store.New()
	const workers = 8
	const perWorker = 40

	var mu sync.Mutex
	seen := map[string]struct{}{}
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < perWorker; j++ {
				id := st.NextTicketID()
				mu.Lock()
				seen[id] = struct{}{}
				mu.Unlock()
			}
		}()
	}
	wg.Wait()
	if len(seen) != workers*perWorker {
		t.Fatalf("handed out %d unique ids, want %d", len(seen), workers*perWorker)
	}
}

func TestPutPartValidates(t *testing.T) {
	st := store.New()
	if err := st.PutPart(model.Part{}); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("PutPart without an id returned %v, want ErrInvalid", err)
	}
	if err := st.PutPart(model.Part{ID: "SP-1", OnShelf: -1}); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("PutPart with a negative shelf returned %v, want ErrInvalid", err)
	}
}

func TestReservePartsIsAllOrNothing(t *testing.T) {
	st := newStore(t)
	if err := st.PutPart(model.Part{ID: "SP-WOK", Name: "炒锅内胆", PriceFen: 22_000, OnShelf: 1}); err != nil {
		t.Fatalf("PutPart returned %v", err)
	}

	if err := st.ReserveParts([]string{"SP-JOINT", "SP-WOK"}); err != nil {
		t.Fatalf("ReserveParts returned %v", err)
	}
	joint, _ := st.Part("SP-JOINT")
	wok, _ := st.Part("SP-WOK")
	if joint.Reserved != 1 || wok.Reserved != 1 {
		t.Fatalf("reserved = %d and %d, want 1 and 1", joint.Reserved, wok.Reserved)
	}

	// The wok liner is the last one, so the whole reservation has to fail.
	if err := st.ReserveParts([]string{"SP-JOINT", "SP-WOK"}); !errors.Is(err, errs.ErrOutOfStock) {
		t.Fatalf("ReserveParts returned %v, want ErrOutOfStock", err)
	}
	joint, _ = st.Part("SP-JOINT")
	if joint.Reserved != 1 {
		t.Fatalf("a failed reservation still held the joint: reserved = %d", joint.Reserved)
	}

	if err := st.ReserveParts([]string{"SP-NOPE"}); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("ReserveParts of an unknown part returned %v, want ErrNotFound", err)
	}
}

func TestReleaseParts(t *testing.T) {
	st := newStore(t)
	if err := st.ReserveParts([]string{"SP-JOINT"}); err != nil {
		t.Fatalf("ReserveParts returned %v", err)
	}
	if err := st.ReleaseParts([]string{"SP-JOINT"}); err != nil {
		t.Fatalf("ReleaseParts returned %v", err)
	}
	part, _ := st.Part("SP-JOINT")
	if part.Reserved != 0 || part.OnShelf != 3 {
		t.Fatalf("part = %+v, want nothing reserved and three on the shelf", part)
	}
	if err := st.ReleaseParts([]string{"SP-JOINT"}); err != nil {
		t.Fatalf("releasing twice returned %v", err)
	}
	part, _ = st.Part("SP-JOINT")
	if part.Reserved != 0 {
		t.Fatalf("reserved = %d, want 0", part.Reserved)
	}
	if err := st.ReleaseParts([]string{"SP-NOPE"}); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("ReleaseParts of an unknown part returned %v, want ErrNotFound", err)
	}
}

func TestConsumeAndRestoreParts(t *testing.T) {
	st := newStore(t)
	if err := st.ReserveParts([]string{"SP-JOINT"}); err != nil {
		t.Fatalf("ReserveParts returned %v", err)
	}
	if err := st.ConsumeParts([]string{"SP-JOINT"}); err != nil {
		t.Fatalf("ConsumeParts returned %v", err)
	}
	part, _ := st.Part("SP-JOINT")
	if part.OnShelf != 2 || part.Reserved != 0 {
		t.Fatalf("part = %+v, want two on the shelf and nothing reserved", part)
	}

	if err := st.RestoreParts([]string{"SP-JOINT"}); err != nil {
		t.Fatalf("RestoreParts returned %v", err)
	}
	part, _ = st.Part("SP-JOINT")
	if part.OnShelf != 3 || part.Reserved != 1 {
		t.Fatalf("part = %+v, want three on the shelf and one reserved", part)
	}
}

func TestConsumePartsNeedsAReservation(t *testing.T) {
	st := newStore(t)
	if err := st.ConsumeParts([]string{"SP-JOINT"}); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("ConsumeParts without a reservation returned %v, want ErrInvalid", err)
	}
	part, _ := st.Part("SP-JOINT")
	if part.OnShelf != 3 {
		t.Fatalf("a failed consume changed the shelf: %+v", part)
	}
	if err := st.ConsumeParts([]string{"SP-NOPE"}); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("ConsumeParts of an unknown part returned %v, want ErrNotFound", err)
	}
}

func TestConcurrentReadsAndWrites(t *testing.T) {
	st := newStore(t)
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(worker int) {
			defer wg.Done()
			for j := 0; j < 40; j++ {
				id := fmt.Sprintf("U-%d-%d", worker, j)
				if err := st.PutUnit(&model.Unit{ID: id, ProductID: "P-1", State: model.UnitInStock}); err != nil {
					t.Errorf("PutUnit returned %v", err)
					return
				}
				_ = st.ListUnits(store.UnitFilter{State: model.UnitInStock})
				if _, err := st.Product("P-1"); err != nil {
					t.Errorf("Product returned %v", err)
					return
				}
			}
		}(i)
	}
	wg.Wait()
	if got := len(st.ListUnits(store.UnitFilter{})); got != 8*40+1 {
		t.Fatalf("the store holds %d units, want %d", got, 8*40+1)
	}
}
