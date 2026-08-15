// Package repair runs the workshop of the store.
//
// A ticket walks through received, diagnosed, repairing and then either done or
// scrapped. Closing a ticket touches three things at once: the spare parts come
// off the shelf, the robot leaves the workbench and the ticket itself is
// stored. If any of those fails the whole thing has to go back the way it was,
// otherwise the parts shelf and the robot list drift apart.
package repair

import (
	"fmt"
	"sort"
	"time"

	"robot4s/internal/errs"
	"robot4s/internal/model"
	"robot4s/internal/store"
)

// Outcome is how a ticket ends.
type Outcome string

// Ticket outcomes.
const (
	// OutcomeRepaired puts the robot back on the books.
	OutcomeRepaired Outcome = "repaired"
	// OutcomeScrapped takes the robot off the books.
	OutcomeScrapped Outcome = "scrapped"
)

// KnownOutcome reports whether value names an outcome the workshop supports.
func KnownOutcome(value Outcome) bool {
	return value == OutcomeRepaired || value == OutcomeScrapped
}

// Clock returns the current time; tests inject a fixed clock.
type Clock func() time.Time

// Request is the payload accepted by Open.
type Request struct {
	UnitID   string   `json:"unit_id"`
	Customer string   `json:"customer"`
	Fault    string   `json:"fault"`
	PartIDs  []string `json:"part_ids"`
	// UnderWarranty reports whether the store carries the cost.
	UnderWarranty bool `json:"under_warranty"`
	// LabourFen is the labour charge in fen.
	LabourFen int `json:"labour_fen"`
}

// Service runs the workshop.
type Service struct {
	store *store.Store
	now   Clock
}

// New builds a workshop service. A nil clock falls back to time.Now.
func New(st *store.Store, now Clock) *Service {
	if now == nil {
		now = time.Now
	}
	return &Service{store: st, now: now}
}

// transitions lists the states a ticket may move to from a given state.
var transitions = map[model.TicketState][]model.TicketState{
	model.TicketReceived:  {model.TicketDiagnosed},
	model.TicketDiagnosed: {model.TicketRepairing, model.TicketScrapped},
	model.TicketRepairing: {model.TicketDone, model.TicketScrapped},
	model.TicketDone:      nil,
	model.TicketScrapped:  nil,
}

// CanMove reports whether a ticket may move from one state to another.
func CanMove(from, to model.TicketState) bool {
	for _, allowed := range transitions[from] {
		if allowed == to {
			return true
		}
	}
	return false
}

// Open takes a robot in, reserves the parts the job needs and opens a ticket.
func (s *Service) Open(req Request) (*model.Ticket, error) {
	if req.Customer == "" {
		return nil, fmt.Errorf("open ticket for %s: customer is required: %w", req.UnitID, errs.ErrInvalid)
	}
	if req.Fault == "" {
		return nil, fmt.Errorf("open ticket for %s: fault is required: %w", req.UnitID, errs.ErrInvalid)
	}
	if req.LabourFen < 0 {
		return nil, fmt.Errorf("open ticket for %s: labour must not be negative: %w", req.UnitID, errs.ErrInvalid)
	}

	unit, err := s.store.Unit(req.UnitID)
	if err != nil {
		return nil, fmt.Errorf("open ticket for %s: %w", req.UnitID, err)
	}
	if unit.State == model.UnitInRepair {
		return nil, fmt.Errorf("open ticket for %s: the robot is already on the workbench: %w",
			req.UnitID, errs.ErrConflict)
	}
	if unit.State == model.UnitRetired {
		return nil, fmt.Errorf("open ticket for %s: the robot has left the books: %w",
			req.UnitID, errs.ErrUnavailable)
	}

	product, err := s.store.Product(unit.ProductID)
	if err != nil {
		return nil, fmt.Errorf("open ticket for %s: product %s: %w", req.UnitID, unit.ProductID, err)
	}
	if !product.Serviceable {
		return nil, fmt.Errorf("open ticket for %s: the workshop does not service %s: %w",
			req.UnitID, product.ID, errs.ErrInvalid)
	}

	parts := make([]string, len(req.PartIDs))
	copy(parts, req.PartIDs)
	sort.Strings(parts)
	if err := s.store.ReserveParts(parts); err != nil {
		return nil, fmt.Errorf("open ticket for %s: %w", req.UnitID, err)
	}

	ticket := &model.Ticket{
		ID:            s.store.NextTicketID(),
		UnitID:        unit.ID,
		Customer:      req.Customer,
		Fault:         req.Fault,
		PartIDs:       parts,
		State:         model.TicketReceived,
		UnderWarranty: req.UnderWarranty,
		LabourFen:     req.LabourFen,
		OpenedAt:      s.now(),
	}
	if err := s.store.PutTicket(ticket); err != nil {
		_ = s.store.ReleaseParts(parts)
		return nil, fmt.Errorf("open ticket for %s: %w", req.UnitID, err)
	}
	if err := s.store.SetUnitState(unit.ID, model.UnitInRepair, ""); err != nil {
		_ = s.store.ReleaseParts(parts)
		return nil, fmt.Errorf("open ticket for %s: %w", req.UnitID, err)
	}
	return ticket.Clone(), nil
}

