package repair_test

import (
	"errors"
	"testing"

	"robot4s/internal/errs"
	"robot4s/internal/model"
	"robot4s/internal/repair"
)

func TestKnownOutcome(t *testing.T) {
	if !repair.KnownOutcome(repair.OutcomeRepaired) || !repair.KnownOutcome(repair.OutcomeScrapped) {
		t.Fatal("the workshop should know its own outcomes")
	}
	for _, value := range []repair.Outcome{"", "done", "Repaired"} {
		if repair.KnownOutcome(value) {
			t.Fatalf("KnownOutcome(%q) = true", value)
		}
	}
}

func TestCanMove(t *testing.T) {
	cases := []struct {
		from model.TicketState
		to   model.TicketState
		want bool
	}{
		{model.TicketReceived, model.TicketDiagnosed, true},
		{model.TicketReceived, model.TicketRepairing, false},
		{model.TicketReceived, model.TicketDone, false},
		{model.TicketDiagnosed, model.TicketRepairing, true},
		{model.TicketDiagnosed, model.TicketScrapped, true},
		{model.TicketDiagnosed, model.TicketDone, false},
		{model.TicketDiagnosed, model.TicketReceived, false},
		{model.TicketRepairing, model.TicketDone, true},
		{model.TicketRepairing, model.TicketScrapped, true},
		{model.TicketRepairing, model.TicketDiagnosed, false},
		{model.TicketDone, model.TicketRepairing, false},
		{model.TicketScrapped, model.TicketDone, false},
	}
	for _, tc := range cases {
		t.Run(string(tc.from)+"->"+string(tc.to), func(t *testing.T) {
			if got := repair.CanMove(tc.from, tc.to); got != tc.want {
				t.Fatalf("CanMove(%s, %s) = %v, want %v", tc.from, tc.to, got, tc.want)
			}
		})
	}
}

func TestOpenValidates(t *testing.T) {
	cases := []struct {
		name string
		req  repair.Request
		want error
	}{
		{"no customer", repair.Request{UnitID: "U-0008", Fault: "异响"}, errs.ErrInvalid},
		{"no fault", repair.Request{UnitID: "U-0008", Customer: "wang"}, errs.ErrInvalid},
		{"negative labour", repair.Request{UnitID: "U-0008", Customer: "wang", Fault: "异响", LabourFen: -1}, errs.ErrInvalid},
		{"unknown unit", repair.Request{UnitID: "U-NOPE", Customer: "wang", Fault: "异响"}, errs.ErrNotFound},
		{"already on the bench", repair.Request{UnitID: "U-0010", Customer: "wang", Fault: "异响"}, errs.ErrConflict},
		{"off the books", repair.Request{UnitID: "U-0022", Customer: "wang", Fault: "异响"}, errs.ErrUnavailable},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			service, _ := newService(t)
			if _, err := service.Open(tc.req); !errors.Is(err, tc.want) {
				t.Fatalf("Open returned %v, want %v", err, tc.want)
			}
		})
	}
}

func TestOpenRefusesAModelTheWorkshopDoesNotService(t *testing.T) {
	service, st := newService(t)
	// P-ORION-08 is not serviceable; put a unit of it on the books.
	if err := st.PutUnit(&model.Unit{
		ID: "U-9001", ProductID: "P-ORION-08", Serial: "SN-X", State: model.UnitInStock,
	}); err != nil {
		t.Fatalf("PutUnit returned %v", err)
	}
	_, err := service.Open(repair.Request{UnitID: "U-9001", Customer: "wang", Fault: "进水"})
	if !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("Open returned %v, want ErrInvalid", err)
	}
}

