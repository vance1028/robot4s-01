package model_test

import (
	"encoding/json"
	"testing"
	"time"

	"robot4s/internal/model"
)

func TestCategoriesAreDistinctAndKnown(t *testing.T) {
	seen := map[model.Category]struct{}{}
	for _, category := range model.Categories() {
		if _, dup := seen[category]; dup {
			t.Fatalf("category %q appears twice", category)
		}
		seen[category] = struct{}{}
		if !model.KnownCategory(category) {
			t.Fatalf("KnownCategory(%q) = false", category)
		}
	}
	if len(model.Categories()) != 6 {
		t.Fatalf("the store has %d demo scenes, want 6", len(model.Categories()))
	}
}

func TestKnownCategoryRejectsOthers(t *testing.T) {
	for _, value := range []model.Category{"", "welding", "Dance", "cook"} {
		if model.KnownCategory(value) {
			t.Fatalf("KnownCategory(%q) = true", value)
		}
	}
}

func TestProductRentable(t *testing.T) {
	cases := []struct {
		name    string
		product model.Product
		want    bool
	}{
		{"for rent", model.Product{DailyRentFen: 19_900}, true},
		{"one fen a day", model.Product{DailyRentFen: 1}, true},
		{"not for rent", model.Product{DailyRentFen: 0}, false},
		{"negative rent", model.Product{DailyRentFen: -1}, false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.product.Rentable(); got != tc.want {
				t.Fatalf("Rentable() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestKnownUnitState(t *testing.T) {
	known := []model.UnitState{
		model.UnitOnDisplay,
		model.UnitInStock,
		model.UnitRentedOut,
		model.UnitInRepair,
		model.UnitRetired,
	}
	for _, state := range known {
		if !model.KnownUnitState(state) {
			t.Fatalf("KnownUnitState(%q) = false", state)
		}
	}
	for _, state := range []model.UnitState{"", "sold", "On_Display"} {
		if model.KnownUnitState(state) {
			t.Fatalf("KnownUnitState(%q) = true", state)
		}
	}
}

func TestUnitClone(t *testing.T) {
	original := &model.Unit{ID: "U-1", ProductID: "P-1", State: model.UnitOnDisplay, ZoneID: "Z-DANCE"}
	clone := original.Clone()
	clone.State = model.UnitRetired
	clone.ZoneID = ""
	if original.State != model.UnitOnDisplay || original.ZoneID != "Z-DANCE" {
		t.Fatalf("mutating the clone changed the original: %+v", original)
	}

	var missing *model.Unit
	if missing.Clone() != nil {
		t.Fatal("cloning a nil unit should stay nil")
	}
}

func TestZoneOpen(t *testing.T) {
	if !(model.Zone{Status: model.ZoneOpen}).Open() {
		t.Fatal("an open zone should report itself open")
	}
	if (model.Zone{Status: model.ZoneRenovating}).Open() {
		t.Fatal("a zone under renovation should not report itself open")
	}
	if (model.Zone{}).Open() {
		t.Fatal("a zone without a status should not report itself open")
	}
}

func TestZoneOpenHours(t *testing.T) {
	cases := []struct {
		name string
		zone model.Zone
		want int
	}{
		{"full day", model.Zone{OpenHour: 9, ShutHour: 18}, 9},
		{"short day", model.Zone{OpenHour: 10, ShutHour: 17}, 7},
		{"shut before open", model.Zone{OpenHour: 18, ShutHour: 9}, 0},
		{"same hour", model.Zone{OpenHour: 12, ShutHour: 12}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.zone.OpenHours(); got != tc.want {
				t.Fatalf("OpenHours() = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestDemoSlotLabel(t *testing.T) {
	slot := model.DemoSlot{ZoneID: "Z-DANCE", Date: "2026-04-18", StartHour: 9, Title: "机器人齐舞"}
	if got, want := slot.Label(), "Z-DANCE 2026-04-18 09:00 机器人齐舞"; got != want {
		t.Fatalf("Label() = %q, want %q", got, want)
	}
}

func TestDemoSlotClone(t *testing.T) {
	original := &model.DemoSlot{ID: "S-1", Booked: 10}
	clone := original.Clone()
	clone.Booked = 99
	if original.Booked != 10 {
		t.Fatalf("mutating the clone changed the original: %+v", original)
	}

	var missing *model.DemoSlot
	if missing.Clone() != nil {
		t.Fatal("cloning a nil slot should stay nil")
	}
}

func TestRentalClone(t *testing.T) {
	original := &model.Rental{ID: "R-1", Customer: "wang", State: model.RentalOut}
	clone := original.Clone()
	clone.Customer = "li"
	clone.State = model.RentalReturned
	if original.Customer != "wang" || original.State != model.RentalOut {
		t.Fatalf("mutating the clone changed the original: %+v", original)
	}

	var missing *model.Rental
	if missing.Clone() != nil {
		t.Fatal("cloning a nil rental should stay nil")
	}
}

func TestTicketCloneCopiesTheParts(t *testing.T) {
	original := &model.Ticket{ID: "W-1", PartIDs: []string{"SP-JOINT", "SP-BELT"}}
	clone := original.Clone()
	clone.PartIDs[0] = "SP-WOK"
	if original.PartIDs[0] != "SP-JOINT" {
		t.Fatalf("the clone shares the part list: %v", original.PartIDs)
	}

	withoutParts := (&model.Ticket{ID: "W-2"}).Clone()
	if withoutParts.PartIDs != nil {
		t.Fatalf("PartIDs = %v, want nil", withoutParts.PartIDs)
	}

	var missing *model.Ticket
	if missing.Clone() != nil {
		t.Fatal("cloning a nil ticket should stay nil")
	}
}

func TestPartAvailable(t *testing.T) {
	cases := []struct {
		name string
		part model.Part
		want int
	}{
		{"nothing reserved", model.Part{OnShelf: 6}, 6},
		{"some reserved", model.Part{OnShelf: 6, Reserved: 2}, 4},
		{"all reserved", model.Part{OnShelf: 6, Reserved: 6}, 0},
		{"over reserved", model.Part{OnShelf: 2, Reserved: 5}, 0},
		{"empty shelf", model.Part{}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.part.Available(); got != tc.want {
				t.Fatalf("Available() = %d, want %d", got, tc.want)
			}
		})
	}
}

func TestParseAndFormatDate(t *testing.T) {
	parsed, err := model.ParseDate("2026-04-18")
	if err != nil {
		t.Fatalf("ParseDate returned %v", err)
	}
	if parsed.Year() != 2026 || parsed.Month() != time.April || parsed.Day() != 18 {
		t.Fatalf("ParseDate gave %v", parsed)
	}
	if got, want := model.FormatDate(parsed), "2026-04-18"; got != want {
		t.Fatalf("FormatDate = %q, want %q", got, want)
	}
}

func TestParseDateRejectsGarbage(t *testing.T) {
	for _, value := range []string{"", "2026/04/18", "18-04-2026", "tomorrow"} {
		if _, err := model.ParseDate(value); err == nil {
			t.Fatalf("ParseDate(%q) should have failed", value)
		}
	}
}

func TestDaysInclusive(t *testing.T) {
	cases := []struct {
		from string
		to   string
		want int
	}{
		{"2026-04-18", "2026-04-18", 1},
		{"2026-04-18", "2026-04-19", 2},
		{"2026-04-20", "2026-04-22", 3},
		{"2026-04-20", "2026-04-26", 7},
		{"2026-04-20", "2026-05-03", 14},
		{"2026-04-20", "2026-05-19", 30},
		{"2026-02-27", "2026-03-01", 3},
		{"2026-12-31", "2027-01-01", 2},
	}
	for _, tc := range cases {
		t.Run(tc.from+".."+tc.to, func(t *testing.T) {
			got, err := model.DaysInclusive(tc.from, tc.to)
			if err != nil {
				t.Fatalf("DaysInclusive returned %v", err)
			}
			if got != tc.want {
				t.Fatalf("DaysInclusive(%q, %q) = %d, want %d", tc.from, tc.to, got, tc.want)
			}
		})
	}
}

func TestDaysInclusiveRejectsBadRanges(t *testing.T) {
	cases := [][2]string{
		{"2026-04-19", "2026-04-18"},
		{"nope", "2026-04-18"},
		{"2026-04-18", "nope"},
		{"", ""},
	}
	for _, tc := range cases {
		if _, err := model.DaysInclusive(tc[0], tc[1]); err == nil {
			t.Fatalf("DaysInclusive(%q, %q) should have failed", tc[0], tc[1])
		}
	}
}

func TestFormatYuan(t *testing.T) {
	cases := []struct {
		fen  int
		want string
	}{
		{0, "0.00元"},
		{1, "0.01元"},
		{19_900, "199.00元"},
		{200_000, "2000.00元"},
		{335_870, "3358.70元"},
		{-2_50, "-2.50元"},
	}
	for _, tc := range cases {
		t.Run(tc.want, func(t *testing.T) {
			if got := model.FormatYuan(tc.fen); got != tc.want {
				t.Fatalf("FormatYuan(%d) = %q, want %q", tc.fen, got, tc.want)
			}
		})
	}
}

func TestSortStrings(t *testing.T) {
	values := []string{"SP-WOK", "SP-BELT", "SP-JOINT"}
	model.SortStrings(values)
	want := []string{"SP-BELT", "SP-JOINT", "SP-WOK"}
	for i := range want {
		if values[i] != want[i] {
			t.Fatalf("sorted = %v, want %v", values, want)
		}
	}
}

func TestProductJSONFieldNames(t *testing.T) {
	blob, err := json.Marshal(model.Product{ID: "P-1", BrandID: "B-1", Category: model.CategoryDance})
	if err != nil {
		t.Fatalf("marshal returned %v", err)
	}
	var generic map[string]any
	if err := json.Unmarshal(blob, &generic); err != nil {
		t.Fatalf("unmarshal returned %v", err)
	}
	for _, key := range []string{
		"id", "brand_id", "name", "category", "list_price_fen",
		"daily_rent_fen", "deposit_fen", "insurance_per_day_fen", "warranty_months", "serviceable",
	} {
		if _, ok := generic[key]; !ok {
			t.Fatalf("field %q missing from %s", key, blob)
		}
	}
}

func TestZoneJSONRoundTrip(t *testing.T) {
	zone := model.Zone{
		ID: "Z-DANCE", Name: "齐舞舞台区", AreaSqm: 320,
		Category: model.CategoryDance, Status: model.ZoneOpen,
		OpenHour: 9, ShutHour: 18, Seats: 80,
	}
	blob, err := json.Marshal(zone)
	if err != nil {
		t.Fatalf("marshal returned %v", err)
	}
	var back model.Zone
	if err := json.Unmarshal(blob, &back); err != nil {
		t.Fatalf("unmarshal returned %v", err)
	}
	if back != zone {
		t.Fatalf("round trip gave %+v, want %+v", back, zone)
	}
}
