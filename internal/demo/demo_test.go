package demo_test

import (
	"errors"
	"testing"

	"robot4s/internal/demo"
	"robot4s/internal/errs"
	"robot4s/internal/seed"
	"robot4s/internal/store"
)

func newService(t *testing.T) (*demo.Service, *store.Store) {
	t.Helper()
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load the demo data set: %v", err)
	}
	return demo.New(st), st
}

// emptyDay is a day the seeded timetable does not cover.
const emptyDay = "2026-04-19"

func TestScheduleValidates(t *testing.T) {
	cases := []struct {
		name string
		req  demo.Request
		want error
	}{
		{
			"unknown zone",
			demo.Request{ZoneID: "Z-NOPE", ProductID: "P-UNITREE-03", Date: emptyDay, StartHour: 10},
			errs.ErrNotFound,
		},
		{
			"zone under renovation",
			demo.Request{ZoneID: "Z-COOK", ProductID: "P-ORION-01", Date: emptyDay, StartHour: 11},
			errs.ErrClosed,
		},
		{
			"unknown product",
			demo.Request{ZoneID: "Z-DANCE", ProductID: "P-NOPE", Date: emptyDay, StartHour: 10},
			errs.ErrNotFound,
		},
		{
			"wrong scene",
			demo.Request{ZoneID: "Z-DANCE", ProductID: "P-ORION-01", Date: emptyDay, StartHour: 10},
			errs.ErrInvalid,
		},
		{
			"bad date",
			demo.Request{ZoneID: "Z-DANCE", ProductID: "P-UNITREE-03", Date: "nope", StartHour: 10},
			errs.ErrInvalid,
		},
		{
			"before opening",
			demo.Request{ZoneID: "Z-DANCE", ProductID: "P-UNITREE-03", Date: emptyDay, StartHour: 8},
			errs.ErrInvalid,
		},
		{
			"after closing",
			demo.Request{ZoneID: "Z-DANCE", ProductID: "P-UNITREE-03", Date: emptyDay, StartHour: 18},
			errs.ErrInvalid,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			service, _ := newService(t)
			if _, err := service.Schedule(tc.req); !errors.Is(err, tc.want) {
				t.Fatalf("Schedule returned %v, want %v", err, tc.want)
			}
		})
	}
}

func TestScheduleAddsASlot(t *testing.T) {
	service, st := newService(t)
	slot, err := service.Schedule(demo.Request{
		ZoneID: "Z-DANCE", ProductID: "P-UNITREE-03", Date: emptyDay, StartHour: 10, Title: "齐舞首演",
	})
	if err != nil {
		t.Fatalf("Schedule returned %v", err)
	}
	if slot.ID != "Z-DANCE-"+emptyDay+"-10" {
		t.Fatalf("ID = %q", slot.ID)
	}
	if slot.Title != "齐舞首演" {
		t.Fatalf("Title = %q", slot.Title)
	}
	if slot.Booked != 0 {
		t.Fatalf("Booked = %d, want 0", slot.Booked)
	}
	if _, err := st.Slot(slot.ID); err != nil {
		t.Fatalf("the slot was not stored: %v", err)
	}
}

func TestScheduleFallsBackToTheProductName(t *testing.T) {
	service, _ := newService(t)
	slot, err := service.Schedule(demo.Request{
		ZoneID: "Z-DANCE", ProductID: "P-UNITREE-03", Date: emptyDay, StartHour: 10,
	})
	if err != nil {
		t.Fatalf("Schedule returned %v", err)
	}
	if slot.Title != "宇树 H1 齐舞人形" {
		t.Fatalf("Title = %q, want the product name", slot.Title)
	}
}

func TestScheduleRefusesATakenHour(t *testing.T) {
	service, _ := newService(t)
	req := demo.Request{ZoneID: "Z-DANCE", ProductID: "P-UNITREE-03", Date: emptyDay, StartHour: 10}
	if _, err := service.Schedule(req); err != nil {
		t.Fatalf("Schedule returned %v", err)
	}
	if _, err := service.Schedule(req); !errors.Is(err, errs.ErrConflict) {
		t.Fatalf("the second Schedule returned %v, want ErrConflict", err)
	}
}

