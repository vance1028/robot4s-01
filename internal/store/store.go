// Package store is the in-memory persistence layer of robot4s.
//
// Reads hand out clones so callers cannot mutate stored records by accident;
// writes take the store lock for the whole operation.
package store

import (
	"fmt"
	"sort"
	"sync"

	"robot4s/internal/errs"
	"robot4s/internal/model"
)

// Store keeps every robot4s record in memory.
type Store struct {
	mu       sync.RWMutex
	brands   map[string]model.Brand
	products map[string]model.Product
	units    map[string]*model.Unit
	zones    map[string]model.Zone
	slots    map[string]*model.DemoSlot
	rentals  map[string]*model.Rental
	tickets  map[string]*model.Ticket
	parts    map[string]model.Part

	rentalSeq int
	ticketSeq int
}

// New returns an empty store.
func New() *Store {
	return &Store{
		brands:   map[string]model.Brand{},
		products: map[string]model.Product{},
		units:    map[string]*model.Unit{},
		zones:    map[string]model.Zone{},
		slots:    map[string]*model.DemoSlot{},
		rentals:  map[string]*model.Rental{},
		tickets:  map[string]*model.Ticket{},
		parts:    map[string]model.Part{},
	}
}

// NextRentalID hands out the next rental number.
func (s *Store) NextRentalID() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rentalSeq++
	return fmt.Sprintf("R-%06d", s.rentalSeq)
}

// NextTicketID hands out the next workshop ticket number.
func (s *Store) NextTicketID() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.ticketSeq++
	return fmt.Sprintf("W-%06d", s.ticketSeq)
}

