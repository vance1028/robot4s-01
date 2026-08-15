package repair_test

import (
	"testing"
	"time"

	"robot4s/internal/model"
	"robot4s/internal/repair"
	"robot4s/internal/seed"
	"robot4s/internal/store"
)

// fixedClock is the workshop clock the tests run on.
func fixedClock() time.Time {
	return time.Date(2026, time.April, 18, 9, 30, 0, 0, time.UTC)
}

// newService returns a workshop service backed by the demo data set.
func newService(t *testing.T) (*repair.Service, *store.Store) {
	t.Helper()
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load the demo data set: %v", err)
	}
	return repair.New(st, fixedClock), st
}

// openTicket takes a robot in with the given parts reserved.
func openTicket(t *testing.T, service *repair.Service, unitID string, parts ...string) *model.Ticket {
	t.Helper()
	ticket, err := service.Open(repair.Request{
		UnitID:    unitID,
		Customer:  "建湖产业园客户",
		Fault:     "关节异响",
		PartIDs:   parts,
		LabourFen: 30_000,
	})
	if err != nil {
		t.Fatalf("Open(%s) returned %v", unitID, err)
	}
	return ticket
}

// walkToRepairing moves a fresh ticket to the state a Finish is allowed from.
func walkToRepairing(t *testing.T, service *repair.Service, ticketID string) {
	t.Helper()
	if _, err := service.Move(ticketID, model.TicketDiagnosed); err != nil {
		t.Fatalf("Move(%s, diagnosed) returned %v", ticketID, err)
	}
	if _, err := service.Move(ticketID, model.TicketRepairing); err != nil {
		t.Fatalf("Move(%s, repairing) returned %v", ticketID, err)
	}
}

// partOf reads one spare part off the shelf.
func partOf(t *testing.T, st *store.Store, id string) model.Part {
	t.Helper()
	part, err := st.Part(id)
	if err != nil {
		t.Fatalf("Part(%s) returned %v", id, err)
	}
	return part
}