func TestOpenReservesTheParts(t *testing.T) {
	service, st := newService(t)
	before := partOf(t, st, "SP-JOINT")

	ticket := openTicket(t, service, "U-0008", "SP-JOINT", "SP-BELT")
	if ticket.State != model.TicketReceived {
		t.Fatalf("State = %s, want received", ticket.State)
	}
	if ticket.ID != "W-000001" {
		t.Fatalf("ID = %q, want W-000001", ticket.ID)
	}
	if !ticket.OpenedAt.Equal(fixedClock()) {
		t.Fatalf("OpenedAt = %v, want %v", ticket.OpenedAt, fixedClock())
	}

	after := partOf(t, st, "SP-JOINT")
	if after.Reserved != before.Reserved+1 {
		t.Fatalf("reserved = %d, want %d", after.Reserved, before.Reserved+1)
	}
	if after.OnShelf != before.OnShelf {
		t.Fatalf("opening a ticket took a part off the shelf: %d then %d", before.OnShelf, after.OnShelf)
	}

	unit, err := st.Unit("U-0008")
	if err != nil {
		t.Fatalf("Unit returned %v", err)
	}
	if unit.State != model.UnitInRepair {
		t.Fatalf("the robot is %s, want in_repair", unit.State)
	}
}

func TestOpenSortsThePartList(t *testing.T) {
	service, _ := newService(t)
	ticket := openTicket(t, service, "U-0008", "SP-WOK", "SP-BELT", "SP-JOINT")
	want := []string{"SP-BELT", "SP-JOINT", "SP-WOK"}
	if len(ticket.PartIDs) != len(want) {
		t.Fatalf("PartIDs = %v, want %v", ticket.PartIDs, want)
	}
	for i := range want {
		if ticket.PartIDs[i] != want[i] {
			t.Fatalf("PartIDs = %v, want %v", ticket.PartIDs, want)
		}
	}
}

func TestOpenWithoutParts(t *testing.T) {
	service, _ := newService(t)
	ticket := openTicket(t, service, "U-0008")
	if len(ticket.PartIDs) != 0 {
		t.Fatalf("PartIDs = %v, want none", ticket.PartIDs)
	}
}

func TestOpenRefusesWhenAPartIsGone(t *testing.T) {
	service, st := newService(t)
	// The wok liner shelf holds two, so the third ticket cannot get one.
	openTicket(t, service, "U-0008", "SP-WOK")
	openTicket(t, service, "U-0009", "SP-WOK")

	_, err := service.Open(repair.Request{UnitID: "U-0013", Customer: "wang", Fault: "锅体变形", PartIDs: []string{"SP-WOK"}})
	if !errors.Is(err, errs.ErrOutOfStock) {
		t.Fatalf("Open returned %v, want ErrOutOfStock", err)
	}
	unit, err := st.Unit("U-0013")
	if err != nil {
		t.Fatalf("Unit returned %v", err)
	}
	if unit.State == model.UnitInRepair {
		t.Fatal("a refused ticket still put the robot on the workbench")
	}
}

func TestMoveWalksTheTicket(t *testing.T) {
	service, _ := newService(t)
	ticket := openTicket(t, service, "U-0008", "SP-JOINT")

	moved, err := service.Move(ticket.ID, model.TicketDiagnosed)
	if err != nil {
		t.Fatalf("Move returned %v", err)
	}
	if moved.State != model.TicketDiagnosed {
		t.Fatalf("State = %s, want diagnosed", moved.State)
	}

	moved, err = service.Move(ticket.ID, model.TicketRepairing)
	if err != nil {
		t.Fatalf("Move returned %v", err)
	}
	if moved.State != model.TicketRepairing {
		t.Fatalf("State = %s, want repairing", moved.State)
	}
}

func TestMoveRefusesAnIllegalStep(t *testing.T) {
	service, _ := newService(t)
	ticket := openTicket(t, service, "U-0008")
	if _, err := service.Move(ticket.ID, model.TicketRepairing); !errors.Is(err, errs.ErrConflict) {
		t.Fatalf("Move returned %v, want ErrConflict", err)
	}
}

func TestMoveRefusesToCloseATicket(t *testing.T) {
	service, _ := newService(t)
	ticket := openTicket(t, service, "U-0008")
	walkToRepairing(t, service, ticket.ID)
	for _, to := range []model.TicketState{model.TicketDone, model.TicketScrapped} {
		if _, err := service.Move(ticket.ID, to); !errors.Is(err, errs.ErrInvalid) {
			t.Fatalf("Move to %s returned %v, want ErrInvalid", to, err)
		}
	}
}

