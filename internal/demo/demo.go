// Package demo runs the timetable of the showroom.
//
// The 1600 square metre floor is split into zones, one per scene: the dance
// stage, the companion dog pen, the wok station, the care ward, the cobot cell
// and the coding corner. Every zone runs one demonstration per staffed hour, and
// the board on the wall shows the whole day zone by zone.
package demo

import (
	"fmt"
	"sort"

	"robot4s/internal/errs"
	"robot4s/internal/model"
	"robot4s/internal/store"
)

// Request is the payload accepted by Schedule.
type Request struct {
	ZoneID    string `json:"zone_id"`
	ProductID string `json:"product_id"`
	Date      string `json:"date"`
	StartHour int    `json:"start_hour"`
	Title     string `json:"title"`
}

// Service keeps the showroom timetable.
type Service struct {
	store *store.Store
}

// New builds a demo service.
func New(st *store.Store) *Service {
	return &Service{store: st}
}

// Schedule puts one demonstration on the timetable.
func (s *Service) Schedule(req Request) (*model.DemoSlot, error) {
	zone, err := s.store.Zone(req.ZoneID)
	if err != nil {
		return nil, fmt.Errorf("schedule in %s: %w", req.ZoneID, err)
	}
	if !zone.Open() {
		return nil, fmt.Errorf("schedule in %s: the zone is %s: %w", zone.ID, zone.Status, errs.ErrClosed)
	}

	product, err := s.store.Product(req.ProductID)
	if err != nil {
		return nil, fmt.Errorf("schedule in %s: product %s: %w", req.ZoneID, req.ProductID, err)
	}
	if product.Category != zone.Category {
		return nil, fmt.Errorf("schedule in %s: %s is a %s model, the zone runs %s: %w",
			zone.ID, product.ID, product.Category, zone.Category, errs.ErrInvalid)
	}
	if _, err := model.ParseDate(req.Date); err != nil {
		return nil, fmt.Errorf("schedule in %s: date %q: %w", zone.ID, req.Date, errs.ErrInvalid)
	}
	if req.StartHour < zone.OpenHour || req.StartHour >= zone.ShutHour {
		return nil, fmt.Errorf("schedule in %s: %02d:00 is outside %02d:00-%02d:00: %w",
			zone.ID, req.StartHour, zone.OpenHour, zone.ShutHour, errs.ErrInvalid)
	}

	id := slotID(zone.ID, req.Date, req.StartHour)
	if _, err := s.store.Slot(id); err == nil {
		return nil, fmt.Errorf("schedule in %s at %02d:00 on %s: %w",
			zone.ID, req.StartHour, req.Date, errs.ErrConflict)
	}

	title := req.Title
	if title == "" {
		title = product.Name
	}
	slot := &model.DemoSlot{
		ID:        id,
		ZoneID:    zone.ID,
		ProductID: product.ID,
		Date:      req.Date,
		StartHour: req.StartHour,
		Title:     title,
	}
	if err := s.store.PutSlot(slot); err != nil {
		return nil, fmt.Errorf("schedule in %s: %w", zone.ID, err)
	}
	return slot.Clone(), nil
}

// Cancel takes one demonstration off the timetable.
func (s *Service) Cancel(slotID string) error {
	if err := s.store.DeleteSlot(slotID); err != nil {
		return fmt.Errorf("cancel %s: %w", slotID, err)
	}
	return nil
}

// SignUp adds visitors to a demonstration.
func (s *Service) SignUp(slotID string, visitors int) (*model.DemoSlot, error) {
	if visitors <= 0 {
		return nil, fmt.Errorf("sign up for %s: visitors must be positive: %w", slotID, errs.ErrInvalid)
	}
	slot, err := s.store.Slot(slotID)
	if err != nil {
		return nil, fmt.Errorf("sign up for %s: %w", slotID, err)
	}
	zone, err := s.store.Zone(slot.ZoneID)
	if err != nil {
		return nil, fmt.Errorf("sign up for %s: zone %s: %w", slotID, slot.ZoneID, err)
	}
	if slot.Booked+visitors > zone.Seats {
		return nil, fmt.Errorf("sign up for %s: %d of %d seats are taken: %w",
			slotID, slot.Booked, zone.Seats, errs.ErrConflict)
	}
	slot.Booked += visitors
	if err := s.store.PutSlot(slot); err != nil {
		return nil, fmt.Errorf("sign up for %s: %w", slotID, err)
	}
	return slot.Clone(), nil
}

// Slots returns the timetable entries that match a filter.
func (s *Service) Slots(filter store.SlotFilter) []*model.DemoSlot {
	return s.store.ListSlots(filter)
}

