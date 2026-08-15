// Package report joins the catalogue, the showroom, the rental book and the
// workshop into the views the store manager looks at.
package report

import (
	"fmt"

	"robot4s/internal/catalog"
	"robot4s/internal/demo"
	"robot4s/internal/inventory"
	"robot4s/internal/model"
	"robot4s/internal/rental"
	"robot4s/internal/repair"
	"robot4s/internal/store"
)

// Service builds the reports.
type Service struct {
	store     *store.Store
	catalog   *catalog.Service
	inventory *inventory.Service
	demo      *demo.Service
	rental    *rental.Service
	repair    *repair.Service
}

// New builds a report service.
func New(
	st *store.Store,
	cat *catalog.Service,
	inv *inventory.Service,
	dem *demo.Service,
	ren *rental.Service,
	rep *repair.Service,
) *Service {
	return &Service{store: st, catalog: cat, inventory: inv, demo: dem, rental: ren, repair: rep}
}

// Overview is the front page of the store dashboard.
type Overview struct {
	Brands   int `json:"brands"`
	Products int `json:"products"`
	// RentableProducts counts the models that can be rented.
	RentableProducts int `json:"rentable_products"`
	// ServiceableProducts counts the models the workshop takes in.
	ServiceableProducts int `json:"serviceable_products"`
	Zones               int `json:"zones"`
	OpenZones           int `json:"open_zones"`
	// ShowroomSqm is the floor area of the showroom in square metres.
	ShowroomSqm int `json:"showroom_sqm"`
	// Units counts the physical robots on the books.
	Units int `json:"units"`
	// OnDisplay counts the robots standing in the showroom.
	OnDisplay int `json:"on_display"`
	// Parts counts the spare parts on the workshop shelf.
	Parts int `json:"parts"`
	// OpenTickets counts the workshop jobs that are not closed.
	OpenTickets int `json:"open_tickets"`
	// OpenRentals counts the robots that are with a customer.
	OpenRentals int `json:"open_rentals"`
}

// Overview computes the front page of the dashboard.
func (s *Service) Overview() Overview {
	overview := Overview{
		Brands: len(s.store.ListBrands()),
	}
	for _, product := range s.store.ListProducts() {
		overview.Products++
		if product.Rentable() {
			overview.RentableProducts++
		}
		if product.Serviceable {
			overview.ServiceableProducts++
		}
	}
	for _, zone := range s.store.ListZones() {
		overview.Zones++
		overview.ShowroomSqm += zone.AreaSqm
		if zone.Open() {
			overview.OpenZones++
		}
	}
	for _, unit := range s.store.ListUnits(store.UnitFilter{}) {
		overview.Units++
		if unit.State == model.UnitOnDisplay {
			overview.OnDisplay++
		}
	}
	for _, part := range s.store.ListParts() {
		overview.Parts += part.OnShelf
	}
	overview.OpenTickets = s.repair.Board().Open
	overview.OpenRentals = len(s.rental.Open())
	return overview
}

// SceneRow is one demo scene of the showroom with everything the store can do
// with it: look, buy, rent and repair.
type SceneRow struct {
	Category model.Category `json:"category"`
	// Zone names the zone built for the scene, empty when there is none.
	Zone string `json:"zone,omitempty"`
	// ZoneOpen reports whether that zone takes demonstrations.
	ZoneOpen bool `json:"zone_open"`
	Products int  `json:"products"`
	Brands   int  `json:"brands"`
	// Rentable counts the models of the scene that can be rented.
	Rentable int `json:"rentable"`
	// Serviceable counts the models of the scene the workshop takes in.
	Serviceable int `json:"serviceable"`
	// UnitsOnDisplay counts the robots of the scene standing in the showroom.
	UnitsOnDisplay int `json:"units_on_display"`
	// CheapestFen is the lowest sticker price of the scene, in fen.
	CheapestFen int `json:"cheapest_fen"`
	// CheapestLabel renders CheapestFen as yuan.
	CheapestLabel string `json:"cheapest_label"`
}

// Scenes breaks the store down by demo scene, in display order.
func (s *Service) Scenes() []SceneRow {
	rows := map[model.Category]*SceneRow{}
	for _, category := range model.Categories() {
		rows[category] = &SceneRow{Category: category}
	}

	brands := map[model.Category]map[string]struct{}{}
	for _, product := range s.store.ListProducts() {
		row, ok := rows[product.Category]
		if !ok {
			continue
		}
		row.Products++
		if product.Rentable() {
			row.Rentable++
		}
		if product.Serviceable {
			row.Serviceable++
		}
		if row.CheapestFen == 0 || product.ListPriceFen < row.CheapestFen {
			row.CheapestFen = product.ListPriceFen
		}
		if brands[product.Category] == nil {
			brands[product.Category] = map[string]struct{}{}
		}
		brands[product.Category][product.BrandID] = struct{}{}
	}

	for _, zone := range s.store.ListZones() {
		row, ok := rows[zone.Category]
		if !ok || row.Zone != "" {
			continue
		}
		row.Zone = zone.Name
		row.ZoneOpen = zone.Open()
	}

	products := map[string]model.Product{}
	for _, product := range s.store.ListProducts() {
		products[product.ID] = product
	}
	for _, unit := range s.store.ListUnits(store.UnitFilter{State: model.UnitOnDisplay}) {
		product, ok := products[unit.ProductID]
		if !ok {
			continue
		}
		if row, ok := rows[product.Category]; ok {
			row.UnitsOnDisplay++
		}
	}

	out := make([]SceneRow, 0, len(rows))
	for _, category := range model.Categories() {
		row := rows[category]
		row.Brands = len(brands[category])
		row.CheapestLabel = model.FormatYuan(row.CheapestFen)
		out = append(out, *row)
	}
	return out
}

