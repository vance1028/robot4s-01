// Package rental keeps the rental book of the store: who took which robot home,
// for how long, and whether it is back.
package rental

import (
	"fmt"

	"robot4s/internal/errs"
	"robot4s/internal/model"
	"robot4s/internal/pricing"
	"robot4s/internal/store"
)

// Request is the payload accepted by Book.
type Request struct {
	UnitID   string `json:"unit_id"`
	Customer string `json:"customer"`
	From     string `json:"from"`
	To       string `json:"to"`
}

// Service books and settles rentals.
type Service struct {
	store *store.Store
}

// New builds a rental service.
func New(st *store.Store) *Service {
	return &Service{store: st}
}

// Quote prices a rental without booking it.
func (s *Service) Quote(unitID, from, to string) (pricing.Quote, error) {
	unit, err := s.store.Unit(unitID)
	if err != nil {
		return pricing.Quote{}, fmt.Errorf("quote %s: %w", unitID, err)
	}
	product, err := s.store.Product(unit.ProductID)
	if err != nil {
		return pricing.Quote{}, fmt.Errorf("quote %s: product %s: %w", unitID, unit.ProductID, err)
	}
	return pricing.Price(product, pricing.Request{ProductID: product.ID, From: from, To: to})
}

// Book takes a robot out of stock and writes the rental into the book.
func (s *Service) Book(req Request) (*model.Rental, error) {
	if req.Customer == "" {
		return nil, fmt.Errorf("book %s: customer is required: %w", req.UnitID, errs.ErrInvalid)
	}

	unit, err := s.store.Unit(req.UnitID)
	if err != nil {
		return nil, fmt.Errorf("book %s: %w", req.UnitID, err)
	}
	if unit.State != model.UnitInStock {
		return nil, fmt.Errorf("book %s: the robot is %s: %w", req.UnitID, unit.State, errs.ErrUnavailable)
	}

	product, err := s.store.Product(unit.ProductID)
	if err != nil {
		return nil, fmt.Errorf("book %s: product %s: %w", req.UnitID, unit.ProductID, err)
	}

	quote, err := pricing.Price(product, pricing.Request{ProductID: product.ID, From: req.From, To: req.To})
	if err != nil {
		return nil, fmt.Errorf("book %s: %w", req.UnitID, err)
	}

	rental := &model.Rental{
		ID:           s.store.NextRentalID(),
		UnitID:       unit.ID,
		Customer:     req.Customer,
		From:         req.From,
		To:           req.To,
		Days:         quote.Days,
		RentFen:      quote.RentFen,
		InsuranceFen: quote.InsuranceFen,
		DepositFen:   quote.DepositFen,
		TotalFen:     quote.TotalFen,
		State:        model.RentalOut,
	}
	if err := s.store.PutRental(rental); err != nil {
		return nil, fmt.Errorf("book %s: %w", req.UnitID, err)
	}
	if err := s.store.SetUnitState(unit.ID, model.UnitRentedOut, ""); err != nil {
		return nil, fmt.Errorf("book %s: %w", req.UnitID, err)
	}
	return rental.Clone(), nil
}

// Return brings a robot home and settles the deposit.
func (s *Service) Return(rentalID, returnedOn string, damageFen int) (pricing.Refund, error) {
	rental, err := s.store.Rental(rentalID)
	if err != nil {
		return pricing.Refund{}, fmt.Errorf("return %s: %w", rentalID, err)
	}
	if rental.State != model.RentalOut {
		return pricing.Refund{}, fmt.Errorf("return %s: the rental is %s: %w", rentalID, rental.State, errs.ErrConflict)
	}

	unit, err := s.store.Unit(rental.UnitID)
	if err != nil {
		return pricing.Refund{}, fmt.Errorf("return %s: %w", rentalID, err)
	}
	product, err := s.store.Product(unit.ProductID)
	if err != nil {
		return pricing.Refund{}, fmt.Errorf("return %s: product %s: %w", rentalID, unit.ProductID, err)
	}

	refund, err := pricing.Settle(rental, product, returnedOn, damageFen)
	if err != nil {
		return pricing.Refund{}, err
	}

	rental.State = model.RentalReturned
	if err := s.store.PutRental(rental); err != nil {
		return pricing.Refund{}, fmt.Errorf("return %s: %w", rentalID, err)
	}

	next := model.UnitInStock
	if damageFen > 0 {
		next = model.UnitInRepair
	}
	if err := s.store.SetUnitState(rental.UnitID, next, ""); err != nil {
		return pricing.Refund{}, fmt.Errorf("return %s: %w", rentalID, err)
	}
	return refund, nil
}

// Rentals returns the rental book of a robot, or of every robot when unitID is
// empty.
func (s *Service) Rentals(unitID string) []*model.Rental {
	return s.store.ListRentals(unitID)
}

// Open returns the rentals that are still out.
func (s *Service) Open() []*model.Rental {
	all := s.store.ListRentals("")
	out := make([]*model.Rental, 0, len(all))
	for _, rental := range all {
		if rental.State == model.RentalOut {
			out = append(out, rental)
		}
	}
	return out
}

// Totals sums the rental book.
type Totals struct {
	Orders int `json:"orders"`
	Out    int `json:"out"`
	Days   int `json:"days"`
	// RentFen is the rent of every order, in fen.
	RentFen int `json:"rent_fen"`
	// DepositFen is the deposit held by the orders that are still out, in fen.
	DepositFen int    `json:"deposit_fen"`
	RentLabel  string `json:"rent_label"`
}

// Totals sums the rental book.
func (s *Service) Totals() Totals {
	totals := Totals{}
	for _, rental := range s.store.ListRentals("") {
		totals.Orders++
		totals.Days += rental.Days
		totals.RentFen += rental.RentFen
		if rental.State == model.RentalOut {
			totals.Out++
			totals.DepositFen += rental.DepositFen
		}
	}
	totals.RentLabel = model.FormatYuan(totals.RentFen)
	return totals
}
