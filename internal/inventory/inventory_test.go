package inventory_test

import (
	"errors"
	"testing"

	"robot4s/internal/errs"
	"robot4s/internal/inventory"
	"robot4s/internal/model"
	"robot4s/internal/seed"
	"robot4s/internal/store"
)

func newService(t *testing.T) (*inventory.Service, *store.Store) {
	t.Helper()
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load the demo data set: %v", err)
	}
	return inventory.New(st), st
}

func TestUnitLookup(t *testing.T) {
	service, _ := newService(t)
	unit, err := service.Unit("U-0001")
	if err != nil {
		t.Fatalf("Unit returned %v", err)
	}
	if unit.Serial != "SN-DANCE-001" {
		t.Fatalf("Serial = %q", unit.Serial)
	}
	if _, err := service.Unit("U-NOPE"); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("Unit of an unknown robot returned %v, want ErrNotFound", err)
	}
}

func TestUnitsFilters(t *testing.T) {
	service, _ := newService(t)
	if got := len(service.Units(store.UnitFilter{})); got != 22 {
		t.Fatalf("the store holds %d robots, want 22", got)
	}
	if got := len(service.Units(store.UnitFilter{State: model.UnitOnDisplay})); got != 11 {
		t.Fatalf("%d robots are on display, want 11", got)
	}
	if got := len(service.Units(store.UnitFilter{ZoneID: "Z-DANCE"})); got != 3 {
		t.Fatalf("the dance stage holds %d robots, want 3", got)
	}
	if got := len(service.Units(store.UnitFilter{ProductID: "P-UNITREE-01"})); got != 2 {
		t.Fatalf("P-UNITREE-01 has %d robots, want 2", got)
	}
}

func TestDisplayPutsARobotOnTheFloor(t *testing.T) {
	service, st := newService(t)
	unit, err := service.Display("U-0005", "Z-DOG")
	if err != nil {
		t.Fatalf("Display returned %v", err)
	}
	if unit.State != model.UnitOnDisplay || unit.ZoneID != "Z-DOG" {
		t.Fatalf("unit = %+v", unit)
	}
	stored, err := st.Unit("U-0005")
	if err != nil {
		t.Fatalf("Unit returned %v", err)
	}
	if stored.ZoneID != "Z-DOG" {
		t.Fatalf("the store holds %+v", stored)
	}
}

func TestDisplayValidates(t *testing.T) {
	cases := []struct {
		name   string
		unitID string
		zoneID string
		want   error
	}{
		{"unknown robot", "U-NOPE", "Z-DOG", errs.ErrNotFound},
		{"unknown zone", "U-0005", "Z-NOPE", errs.ErrNotFound},
		{"zone under renovation", "U-0008", "Z-COOK", errs.ErrClosed},
		{"wrong scene", "U-0005", "Z-DANCE", errs.ErrInvalid},
		{"robot is rented out", "U-0017", "Z-ARM", errs.ErrUnavailable},
		{"robot is on the bench", "U-0010", "Z-ARM", errs.ErrUnavailable},
		{"robot is off the books", "U-0022", "Z-ARM", errs.ErrUnavailable},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			service, _ := newService(t)
			if _, err := service.Display(tc.unitID, tc.zoneID); !errors.Is(err, tc.want) {
				t.Fatalf("Display returned %v, want %v", err, tc.want)
			}
		})
	}
}

func TestDisplayMovesBetweenZonesOfTheSameScene(t *testing.T) {
	service, _ := newService(t)
	// U-0001 already stands on the dance stage; putting it there again is fine.
	if _, err := service.Display("U-0001", "Z-DANCE"); err != nil {
		t.Fatalf("Display returned %v", err)
	}
}

func TestStockTakesARobotOffTheFloor(t *testing.T) {
	service, _ := newService(t)
	unit, err := service.Stock("U-0001")
	if err != nil {
		t.Fatalf("Stock returned %v", err)
	}
	if unit.State != model.UnitInStock {
		t.Fatalf("State = %s, want in_stock", unit.State)
	}
	if unit.ZoneID != "" {
		t.Fatalf("ZoneID = %q, want empty", unit.ZoneID)
	}
}

