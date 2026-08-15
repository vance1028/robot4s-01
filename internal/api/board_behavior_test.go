package api_test

import (
	"net/http"
	"testing"

	"robot4s/internal/demo"
	"robot4s/internal/model"
	"robot4s/internal/seed"
)

// boardOf reads the demo board of one day over HTTP.
func boardOf(t *testing.T, e *env, date string) demo.Board {
	t.Helper()
	var board demo.Board
	decodeInto(t, e.do(t, http.MethodGet, "/api/demo/board?date="+date, nil), http.StatusOK, &board)
	return board
}

// rowOf picks one zone's row off the board.
func rowOf(t *testing.T, board demo.Board, zoneID string) demo.ZoneBoard {
	t.Helper()
	for _, row := range board.Zones {
		if row.ZoneID == zoneID {
			return row
		}
	}
	t.Fatalf("the board has no row for %s", zoneID)
	return demo.ZoneBoard{}
}

func TestBoardZonesAnswersForTheSeededDay(t *testing.T) {
	e := newEnv(t)
	board := boardOf(t, e, seed.DemoDate)
	if board.Date != seed.DemoDate {
		t.Fatalf("Date = %q, want %q", board.Date, seed.DemoDate)
	}
	if board.Slots != 14 {
		t.Errorf("Slots = %d, want 14", board.Slots)
	}
	if board.Booked != 380 {
		t.Errorf("Booked = %d, want 380", board.Booked)
	}
	if board.ClosedZones != 2 {
		t.Errorf("ClosedZones = %d, want 2", board.ClosedZones)
	}
}

func TestBoardZonesListsEveryZoneOfTheShowroom(t *testing.T) {
	e := newEnv(t)
	board := boardOf(t, e, seed.DemoDate)
	if len(board.Zones) != 7 {
		t.Fatalf("the board holds %d rows, want 7", len(board.Zones))
	}
	want := []string{"Z-ARM", "Z-CARE", "Z-COOK", "Z-DANCE", "Z-DOG", "Z-EDU", "Z-FIX"}
	for i, zoneID := range want {
		if board.Zones[i].ZoneID != zoneID {
			t.Errorf("row %d is for %s, want %s", i, board.Zones[i].ZoneID, zoneID)
		}
	}
}

func TestBoardZonesKeepsTheDemosOfAZoneUnderRenovation(t *testing.T) {
	e := newEnv(t)
	board := boardOf(t, e, seed.DemoDate)

	row := rowOf(t, board, "Z-COOK")
	if row.Status != model.ZoneRenovating {
		t.Fatalf("Status = %q, want renovating", row.Status)
	}
	if len(row.Slots) != 3 {
		t.Fatalf("the wok station shows %d demos, want 3", len(row.Slots))
	}
	if row.Booked != 52 {
		t.Errorf("Booked = %d, want 52", row.Booked)
	}
	wantHours := []int{11, 13, 15}
	for i, slot := range row.Slots {
		if slot.StartHour != wantHours[i] {
			t.Errorf("demo %d starts at %02d:00, want %02d:00", i, slot.StartHour, wantHours[i])
		}
		if slot.ZoneID != "Z-COOK" {
			t.Errorf("demo %d belongs to %s", i, slot.ZoneID)
		}
	}
}

func TestBoardZonesShowsAnEmptyClosedZone(t *testing.T) {
	e := newEnv(t)
	board := boardOf(t, e, seed.DemoDate)

	row := rowOf(t, board, "Z-FIX")
	if row.Status != model.ZoneRenovating {
		t.Fatalf("Status = %q, want renovating", row.Status)
	}
	if len(row.Slots) != 0 {
		t.Fatalf("the service bay shows %d demos, want 0", len(row.Slots))
	}
	if row.Booked != 0 {
		t.Errorf("Booked = %d, want 0", row.Booked)
	}
}

func TestBoardZonesCountsFreeHoursOfTheOpenZones(t *testing.T) {
	e := newEnv(t)
	board := boardOf(t, e, seed.DemoDate)

	want := map[string]int{
		"Z-ARM": 6, "Z-CARE": 5, "Z-COOK": 4, "Z-DANCE": 6, "Z-DOG": 7, "Z-EDU": 6, "Z-FIX": 9,
	}
	for zoneID, free := range want {
		row := rowOf(t, board, zoneID)
		if len(row.FreeHours) != free {
			t.Errorf("%s has %d free hours, want %d", zoneID, len(row.FreeHours), free)
		}
		for _, hour := range row.FreeHours {
			for _, slot := range row.Slots {
				if slot.StartHour == hour {
					t.Errorf("%s lists %02d:00 as free but shows %s there", zoneID, hour, slot.ID)
				}
			}
		}
		if len(row.Hours) != len(row.FreeHours)+len(row.Slots) {
			t.Errorf("%s is staffed %d hours but lists %d free and %d taken",
				zoneID, len(row.Hours), len(row.FreeHours), len(row.Slots))
		}
	}
}

