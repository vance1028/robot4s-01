package repair_test

import (
	"errors"
	"testing"

	"robot4s/internal/errs"
	"robot4s/internal/model"
	"robot4s/internal/repair"
	"robot4s/internal/store"
)

// shelf reads the shelf and reserved counts of every part of a ticket.
func shelf(t *testing.T, st *store.Store, partIDs []string) map[string][2]int {
	t.Helper()
	out := make(map[string][2]int, len(partIDs))
	for _, id := range partIDs {
		part := partOf(t, st, id)
		out[id] = [2]int{part.OnShelf, part.Reserved}
	}
	return out
}

// stageAFailingFinish opens a ticket, walks it to repairing and then takes the
// robot off the workbench behind the workshop's back, which is the situation a
// Finish has to refuse.
func stageAFailingFinish(t *testing.T, parts ...string) (*repair.Service, *store.Store, *model.Ticket) {
	t.Helper()
	service, st := newService(t)
	ticket := openTicket(t, service, "U-0008", parts...)
	walkToRepairing(t, service, ticket.ID)

	// The floor staff moved the robot back into the back room.
	if err := st.SetUnitState("U-0008", model.UnitInStock, ""); err != nil {
		t.Fatalf("SetUnitState returned %v", err)
	}
	return service, st, ticket
}

func TestFinishRollbackRefusesWhenTheRobotLeftTheWorkbench(t *testing.T) {
	service, _, ticket := stageAFailingFinish(t, "SP-JOINT")
	_, err := service.Finish(ticket.ID, repair.OutcomeRepaired)
	if err == nil {
		t.Fatal("Finish closed a ticket against a robot that is not on the workbench")
	}
	if !errors.Is(err, errs.ErrConflict) {
		t.Fatalf("Finish returned %v, want ErrConflict", err)
	}
}

func TestFinishRollbackPutsThePartsBackOnTheShelf(t *testing.T) {
	service, st, ticket := stageAFailingFinish(t, "SP-JOINT", "SP-BELT")
	before := shelf(t, st, ticket.PartIDs)

	if _, err := service.Finish(ticket.ID, repair.OutcomeRepaired); err == nil {
		t.Fatal("Finish closed a ticket against a robot that is not on the workbench")
	}

	after := shelf(t, st, ticket.PartIDs)
	for _, id := range ticket.PartIDs {
		if after[id] != before[id] {
			t.Errorf("%s: shelf/reserved went from %v to %v, want them unchanged",
				id, before[id], after[id])
		}
	}
}

func TestFinishRollbackKeepsThePartsReservedForTheTicket(t *testing.T) {
	service, st, ticket := stageAFailingFinish(t, "SP-JOINT")
	if _, err := service.Finish(ticket.ID, repair.OutcomeRepaired); err == nil {
		t.Fatal("Finish closed a ticket against a robot that is not on the workbench")
	}

	part := partOf(t, st, "SP-JOINT")
	if part.Reserved != 1 {
		t.Errorf("reserved = %d, want 1: the job still holds the part", part.Reserved)
	}
	if part.OnShelf != 6 {
		t.Errorf("on shelf = %d, want 6: the part never left the shelf", part.OnShelf)
	}
	if part.Available() != 5 {
		t.Errorf("available = %d, want 5", part.Available())
	}
}

func TestFinishRollbackLeavesTheTicketWhereItWas(t *testing.T) {
	service, st, ticket := stageAFailingFinish(t, "SP-JOINT")
	if _, err := service.Finish(ticket.ID, repair.OutcomeRepaired); err == nil {
		t.Fatal("Finish closed a ticket against a robot that is not on the workbench")
	}

	stored, err := st.Ticket(ticket.ID)
	if err != nil {
		t.Fatalf("Ticket returned %v", err)
	}
	if stored.State != model.TicketRepairing {
		t.Errorf("State = %s, want repairing", stored.State)
	}
	if !stored.ClosedAt.IsZero() {
		t.Errorf("ClosedAt = %v, want the zero time", stored.ClosedAt)
	}
	if stored.PartsFen != 0 {
		t.Errorf("PartsFen = %d, want 0", stored.PartsFen)
	}
}

func TestFinishRollbackLetsTheJobBeRetried(t *testing.T) {
	service, st, ticket := stageAFailingFinish(t, "SP-JOINT", "SP-BELT")
	if _, err := service.Finish(ticket.ID, repair.OutcomeRepaired); err == nil {
		t.Fatal("Finish closed a ticket against a robot that is not on the workbench")
	}

	// The floor staff bring the robot back to the bench and the job closes.
	if err := st.SetUnitState("U-0008", model.UnitInRepair, ""); err != nil {
		t.Fatalf("SetUnitState returned %v", err)
	}
	closed, err := service.Finish(ticket.ID, repair.OutcomeRepaired)
	if err != nil {
		t.Fatalf("the retried Finish returned %v", err)
	}
	if closed.State != model.TicketDone {
		t.Fatalf("State = %s, want done", closed.State)
	}
	if closed.PartsFen != 128_000+12_000 {
		t.Fatalf("PartsFen = %d, want %d", closed.PartsFen, 128_000+12_000)
	}

	joint := partOf(t, st, "SP-JOINT")
	if joint.OnShelf != 5 || joint.Reserved != 0 {
		t.Fatalf("SP-JOINT = %+v, want five on the shelf and nothing reserved", joint)
	}
	belt := partOf(t, st, "SP-BELT")
	if belt.OnShelf != 11 || belt.Reserved != 0 {
		t.Fatalf("SP-BELT = %+v, want eleven on the shelf and nothing reserved", belt)
	}
}