func TestStockValidates(t *testing.T) {
	service, _ := newService(t)
	if _, err := service.Stock("U-NOPE"); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("Stock of an unknown robot returned %v, want ErrNotFound", err)
	}
	for _, unitID := range []string{"U-0017", "U-0010", "U-0022"} {
		if _, err := service.Stock(unitID); !errors.Is(err, errs.ErrUnavailable) {
			t.Fatalf("Stock(%s) returned %v, want ErrUnavailable", unitID, err)
		}
	}
}

func TestCountsCoverEveryState(t *testing.T) {
	service, _ := newService(t)
	rows := service.Counts()
	want := map[model.UnitState]int{
		model.UnitOnDisplay: 11,
		model.UnitInStock:   8,
		model.UnitRentedOut: 1,
		model.UnitInRepair:  1,
		model.UnitRetired:   1,
	}
	if len(rows) != len(want) {
		t.Fatalf("Counts returned %d rows, want %d", len(rows), len(want))
	}
	total := 0
	for _, row := range rows {
		if got, ok := want[row.State]; !ok || row.Units != got {
			t.Errorf("state %s = %d robots, want %d", row.State, row.Units, want[row.State])
		}
		total += row.Units
	}
	if total != 22 {
		t.Fatalf("the states add up to %d robots, want 22", total)
	}
	if rows[0].State != model.UnitOnDisplay {
		t.Fatalf("the first row is %s, want on_display", rows[0].State)
	}
}

func TestAvailability(t *testing.T) {
	service, _ := newService(t)
	out, err := service.Availability("P-UNITREE-01")
	if err != nil {
		t.Fatalf("Availability returned %v", err)
	}
	if out.Total != 2 {
		t.Fatalf("Total = %d, want 2", out.Total)
	}
	if out.OnDisplay != 1 || out.InStock != 1 {
		t.Fatalf("on display = %d, in stock = %d, want 1 and 1", out.OnDisplay, out.InStock)
	}
	if out.Name != "宇树 Go2 陪伴机器狗" {
		t.Fatalf("Name = %q", out.Name)
	}

	if _, err := service.Availability("P-NOPE"); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("Availability of an unknown model returned %v, want ErrNotFound", err)
	}
}

func TestAvailabilityOfAModelWithoutRobots(t *testing.T) {
	service, _ := newService(t)
	out, err := service.Availability("P-JAKA-08")
	if err != nil {
		t.Fatalf("Availability returned %v", err)
	}
	if out.Total != 0 {
		t.Fatalf("Total = %d, want 0", out.Total)
	}
}

func TestByZoneCountsWhatStandsWhere(t *testing.T) {
	service, _ := newService(t)
	rows := service.ByZone()
	if len(rows) != 7 {
		t.Fatalf("ByZone returned %d rows, want 7", len(rows))
	}
	want := map[string]int{
		"Z-ARM": 2, "Z-CARE": 2, "Z-COOK": 0, "Z-DANCE": 3, "Z-DOG": 2, "Z-EDU": 2, "Z-FIX": 0,
	}
	total := 0
	for _, row := range rows {
		if got, ok := want[row.ZoneID]; !ok || row.Units != got {
			t.Errorf("%s holds %d robots, want %d", row.ZoneID, row.Units, want[row.ZoneID])
		}
		if len(row.Serial) != row.Units {
			t.Errorf("%s lists %d serials for %d robots", row.ZoneID, len(row.Serial), row.Units)
		}
		total += row.Units
	}
	if total != 11 {
		t.Fatalf("the zones hold %d robots, want 11", total)
	}
	for i := 1; i < len(rows); i++ {
		if rows[i-1].ZoneID >= rows[i].ZoneID {
			t.Fatalf("rows are not sorted: %s before %s", rows[i-1].ZoneID, rows[i].ZoneID)
		}
	}
}

func TestByZoneSerialsAreSorted(t *testing.T) {
	service, _ := newService(t)
	for _, row := range service.ByZone() {
		for i := 1; i < len(row.Serial); i++ {
			if row.Serial[i-1] >= row.Serial[i] {
				t.Fatalf("%s serials are not sorted: %v", row.ZoneID, row.Serial)
			}
		}
	}
}
