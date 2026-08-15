// Package inventory keeps track of where every physical robot of the store is.
package inventory

import (
	"fmt"
	"sort"

	"robot4s/internal/errs"
	"robot4s/internal/model"
	"robot4s/internal/store"
)

// Service moves robots between the showroom, the back room and the workshop.
type Service struct {
	store *store.Store
}

// New builds an inventory service.
func New(st *store.Store) *Service {
	return &Service{store: st}
}

// Unit returns one robot.
func (s *Service) Unit(id string) (*model.Unit, error) {
	unit, err := s.store.Unit(id)
	if err != nil {
		return nil, fmt.Errorf("unit %s: %w", id, err)
	}
	return unit, nil
}

// Units returns the robots that match a filter.
func (s *Service) Units(filter store.UnitFilter) []*model.Unit {
	return s.store.ListUnits(filter)
}

// Display moves a robot onto a showroom zone.
func (s *Service) Display(unitID, zoneID string) (*model.Unit, error) {
	unit, err := s.store.Unit(unitID)
	if err != nil {
		return nil, fmt.Errorf("display %s: %w", unitID, err)
	}
	zone, err := s.store.Zone(zoneID)
	if err != nil {
		return nil, fmt.Errorf("display %s: zone %s: %w", unitID, zoneID, err)
	}
	if !zone.Open() {
		return nil, fmt.Errorf("display %s: zone %s is %s: %w", unitID, zone.ID, zone.Status, errs.ErrClosed)
	}
	// Whether the robot can be moved at all comes before whether the zone is the
	// right one for it.
	switch unit.State {
	case model.UnitOnDisplay, model.UnitInStock:
	default:
		return nil, fmt.Errorf("display %s: the robot is %s: %w", unitID, unit.State, errs.ErrUnavailable)
	}

	product, err := s.store.Product(unit.ProductID)
	if err != nil {
		return nil, fmt.Errorf("display %s: product %s: %w", unitID, unit.ProductID, err)
	}
	if product.Category != zone.Category {
		return nil, fmt.Errorf("display %s: %s is a %s model, zone %s runs %s: %w",
			unitID, product.ID, product.Category, zone.ID, zone.Category, errs.ErrInvalid)
	}

	if err := s.store.SetUnitState(unitID, model.UnitOnDisplay, zone.ID); err != nil {
		return nil, fmt.Errorf("display %s: %w", unitID, err)
	}
	return s.store.Unit(unitID)
}

// Stock takes a robot off the showroom floor and back into the back room.
func (s *Service) Stock(unitID string) (*model.Unit, error) {
	unit, err := s.store.Unit(unitID)
	if err != nil {
		return nil, fmt.Errorf("stock %s: %w", unitID, err)
	}
	switch unit.State {
	case model.UnitOnDisplay, model.UnitInStock:
	default:
		return nil, fmt.Errorf("stock %s: the robot is %s: %w", unitID, unit.State, errs.ErrUnavailable)
	}
	if err := s.store.SetUnitState(unitID, model.UnitInStock, ""); err != nil {
		return nil, fmt.Errorf("stock %s: %w", unitID, err)
	}
	return s.store.Unit(unitID)
}

// StateRow counts the robots in one state.
type StateRow struct {
	State model.UnitState `json:"state"`
	Units int             `json:"units"`
}

// Counts counts the robots by state, in a fixed order.
func (s *Service) Counts() []StateRow {
	counts := map[model.UnitState]int{}
	for _, unit := range s.store.ListUnits(store.UnitFilter{}) {
		counts[unit.State]++
	}
	order := []model.UnitState{
		model.UnitOnDisplay,
		model.UnitInStock,
		model.UnitRentedOut,
		model.UnitInRepair,
		model.UnitRetired,
	}
	out := make([]StateRow, 0, len(order))
	for _, state := range order {
		out = append(out, StateRow{State: state, Units: counts[state]})
	}
	return out
}

// Availability is how many robots of one model can be handed out.
type Availability struct {
	ProductID string `json:"product_id"`
	Name      string `json:"name"`
	OnDisplay int    `json:"on_display"`
	InStock   int    `json:"in_stock"`
	RentedOut int    `json:"rented_out"`
	InRepair  int    `json:"in_repair"`
	Retired   int    `json:"retired"`
	Total     int    `json:"total"`
}

// Availability reports how many robots of a model are where.
func (s *Service) Availability(productID string) (Availability, error) {
	product, err := s.store.Product(productID)
	if err != nil {
		return Availability{}, fmt.Errorf("availability of %s: %w", productID, err)
	}
	out := Availability{ProductID: product.ID, Name: product.Name}
	for _, unit := range s.store.ListUnits(store.UnitFilter{ProductID: productID}) {
		out.Total++
		switch unit.State {
		case model.UnitOnDisplay:
			out.OnDisplay++
		case model.UnitInStock:
			out.InStock++
		case model.UnitRentedOut:
			out.RentedOut++
		case model.UnitInRepair:
			out.InRepair++
		case model.UnitRetired:
			out.Retired++
		}
	}
	return out, nil
}

// ZoneRow counts the robots standing in one showroom zone.
type ZoneRow struct {
	ZoneID string   `json:"zone_id"`
	Name   string   `json:"name"`
	Units  int      `json:"units"`
	Serial []string `json:"serials"`
}

// ByZone counts the robots standing in every zone, sorted by zone.
func (s *Service) ByZone() []ZoneRow {
	rows := map[string]*ZoneRow{}
	for _, zone := range s.store.ListZones() {
		rows[zone.ID] = &ZoneRow{ZoneID: zone.ID, Name: zone.Name, Serial: []string{}}
	}
	for _, unit := range s.store.ListUnits(store.UnitFilter{State: model.UnitOnDisplay}) {
		row, ok := rows[unit.ZoneID]
		if !ok {
			continue
		}
		row.Units++
		row.Serial = append(row.Serial, unit.Serial)
	}
	out := make([]ZoneRow, 0, len(rows))
	for _, row := range rows {
		sort.Strings(row.Serial)
		out = append(out, *row)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ZoneID < out[j].ZoneID })
	return out
}