func TestMoveOfAnUnknownTicket(t *testing.T) {
	service, _ := newService(t)
	if _, err := service.Move("W-NOPE", model.TicketDiagnosed); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("Move returned %v, want ErrNotFound", err)
	}
}

func TestFinishRepairsTheRobot(t *testing.T) {
	service, st := newService(t)
	ticket := openTicket(t, service, "U-0008", "SP-JOINT", "SP-BELT")
	walkToRepairing(t, service, ticket.ID)

	closed, err := service.Finish(ticket.ID, repair.OutcomeRepaired)
	if err != nil {
		t.Fatalf("Finish returned %v", err)
	}
	if closed.State != model.TicketDone {
		t.Fatalf("State = %s, want done", closed.State)
	}
	if closed.PartsFen != 128_000+12_000 {
		t.Fatalf("PartsFen = %d, want %d", closed.PartsFen, 128_000+12_000)
	}
	if !closed.ClosedAt.Equal(fixedClock()) {
		t.Fatalf("ClosedAt = %v, want %v", closed.ClosedAt, fixedClock())
	}

	unit, err := st.Unit("U-0008")
	if err != nil {
		t.Fatalf("Unit returned %v", err)
	}
	if unit.State != model.UnitInStock {
		t.Fatalf("the robot is %s, want in_stock", unit.State)
	}
}

func TestFinishScrapsTheRobot(t *testing.T) {
	service, st := newService(t)
	ticket := openTicket(t, service, "U-0008", "SP-JOINT")
	walkToRepairing(t, service, ticket.ID)

	closed, err := service.Finish(ticket.ID, repair.OutcomeScrapped)
	if err != nil {
		t.Fatalf("Finish returned %v", err)
	}
	if closed.State != model.TicketScrapped {
		t.Fatalf("State = %s, want scrapped", closed.State)
	}
	unit, err := st.Unit("U-0008")
	if err != nil {
		t.Fatalf("Unit returned %v", err)
	}
	if unit.State != model.UnitRetired {
		t.Fatalf("the robot is %s, want retired", unit.State)
	}
}

func TestFinishUnderWarrantyChargesNothingForParts(t *testing.T) {
	service, _ := newService(t)
	ticket, err := service.Open(repair.Request{
		UnitID: "U-0008", Customer: "wang", Fault: "关节异响",
		PartIDs: []string{"SP-JOINT"}, UnderWarranty: true, LabourFen: 30_000,
	})
	if err != nil {
		t.Fatalf("Open returned %v", err)
	}
	walkToRepairing(t, service, ticket.ID)

	closed, err := service.Finish(ticket.ID, repair.OutcomeRepaired)
	if err != nil {
		t.Fatalf("Finish returned %v", err)
	}
	if closed.PartsFen != 0 {
		t.Fatalf("PartsFen = %d, want 0", closed.PartsFen)
	}
}

func TestFinishRejectsABadOutcome(t *testing.T) {
	service, _ := newService(t)
	ticket := openTicket(t, service, "U-0008")
	walkToRepairing(t, service, ticket.ID)
	if _, err := service.Finish(ticket.ID, "melted"); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("Finish returned %v, want ErrInvalid", err)
	}
}

func TestFinishRefusesFromAStateThatCannotClose(t *testing.T) {
	service, _ := newService(t)
	ticket := openTicket(t, service, "U-0008")
	if _, err := service.Finish(ticket.ID, repair.OutcomeRepaired); !errors.Is(err, errs.ErrConflict) {
		t.Fatalf("Finish from received returned %v, want ErrConflict", err)
	}
}

func TestFinishTwice(t *testing.T) {
	service, _ := newService(t)
	ticket := openTicket(t, service, "U-0008", "SP-JOINT")
	walkToRepairing(t, service, ticket.ID)
	if _, err := service.Finish(ticket.ID, repair.OutcomeRepaired); err != nil {
		t.Fatalf("Finish returned %v", err)
	}
	if _, err := service.Finish(ticket.ID, repair.OutcomeRepaired); !errors.Is(err, errs.ErrConflict) {
		t.Fatalf("the second Finish returned %v, want ErrConflict", err)
	}
}