// DayBoard is the showroom timetable of one day plus what it is worth.
type DayBoard struct {
	Date string `json:"date"`
	// Slots counts the demonstrations of the day.
	Slots int `json:"slots"`
	// Booked counts the visitors who signed up.
	Booked int `json:"booked"`
	// FreeHours counts the staffed hours of the open zones with nothing on.
	FreeHours int `json:"free_hours"`
	// ClosedZones counts the zones that take no demonstrations right now.
	ClosedZones int `json:"closed_zones"`
	// SlotsInClosedZones counts the demonstrations that are still on the
	// timetable of a zone that went into renovation.
	SlotsInClosedZones int `json:"slots_in_closed_zones"`
	// Rows lists the zones of the showroom, sorted by identifier.
	Rows []DayRow `json:"rows"`
}

// DayRow is one zone's line on the day board.
type DayRow struct {
	ZoneID    string           `json:"zone_id"`
	Name      string           `json:"name"`
	Status    model.ZoneStatus `json:"status"`
	AreaSqm   int              `json:"area_sqm"`
	Slots     int              `json:"slots"`
	Booked    int              `json:"booked"`
	FreeHours int              `json:"free_hours"`
	// Titles lists the demonstrations of the zone, earliest first.
	Titles []string `json:"titles"`
}

// Day builds the showroom board of one day.
func (s *Service) Day(date string) (DayBoard, error) {
	board, err := s.demo.Board(date)
	if err != nil {
		return DayBoard{}, err
	}

	out := DayBoard{
		Date:        board.Date,
		Slots:       board.Slots,
		Booked:      board.Booked,
		ClosedZones: board.ClosedZones,
		Rows:        make([]DayRow, 0, len(board.Zones)),
	}
	for _, zone := range board.Zones {
		row := DayRow{
			ZoneID:  zone.ZoneID,
			Name:    zone.Name,
			Status:  zone.Status,
			AreaSqm: zone.AreaSqm,
			Slots:   len(zone.Slots),
			Booked:  zone.Booked,
			Titles:  make([]string, 0, len(zone.Slots)),
		}
		for _, slot := range zone.Slots {
			row.Titles = append(row.Titles, fmt.Sprintf("%02d:00 %s", slot.StartHour, slot.Title))
		}
		if zone.Status == model.ZoneOpen {
			row.FreeHours = len(zone.FreeHours)
			out.FreeHours += row.FreeHours
		} else {
			out.SlotsInClosedZones += row.Slots
		}
		out.Rows = append(out.Rows, row)
	}
	return out, nil
}

// Money sums what the store took in.
type Money struct {
	// RentFen is the rent of every rental order, in fen.
	RentFen int `json:"rent_fen"`
	// DepositHeldFen is the deposit of the rentals that are still out, in fen.
	DepositHeldFen int `json:"deposit_held_fen"`
	// RepairFen is what the closed workshop tickets billed, in fen.
	RepairFen  int    `json:"repair_fen"`
	TotalFen   int    `json:"total_fen"`
	TotalLabel string `json:"total_label"`
}

// Money sums what the store took in.
func (s *Service) Money() Money {
	totals := s.rental.Totals()
	money := Money{RentFen: totals.RentFen, DepositHeldFen: totals.DepositFen}
	for _, ticket := range s.store.ListTickets("") {
		if ticket.State != model.TicketDone && ticket.State != model.TicketScrapped {
			continue
		}
		bill, err := s.repair.Bill(ticket.ID)
		if err != nil {
			continue
		}
		money.RepairFen += bill.TotalFen
	}
	money.TotalFen = money.RentFen + money.RepairFen
	money.TotalLabel = model.FormatYuan(money.TotalFen)
	return money
}

// Catalogue exposes the catalogue breakdown of the dashboard.
func (s *Service) Catalogue() []catalog.CategoryRow {
	return s.catalog.ByCategory()
}

// Stock exposes the robot counts of the dashboard.
func (s *Service) Stock() []inventory.StateRow {
	return s.inventory.Counts()
}

// Workshop exposes the workshop board of the dashboard.
func (s *Service) Workshop() repair.Board {
	return s.repair.Board()
}