func TestFinishRollbackKeepsTheShelfUsableForOtherJobs(t *testing.T) {
	service, st, ticket := stageAFailingFinish(t, "SP-WOK")
	if _, err := service.Finish(ticket.ID, repair.OutcomeRepaired); err == nil {
		t.Fatal("Finish closed a ticket against a robot that is not on the workbench")
	}

	// The wok liner shelf holds two and this job holds one, so exactly one more
	// job can still get one.
	if _, err := service.Open(repair.Request{
		UnitID: "U-0009", Customer: "wang", Fault: "锅体变形", PartIDs: []string{"SP-WOK"},
	}); err != nil {
		t.Fatalf("the next job could not get a wok liner: %v", err)
	}
	if _, err := service.Open(repair.Request{
		UnitID: "U-0013", Customer: "li", Fault: "锅体变形", PartIDs: []string{"SP-WOK"},
	}); !errors.Is(err, errs.ErrOutOfStock) {
		t.Fatalf("a third job got a wok liner: %v", err)
	}

	part := partOf(t, st, "SP-WOK")
	if part.OnShelf != 2 {
		t.Errorf("on shelf = %d, want 2", part.OnShelf)
	}
	if part.Reserved != 2 {
		t.Errorf("reserved = %d, want 2", part.Reserved)
	}
}

func TestFinishRollbackSurvivesSeveralFailedAttempts(t *testing.T) {
	service, st, ticket := stageAFailingFinish(t, "SP-JOINT")
	for round := 1; round <= 5; round++ {
		if _, err := service.Finish(ticket.ID, repair.OutcomeRepaired); err == nil {
			t.Fatalf("round %d: Finish closed the ticket", round)
		}
		part := partOf(t, st, "SP-JOINT")
		if part.OnShelf != 6 || part.Reserved != 1 {
			t.Fatalf("after %d failed attempt(s), SP-JOINT = %+v, want six on the shelf and one reserved",
				round, part)
		}
	}
}

func TestFinishRollbackAlsoAppliesToAScrappedOutcome(t *testing.T) {
	service, st, ticket := stageAFailingFinish(t, "SP-BOARD")
	if _, err := service.Finish(ticket.ID, repair.OutcomeScrapped); err == nil {
		t.Fatal("Finish scrapped a robot that is not on the workbench")
	}
	part := partOf(t, st, "SP-BOARD")
	if part.OnShelf != 3 || part.Reserved != 1 {
		t.Fatalf("SP-BOARD = %+v, want three on the shelf and one reserved", part)
	}
	unit, err := st.Unit("U-0008")
	if err != nil {
		t.Fatalf("Unit returned %v", err)
	}
	if unit.State == model.UnitRetired {
		t.Fatal("a refused Finish took the robot off the books")
	}
}

func TestFinishRollbackDoesNotFireOnASuccessfulClose(t *testing.T) {
	service, st := newService(t)
	ticket := openTicket(t, service, "U-0008", "SP-JOINT", "SP-BELT")
	walkToRepairing(t, service, ticket.ID)

	if _, err := service.Finish(ticket.ID, repair.OutcomeRepaired); err != nil {
		t.Fatalf("Finish returned %v", err)
	}

	joint := partOf(t, st, "SP-JOINT")
	if joint.OnShelf != 5 || joint.Reserved != 0 {
		t.Errorf("SP-JOINT = %+v, want five on the shelf and nothing reserved", joint)
	}
	belt := partOf(t, st, "SP-BELT")
	if belt.OnShelf != 11 || belt.Reserved != 0 {
		t.Errorf("SP-BELT = %+v, want eleven on the shelf and nothing reserved", belt)
	}
}

func TestFinishRollbackKeepsTheShelfBalanced(t *testing.T) {
	service, st, ticket := stageAFailingFinish(t, "SP-JOINT", "SP-BELT", "SP-LIDAR")
	if _, err := service.Finish(ticket.ID, repair.OutcomeRepaired); err == nil {
		t.Fatal("Finish closed a ticket against a robot that is not on the workbench")
	}

	for _, part := range st.ListParts() {
		if part.Reserved > part.OnShelf {
			t.Errorf("%s holds %d reserved of %d on the shelf", part.ID, part.Reserved, part.OnShelf)
		}
		if part.OnShelf < 0 || part.Reserved < 0 {
			t.Errorf("%s = %+v", part.ID, part)
		}
	}

	want := map[string]int{"SP-JOINT": 6, "SP-BELT": 12, "SP-LIDAR": 4}
	for id, onShelf := range want {
		part := partOf(t, st, id)
		if part.OnShelf != onShelf {
			t.Errorf("%s holds %d on the shelf, want %d", id, part.OnShelf, onShelf)
		}
		if part.Reserved != 1 {
			t.Errorf("%s holds %d reserved, want 1", id, part.Reserved)
		}
	}
}