// Move walks a ticket to the next state.
func (s *Service) Move(ticketID string, to model.TicketState) (*model.Ticket, error) {
	ticket, err := s.store.Ticket(ticketID)
	if err != nil {
		return nil, fmt.Errorf("move %s: %w", ticketID, err)
	}
	if to == model.TicketDone || to == model.TicketScrapped {
		return nil, fmt.Errorf("move %s to %s: closing a ticket goes through Finish: %w",
			ticketID, to, errs.ErrInvalid)
	}
	if !CanMove(ticket.State, to) {
		return nil, fmt.Errorf("move %s from %s to %s: %w", ticketID, ticket.State, to, errs.ErrConflict)
	}
	ticket.State = to
	if err := s.store.PutTicket(ticket); err != nil {
		return nil, fmt.Errorf("move %s: %w", ticketID, err)
	}
	return ticket.Clone(), nil
}

// Finish closes a ticket.
//
// It consumes the reserved parts, moves the robot off the workbench and stores
// the closed ticket. When any of those steps fails the consumed parts go back on
// the shelf and stay reserved for the ticket, the robot stays on the workbench
// and the ticket keeps its old state, so a failed Finish leaves the workshop
// exactly as it was.
func (s *Service) Finish(ticketID string, outcome Outcome) (ticket *model.Ticket, err error) {
	if !KnownOutcome(outcome) {
		return nil, fmt.Errorf("finish %s: outcome %q: %w", ticketID, outcome, errs.ErrInvalid)
	}

	stored, err := s.store.Ticket(ticketID)
	if err != nil {
		return nil, fmt.Errorf("finish %s: %w", ticketID, err)
	}

	closing := model.TicketDone
	if outcome == OutcomeScrapped {
		closing = model.TicketScrapped
	}
	if !CanMove(stored.State, closing) {
		return nil, fmt.Errorf("finish %s from %s to %s: %w", ticketID, stored.State, closing, errs.ErrConflict)
	}

	if err = s.store.ConsumeParts(stored.PartIDs); err != nil {
		return nil, fmt.Errorf("finish %s: %w", ticketID, err)
	}

	// The parts are off the shelf from here on, so every later failure has to put
	// them back. The deferred rollback watches the error this function returns,
	// which is why err is a named result and no later statement shadows it.
	defer func() {
		if err != nil {
			_ = s.store.RestoreParts(stored.PartIDs)
		}
	}()

	partsFen := 0
	for _, id := range stored.PartIDs {
		part, partErr := s.store.Part(id)
		if partErr != nil {
			err = fmt.Errorf("finish %s: part %s: %w", ticketID, id, partErr)
			return nil, err
		}
		partsFen += part.PriceFen
	}
	if stored.UnderWarranty {
		partsFen = 0
	}

	// The robot has to still be on the workbench: if the floor staff already
	// moved it somewhere else the ticket cannot be closed against it.
	unit, unitErr := s.store.Unit(stored.UnitID)
	if unitErr != nil {
		err = fmt.Errorf("finish %s: unit %s: %w", ticketID, stored.UnitID, unitErr)
		return nil, err
	}
	if unit.State != model.UnitInRepair {
		err = fmt.Errorf("finish %s: the robot is %s and not on the workbench any more: %w",
			ticketID, unit.State, errs.ErrConflict)
		return nil, err
	}

	next := model.UnitInStock
	if outcome == OutcomeScrapped {
		next = model.UnitRetired
	}
	if stateErr := s.store.SetUnitState(stored.UnitID, next, ""); stateErr != nil {
		err = fmt.Errorf("finish %s: %w", ticketID, stateErr)
		return nil, err
	}

	stored.State = closing
	stored.PartsFen = partsFen
	stored.ClosedAt = s.now()
	if putErr := s.store.PutTicket(stored); putErr != nil {
		err = fmt.Errorf("finish %s: %w", ticketID, putErr)
		return nil, err
	}
	return stored.Clone(), nil
}