// PutBrand stores a brand.
func (s *Store) PutBrand(brand model.Brand) error {
	if brand.ID == "" {
		return fmt.Errorf("put brand: id is required: %w", errs.ErrInvalid)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.brands[brand.ID] = brand
	return nil
}

// Brand returns one brand.
func (s *Store) Brand(id string) (model.Brand, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	brand, ok := s.brands[id]
	if !ok {
		return model.Brand{}, errs.ErrNotFound
	}
	return brand, nil
}

// ListBrands returns every brand sorted by identifier.
func (s *Store) ListBrands() []model.Brand {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.Brand, 0, len(s.brands))
	for _, brand := range s.brands {
		out = append(out, brand)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// PutProduct stores a product.
func (s *Store) PutProduct(product model.Product) error {
	if product.ID == "" {
		return fmt.Errorf("put product: id is required: %w", errs.ErrInvalid)
	}
	if product.BrandID == "" {
		return fmt.Errorf("put product %s: brand_id is required: %w", product.ID, errs.ErrInvalid)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.products[product.ID] = product
	return nil
}

// Product returns one product.
func (s *Store) Product(id string) (model.Product, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	product, ok := s.products[id]
	if !ok {
		return model.Product{}, errs.ErrNotFound
	}
	return product, nil
}

// ListProducts returns every product sorted by identifier.
func (s *Store) ListProducts() []model.Product {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.Product, 0, len(s.products))
	for _, product := range s.products {
		out = append(out, product)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// PutUnit stores a physical robot.
func (s *Store) PutUnit(unit *model.Unit) error {
	if unit == nil || unit.ID == "" {
		return fmt.Errorf("put unit: id is required: %w", errs.ErrInvalid)
	}
	if !model.KnownUnitState(unit.State) {
		return fmt.Errorf("put unit %s: state %q: %w", unit.ID, unit.State, errs.ErrInvalid)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.units[unit.ID] = unit.Clone()
	return nil
}

// Unit returns a clone of one physical robot.
func (s *Store) Unit(id string) (*model.Unit, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	unit, ok := s.units[id]
	if !ok {
		return nil, errs.ErrNotFound
	}
	return unit.Clone(), nil
}

// UnitFilter narrows a unit listing.
type UnitFilter struct {
	ProductID string
	ZoneID    string
	State     model.UnitState
}

func (f UnitFilter) matches(unit *model.Unit) bool {
	if f.ProductID != "" && unit.ProductID != f.ProductID {
		return false
	}
	if f.ZoneID != "" && unit.ZoneID != f.ZoneID {
		return false
	}
	if f.State != "" && unit.State != f.State {
		return false
	}
	return true
}

// ListUnits returns matching robots sorted by identifier.
func (s *Store) ListUnits(filter UnitFilter) []*model.Unit {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*model.Unit, 0, len(s.units))
	for _, unit := range s.units {
		if filter.matches(unit) {
			out = append(out, unit.Clone())
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// SetUnitState moves a robot to a new state, optionally onto a showroom zone.
func (s *Store) SetUnitState(unitID string, state model.UnitState, zoneID string) error {
	if !model.KnownUnitState(state) {
		return fmt.Errorf("set unit %s: state %q: %w", unitID, state, errs.ErrInvalid)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	unit, ok := s.units[unitID]
	if !ok {
		return fmt.Errorf("set unit %s: %w", unitID, errs.ErrNotFound)
	}
	unit.State = state
	unit.ZoneID = zoneID
	return nil
}

// PutZone stores a showroom zone.
func (s *Store) PutZone(zone model.Zone) error {
	if zone.ID == "" {
		return fmt.Errorf("put zone: id is required: %w", errs.ErrInvalid)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.zones[zone.ID] = zone
	return nil
}

// Zone returns one showroom zone.
func (s *Store) Zone(id string) (model.Zone, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	zone, ok := s.zones[id]
	if !ok {
		return model.Zone{}, errs.ErrNotFound
	}
	return zone, nil
}

// ListZones returns every showroom zone sorted by identifier.
func (s *Store) ListZones() []model.Zone {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.Zone, 0, len(s.zones))
	for _, zone := range s.zones {
		out = append(out, zone)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// PutSlot stores a demonstration.
func (s *Store) PutSlot(slot *model.DemoSlot) error {
	if slot == nil || slot.ID == "" {
		return fmt.Errorf("put demo slot: id is required: %w", errs.ErrInvalid)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.slots[slot.ID] = slot.Clone()
	return nil
}

// Slot returns a clone of one demonstration.
func (s *Store) Slot(id string) (*model.DemoSlot, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	slot, ok := s.slots[id]
	if !ok {
		return nil, errs.ErrNotFound
	}
	return slot.Clone(), nil
}

// SlotFilter narrows a demonstration listing.
type SlotFilter struct {
	ZoneID    string
	ProductID string
	Date      string
}

func (f SlotFilter) matches(slot *model.DemoSlot) bool {
	if f.ZoneID != "" && slot.ZoneID != f.ZoneID {
		return false
	}
	if f.ProductID != "" && slot.ProductID != f.ProductID {
		return false
	}
	if f.Date != "" && slot.Date != f.Date {
		return false
	}
	return true
}

// ListSlots returns matching demonstrations sorted by date, hour and zone.
func (s *Store) ListSlots(filter SlotFilter) []*model.DemoSlot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*model.DemoSlot, 0, len(s.slots))
	for _, slot := range s.slots {
		if filter.matches(slot) {
			out = append(out, slot.Clone())
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Date != out[j].Date {
			return out[i].Date < out[j].Date
		}
		if out[i].StartHour != out[j].StartHour {
			return out[i].StartHour < out[j].StartHour
		}
		if out[i].ZoneID != out[j].ZoneID {
			return out[i].ZoneID < out[j].ZoneID
		}
		return out[i].ID < out[j].ID
	})
	return out
}

// DeleteSlot drops a demonstration.
func (s *Store) DeleteSlot(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.slots[id]; !ok {
		return fmt.Errorf("delete demo slot %s: %w", id, errs.ErrNotFound)
	}
	delete(s.slots, id)
	return nil
}

// PutRental stores a rental order.
func (s *Store) PutRental(rental *model.Rental) error {
	if rental == nil || rental.ID == "" {
		return fmt.Errorf("put rental: id is required: %w", errs.ErrInvalid)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.rentals[rental.ID] = rental.Clone()
	return nil
}

// Rental returns a clone of one rental order.
func (s *Store) Rental(id string) (*model.Rental, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	rental, ok := s.rentals[id]
	if !ok {
		return nil, errs.ErrNotFound
	}
	return rental.Clone(), nil
}

// ListRentals returns the rental orders of a robot, or of every robot when
// unitID is empty, sorted by identifier.
func (s *Store) ListRentals(unitID string) []*model.Rental {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*model.Rental, 0, len(s.rentals))
	for _, rental := range s.rentals {
		if unitID != "" && rental.UnitID != unitID {
			continue
		}
		out = append(out, rental.Clone())
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// PutTicket stores a workshop ticket.
func (s *Store) PutTicket(ticket *model.Ticket) error {
	if ticket == nil || ticket.ID == "" {
		return fmt.Errorf("put ticket: id is required: %w", errs.ErrInvalid)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.tickets[ticket.ID] = ticket.Clone()
	return nil
}

// Ticket returns a clone of one workshop ticket.
func (s *Store) Ticket(id string) (*model.Ticket, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	ticket, ok := s.tickets[id]
	if !ok {
		return nil, errs.ErrNotFound
	}
	return ticket.Clone(), nil
}

// ListTickets returns the workshop tickets of a robot, or of every robot when
// unitID is empty, sorted by identifier.
func (s *Store) ListTickets(unitID string) []*model.Ticket {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]*model.Ticket, 0, len(s.tickets))
	for _, ticket := range s.tickets {
		if unitID != "" && ticket.UnitID != unitID {
			continue
		}
		out = append(out, ticket.Clone())
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// PutPart stores a spare part.
func (s *Store) PutPart(part model.Part) error {
	if part.ID == "" {
		return fmt.Errorf("put part: id is required: %w", errs.ErrInvalid)
	}
	if part.OnShelf < 0 || part.Reserved < 0 {
		return fmt.Errorf("put part %s: negative counts: %w", part.ID, errs.ErrInvalid)
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.parts[part.ID] = part
	return nil
}

// Part returns one spare part.
func (s *Store) Part(id string) (model.Part, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	part, ok := s.parts[id]
	if !ok {
		return model.Part{}, errs.ErrNotFound
	}
	return part, nil
}

// ListParts returns every spare part sorted by identifier.
func (s *Store) ListParts() []model.Part {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]model.Part, 0, len(s.parts))
	for _, part := range s.parts {
		out = append(out, part)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

// ReserveParts holds one of every listed part for a ticket.
//
// Either every part is reserved or none is.
func (s *Store) ReserveParts(partIDs []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, id := range partIDs {
		part, ok := s.parts[id]
		if !ok {
			return fmt.Errorf("reserve part %s: %w", id, errs.ErrNotFound)
		}
		if part.Available() <= 0 {
			return fmt.Errorf("reserve part %s: %w", id, errs.ErrOutOfStock)
		}
	}
	for _, id := range partIDs {
		part := s.parts[id]
		part.Reserved++
		s.parts[id] = part
	}
	return nil
}

// ReleaseParts gives reserved parts back to the shelf without consuming them.
func (s *Store) ReleaseParts(partIDs []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, id := range partIDs {
		part, ok := s.parts[id]
		if !ok {
			return fmt.Errorf("release part %s: %w", id, errs.ErrNotFound)
		}
		if part.Reserved > 0 {
			part.Reserved--
		}
		s.parts[id] = part
	}
	return nil
}

// ConsumeParts takes reserved parts off the shelf for good.
func (s *Store) ConsumeParts(partIDs []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, id := range partIDs {
		part, ok := s.parts[id]
		if !ok {
			return fmt.Errorf("consume part %s: %w", id, errs.ErrNotFound)
		}
		if part.Reserved <= 0 || part.OnShelf <= 0 {
			return fmt.Errorf("consume part %s: nothing reserved: %w", id, errs.ErrInvalid)
		}
	}
	for _, id := range partIDs {
		part := s.parts[id]
		part.Reserved--
		part.OnShelf--
		s.parts[id] = part
	}
	return nil
}

// RestoreParts undoes a ConsumeParts, putting the parts back on the shelf and
// holding them again for the ticket.
func (s *Store) RestoreParts(partIDs []string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, id := range partIDs {
		part, ok := s.parts[id]
		if !ok {
			return fmt.Errorf("restore part %s: %w", id, errs.ErrNotFound)
		}
		part.Reserved++
		part.OnShelf++
		s.parts[id] = part
	}
	return nil
}