func TestBoardZonesOfADayWithoutDemos(t *testing.T) {
	e := newEnv(t)
	board := boardOf(t, e, "2026-04-19")
	if len(board.Zones) != 7 {
		t.Fatalf("the board holds %d rows, want 7", len(board.Zones))
	}
	if board.Slots != 0 || board.Booked != 0 {
		t.Errorf("Slots = %d, Booked = %d, want 0 and 0", board.Slots, board.Booked)
	}
	if board.ClosedZones != 2 {
		t.Errorf("ClosedZones = %d, want 2", board.ClosedZones)
	}
}

func TestBoardZonesTotalsAddUp(t *testing.T) {
	e := newEnv(t)
	board := boardOf(t, e, seed.DemoDate)

	slots := 0
	booked := 0
	for _, row := range board.Zones {
		slots += len(row.Slots)
		booked += row.Booked
	}
	if slots != board.Slots {
		t.Errorf("the rows hold %d demos but the board says %d", slots, board.Slots)
	}
	if booked != board.Booked {
		t.Errorf("the rows hold %d visitors but the board says %d", booked, board.Booked)
	}
}

func TestBoardZonesStaysUsableAfterAZoneCloses(t *testing.T) {
	e := newEnv(t)

	// The dance stage goes into renovation while its demos are still booked.
	zone, err := e.store.Zone("Z-DANCE")
	if err != nil {
		t.Fatalf("Zone returned %v", err)
	}
	zone.Status = model.ZoneRenovating
	if err := e.store.PutZone(zone); err != nil {
		t.Fatalf("PutZone returned %v", err)
	}

	board := boardOf(t, e, seed.DemoDate)
	if board.ClosedZones != 3 {
		t.Errorf("ClosedZones = %d, want 3", board.ClosedZones)
	}
	row := rowOf(t, board, "Z-DANCE")
	if len(row.Slots) != 3 {
		t.Fatalf("the dance stage shows %d demos, want 3", len(row.Slots))
	}
	if row.Booked != 142 {
		t.Errorf("Booked = %d, want 142", row.Booked)
	}
	if board.Slots != 14 {
		t.Errorf("Slots = %d, want 14", board.Slots)
	}
}

func TestBoardZonesWhenEveryZoneIsClosed(t *testing.T) {
	e := newEnv(t)
	for _, zone := range e.store.ListZones() {
		zone.Status = model.ZoneRenovating
		if err := e.store.PutZone(zone); err != nil {
			t.Fatalf("PutZone returned %v", err)
		}
	}

	board := boardOf(t, e, seed.DemoDate)
	if board.ClosedZones != 7 {
		t.Errorf("ClosedZones = %d, want 7", board.ClosedZones)
	}
	if board.Slots != 14 {
		t.Errorf("Slots = %d, want 14", board.Slots)
	}
	if board.Booked != 380 {
		t.Errorf("Booked = %d, want 380", board.Booked)
	}
	if len(board.Zones) != 7 {
		t.Fatalf("the board holds %d rows, want 7", len(board.Zones))
	}

	// The day report only offers the free hours of the zones that are open, so
	// with the whole floor closed there is nothing left to book.
	var day struct {
		FreeHours          int `json:"free_hours"`
		SlotsInClosedZones int `json:"slots_in_closed_zones"`
	}
	decodeInto(t, e.do(t, http.MethodGet, "/api/report/day?date="+seed.DemoDate, nil), http.StatusOK, &day)
	if day.FreeHours != 0 {
		t.Errorf("free_hours = %d, want 0", day.FreeHours)
	}
	if day.SlotsInClosedZones != 14 {
		t.Errorf("slots_in_closed_zones = %d, want 14", day.SlotsInClosedZones)
	}
}

func TestBoardZonesReachesTheDayReport(t *testing.T) {
	e := newEnv(t)
	var day struct {
		Slots              int `json:"slots"`
		Booked             int `json:"booked"`
		FreeHours          int `json:"free_hours"`
		ClosedZones        int `json:"closed_zones"`
		SlotsInClosedZones int `json:"slots_in_closed_zones"`
	}
	decodeInto(t, e.do(t, http.MethodGet, "/api/report/day?date="+seed.DemoDate, nil), http.StatusOK, &day)
	if day.Slots != 14 {
		t.Errorf("slots = %d, want 14", day.Slots)
	}
	if day.Booked != 380 {
		t.Errorf("booked = %d, want 380", day.Booked)
	}
	if day.FreeHours != 30 {
		t.Errorf("free_hours = %d, want 30", day.FreeHours)
	}
	if day.ClosedZones != 2 {
		t.Errorf("closed_zones = %d, want 2", day.ClosedZones)
	}
	if day.SlotsInClosedZones != 3 {
		t.Errorf("slots_in_closed_zones = %d, want 3", day.SlotsInClosedZones)
	}
}

func TestBoardZonesRejectsABadDate(t *testing.T) {
	e := newEnv(t)
	for _, date := range []string{"", "nope", "18-04-2026"} {
		rec := e.do(t, http.MethodGet, "/api/demo/board?date="+date, nil)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("date %q: status = %d, want 400: %s", date, rec.Code, rec.Body.String())
		}
	}
}