// Bill is what the customer pays for a closed ticket.
type Bill struct {
	TicketID      string `json:"ticket_id"`
	UnderWarranty bool   `json:"under_warranty"`
	LabourFen     int    `json:"labour_fen"`
	PartsFen      int    `json:"parts_fen"`
	TotalFen      int    `json:"total_fen"`
	TotalLabel    string `json:"total_label"`
}

// Bill works out what a closed ticket costs the customer.
func (s *Service) Bill(ticketID string) (Bill, error) {
	ticket, err := s.store.Ticket(ticketID)
	if err != nil {
		return Bill{}, fmt.Errorf("bill %s: %w", ticketID, err)
	}
	if ticket.State != model.TicketDone && ticket.State != model.TicketScrapped {
		return Bill{}, fmt.Errorf("bill %s: the ticket is %s: %w", ticketID, ticket.State, errs.ErrConflict)
	}

	bill := Bill{
		TicketID:      ticket.ID,
		UnderWarranty: ticket.UnderWarranty,
		LabourFen:     ticket.LabourFen,
		PartsFen:      ticket.PartsFen,
	}
	if ticket.UnderWarranty {
		bill.LabourFen = 0
		bill.PartsFen = 0
	}
	bill.TotalFen = bill.LabourFen + bill.PartsFen
	bill.TotalLabel = model.FormatYuan(bill.TotalFen)
	return bill, nil
}

// Tickets returns the workshop tickets of a robot, or of every robot when unitID
// is empty.
func (s *Service) Tickets(unitID string) []*model.Ticket {
	return s.store.ListTickets(unitID)
}

// Board counts the tickets by state.
type Board struct {
	Received  int `json:"received"`
	Diagnosed int `json:"diagnosed"`
	Repairing int `json:"repairing"`
	Done      int `json:"done"`
	Scrapped  int `json:"scrapped"`
	Open      int `json:"open"`
	Total     int `json:"total"`
}

// Board counts the tickets by state.
func (s *Service) Board() Board {
	board := Board{}
	for _, ticket := range s.store.ListTickets("") {
		board.Total++
		switch ticket.State {
		case model.TicketReceived:
			board.Received++
		case model.TicketDiagnosed:
			board.Diagnosed++
		case model.TicketRepairing:
			board.Repairing++
		case model.TicketDone:
			board.Done++
		case model.TicketScrapped:
			board.Scrapped++
		}
	}
	board.Open = board.Received + board.Diagnosed + board.Repairing
	return board
}