func TestFinishOfAnUnknownTicket(t *testing.T) {
	service, _ := newService(t)
	if _, err := service.Finish("W-NOPE", repair.OutcomeRepaired); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("Finish returned %v, want ErrNotFound", err)
	}
}

func TestBillOfAClosedTicket(t *testing.T) {
	service, _ := newService(t)
	ticket := openTicket(t, service, "U-0008", "SP-JOINT")
	walkToRepairing(t, service, ticket.ID)
	if _, err := service.Finish(ticket.ID, repair.OutcomeRepaired); err != nil {
		t.Fatalf("Finish returned %v", err)
	}

	bill, err := service.Bill(ticket.ID)
	if err != nil {
		t.Fatalf("Bill returned %v", err)
	}
	if bill.LabourFen != 30_000 {
		t.Errorf("LabourFen = %d, want 30000", bill.LabourFen)
	}
	if bill.PartsFen != 128_000 {
		t.Errorf("PartsFen = %d, want 128000", bill.PartsFen)
	}
	if bill.TotalFen != 158_000 {
		t.Errorf("TotalFen = %d, want 158000", bill.TotalFen)
	}
	if bill.TotalLabel != "1580.00元" {
		t.Errorf("TotalLabel = %q, want 1580.00元", bill.TotalLabel)
	}
}

func TestBillUnderWarrantyIsFree(t *testing.T) {
	service, _ := newService(t)
	ticket, err := service.Open(repair.Request{
		UnitID: "U-0008", Customer: "wang", Fault: "异响",
		PartIDs: []string{"SP-JOINT"}, UnderWarranty: true, LabourFen: 30_000,
	})
	if err != nil {
		t.Fatalf("Open returned %v", err)
	}
	walkToRepairing(t, service, ticket.ID)
	if _, err := service.Finish(ticket.ID, repair.OutcomeRepaired); err != nil {
		t.Fatalf("Finish returned %v", err)
	}

	bill, err := service.Bill(ticket.ID)
	if err != nil {
		t.Fatalf("Bill returned %v", err)
	}
	if bill.TotalFen != 0 {
		t.Fatalf("TotalFen = %d, want 0", bill.TotalFen)
	}
}

func TestBillOfAnOpenTicket(t *testing.T) {
	service, _ := newService(t)
	ticket := openTicket(t, service, "U-0008")
	if _, err := service.Bill(ticket.ID); !errors.Is(err, errs.ErrConflict) {
		t.Fatalf("Bill returned %v, want ErrConflict", err)
	}
	if _, err := service.Bill("W-NOPE"); !errors.Is(err, errs.ErrNotFound) {
		t.Fatalf("Bill of an unknown ticket returned %v, want ErrNotFound", err)
	}
}

func TestBoardCountsTheTickets(t *testing.T) {
	service, _ := newService(t)
	if board := service.Board(); board.Total != 0 {
		t.Fatalf("a fresh workshop reported %+v", board)
	}

	first := openTicket(t, service, "U-0008", "SP-JOINT")
	second := openTicket(t, service, "U-0009", "SP-BELT")
	walkToRepairing(t, service, second.ID)

	board := service.Board()
	if board.Total != 2 {
		t.Errorf("Total = %d, want 2", board.Total)
	}
	if board.Received != 1 {
		t.Errorf("Received = %d, want 1", board.Received)
	}
	if board.Repairing != 1 {
		t.Errorf("Repairing = %d, want 1", board.Repairing)
	}
	if board.Open != 2 {
		t.Errorf("Open = %d, want 2", board.Open)
	}

	if _, err := service.Finish(second.ID, repair.OutcomeRepaired); err != nil {
		t.Fatalf("Finish returned %v", err)
	}
	board = service.Board()
	if board.Done != 1 || board.Open != 1 {
		t.Errorf("Done = %d, Open = %d, want 1 and 1", board.Done, board.Open)
	}
	if got := len(service.Tickets("")); got != 2 {
		t.Errorf("Tickets returned %d tickets, want 2", got)
	}
	if got := len(service.Tickets("U-0008")); got != 1 {
		t.Errorf("Tickets(U-0008) returned %d tickets, want 1", got)
	}
	_ = first
}