func TestCancel(t *testing.T) {
	service, st := newService(t)
	slot, err := service.Schedule(demo.Request{
		ZoneID: "Z-DANCE", ProductID: "P-UNITREE-03", Date: emptyDay, StartHour: 10,
	})
	if err != nil {
		t.Fatalf("Schedule returned %v", err)
	}
	if err := service.Cancel(slot.ID); err != nil {
		t.Fatalf("Cancel returned %v", err)
	}
	if _, err := st.Slot(slot.ID); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("the slot survived the cancel: %v", err)
	}
	if err := service.Cancel(slot.ID); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("cancelling twice returned %v, want ErrNotFound", err)
	}
}

func TestSignUp(t *testing.T) {
	service, _ := newService(t)
	slotID := "Z-DANCE-" + seed.DemoDate + "-10"

	slot, err := service.SignUp(slotID, 10)
	if err != nil {
		t.Fatalf("SignUp returned %v", err)
	}
	if slot.Booked != 74 {
		t.Fatalf("Booked = %d, want 74", slot.Booked)
	}

	// The dance stage seats 80 and 74 are taken.
	if _, err := service.SignUp(slotID, 7); !errors.Is(err, errs.ErrConflict) {
		t.Fatalf("SignUp past the seats returned %v, want ErrConflict", err)
	}
	if _, err := service.SignUp(slotID, 6); err != nil {
		t.Fatalf("filling the last seats returned %v", err)
	}
}

func TestSignUpValidates(t *testing.T) {
	service, _ := newService(t)
	slotID := "Z-DANCE-" + seed.DemoDate + "-10"
	for _, visitors := range []int{0, -1} {
		if _, err := service.SignUp(slotID, visitors); !errors.Is(err, errs.ErrInvalid) {
			t.Fatalf("SignUp(%d) returned %v, want ErrInvalid", visitors, err)
		}
	}
	if _, err := service.SignUp("S-NOPE", 1); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("SignUp of an unknown slot returned %v, want ErrNotFound", err)
	}
}

func TestSlotsFilters(t *testing.T) {
	service, _ := newService(t)
	if got := len(service.Slots(store.SlotFilter{Date: seed.DemoDate})); got != 14 {
		t.Fatalf("the seeded day holds %d slots, want 14", got)
	}
	if got := len(service.Slots(store.SlotFilter{ZoneID: "Z-DANCE"})); got != 3 {
		t.Fatalf("the dance stage holds %d slots, want 3", got)
	}
	if got := len(service.Slots(store.SlotFilter{Date: emptyDay})); got != 0 {
		t.Fatalf("%s holds %d slots, want 0", emptyDay, got)
	}
}

func TestBoardRejectsABadDate(t *testing.T) {
	service, _ := newService(t)
	for _, date := range []string{"", "nope", "18-04-2026"} {
		if _, err := service.Board(date); !errors.Is(err, errs.ErrInvalid) {
			t.Fatalf("Board(%q) returned %v, want ErrInvalid", date, err)
		}
	}
}

func TestFillFillsTheOpenZones(t *testing.T) {
	service, _ := newService(t)
	placed, err := service.Fill(emptyDay)
	if err != nil {
		t.Fatalf("Fill returned %v", err)
	}
	// The five open zones are staffed for 9, 9, 7, 8 and 8 hours.
	if placed != 41 {
		t.Fatalf("Fill placed %d demos, want 41", placed)
	}

	board, err := service.Board(emptyDay)
	if err != nil {
		t.Fatalf("Board returned %v", err)
	}
	if board.Slots != 41 {
		t.Fatalf("the board holds %d slots, want 41", board.Slots)
	}
	for _, row := range board.Zones {
		if row.Status != "open" {
			if len(row.Slots) != 0 {
				t.Errorf("%s is %s but got %d demos", row.ZoneID, row.Status, len(row.Slots))
			}
			continue
		}
		if len(row.FreeHours) != 0 {
			t.Errorf("%s still has %d free hours", row.ZoneID, len(row.FreeHours))
		}
	}
}

func TestFillIsIdempotentOnAFullDay(t *testing.T) {
	service, _ := newService(t)
	if _, err := service.Fill(emptyDay); err != nil {
		t.Fatalf("the first Fill returned %v", err)
	}
	placed, err := service.Fill(emptyDay)
	if err != nil {
		t.Fatalf("the second Fill returned %v", err)
	}
	if placed != 0 {
		t.Fatalf("the second Fill placed %d demos, want 0", placed)
	}
}

func TestFillRejectsABadDate(t *testing.T) {
	service, _ := newService(t)
	if _, err := service.Fill("nope"); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("Fill returned %v, want ErrInvalid", err)
	}
}