// ZoneBoard is one zone's row on the wall board.
type ZoneBoard struct {
	ZoneID   string           `json:"zone_id"`
	Name     string           `json:"name"`
	Category model.Category   `json:"category"`
	Status   model.ZoneStatus `json:"status"`
	AreaSqm  int              `json:"area_sqm"`
	// Hours lists the staffed hours of the zone in order.
	Hours []int `json:"hours"`
	// Slots lists the demonstrations of the zone, earliest first.
	Slots []*model.DemoSlot `json:"slots"`
	// FreeHours lists the staffed hours that have no demonstration yet.
	FreeHours []int `json:"free_hours"`
	// Booked counts the visitors who signed up across the zone.
	Booked int `json:"booked"`
}

// Board is the whole wall board of one day.
type Board struct {
	Date string `json:"date"`
	// Zones lists every zone of the showroom, sorted by identifier.
	Zones []ZoneBoard `json:"zones"`
	// Slots counts the demonstrations of the day.
	Slots int `json:"slots"`
	// Booked counts the visitors of the day.
	Booked int `json:"booked"`
	// ClosedZones counts the zones that take no demonstrations right now.
	ClosedZones int `json:"closed_zones"`
}

// Board builds the wall board of one day.
//
// Every zone of the showroom gets a row, whether it is open or not: a zone that
// went into renovation may still carry demonstrations that were put on the
// timetable earlier, and the desk has to see them in order to move them.
func (s *Service) Board(date string) (Board, error) {
	if _, err := model.ParseDate(date); err != nil {
		return Board{}, fmt.Errorf("board %q: %w", date, errs.ErrInvalid)
	}

	zones := s.store.ListZones()
	slots := s.store.ListSlots(store.SlotFilter{Date: date})

	// byZone indexes the demonstrations of the day by zone and then by hour. The
	// inner index is created on first use, so a zone that is not open any more
	// still gets one as soon as one of its demonstrations shows up.
	byZone := make(map[string]map[int]*model.DemoSlot, len(zones))
	for _, slot := range slots {
		hours, ok := byZone[slot.ZoneID]
		if !ok {
			hours = map[int]*model.DemoSlot{}
			byZone[slot.ZoneID] = hours
		}
		hours[slot.StartHour] = slot
	}

	board := Board{Date: date, Zones: make([]ZoneBoard, 0, len(zones))}
	for _, zone := range zones {
		row := ZoneBoard{
			ZoneID:    zone.ID,
			Name:      zone.Name,
			Category:  zone.Category,
			Status:    zone.Status,
			AreaSqm:   zone.AreaSqm,
			Hours:     make([]int, 0, zone.OpenHours()),
			Slots:     make([]*model.DemoSlot, 0, zone.OpenHours()),
			FreeHours: make([]int, 0, zone.OpenHours()),
		}
		if !zone.Open() {
			board.ClosedZones++
		}

		hours := byZone[zone.ID]
		for hour := zone.OpenHour; hour < zone.ShutHour; hour++ {
			row.Hours = append(row.Hours, hour)
			slot, ok := hours[hour]
			if !ok {
				row.FreeHours = append(row.FreeHours, hour)
				continue
			}
			row.Slots = append(row.Slots, slot)
			row.Booked += slot.Booked
		}

		// A demonstration that sits outside the staffed window of the zone still
		// belongs on the board.
		for hour, slot := range hours {
			if hour < zone.OpenHour || hour >= zone.ShutHour {
				row.Slots = append(row.Slots, slot)
				row.Booked += slot.Booked
			}
		}
		sort.Slice(row.Slots, func(i, j int) bool { return row.Slots[i].StartHour < row.Slots[j].StartHour })

		board.Slots += len(row.Slots)
		board.Booked += row.Booked
		board.Zones = append(board.Zones, row)
	}
	return board, nil
}

// Fill puts one demonstration into every free hour of every open zone of a day.
func (s *Service) Fill(date string) (int, error) {
	board, err := s.Board(date)
	if err != nil {
		return 0, err
	}

	placed := 0
	for _, row := range board.Zones {
		if row.Status != model.ZoneOpen {
			continue
		}
		products := s.productsOf(row.Category)
		if len(products) == 0 {
			continue
		}
		for i, hour := range row.FreeHours {
			product := products[i%len(products)]
			if _, err := s.Schedule(Request{
				ZoneID:    row.ZoneID,
				ProductID: product.ID,
				Date:      date,
				StartHour: hour,
			}); err != nil {
				return placed, err
			}
			placed++
		}
	}
	return placed, nil
}

// productsOf returns the models of one scene, sorted by identifier.
func (s *Service) productsOf(category model.Category) []model.Product {
	all := s.store.ListProducts()
	out := make([]model.Product, 0, len(all))
	for _, product := range all {
		if product.Category == category {
			out = append(out, product)
		}
	}
	return out
}

func slotID(zoneID, date string, hour int) string {
	return fmt.Sprintf("%s-%s-%02d", zoneID, date, hour)
}
