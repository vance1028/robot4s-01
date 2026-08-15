// Package model holds the robot4s domain types.
//
// robot4s is the back office of a robot 4S store that sits at the gate of the
// Jianhu robot industrial park: a 1600 square metre showroom, 73 brands and
// more than eleven hundred products. A visitor can watch a demo, buy a robot,
// rent one for a while, or bring a broken one in for repair, so the back office
// has to keep the catalogue, the demo timetable, the rental book and the
// workshop tickets lined up with each other.
package model

import (
	"fmt"
	"sort"
	"time"
)

// DateLayout is the calendar date layout used across the whole service.
const DateLayout = "2006-01-02"

// Brand is one robot maker the store carries.
type Brand struct {
	ID      string `json:"id"`
	Name    string `json:"name"`
	Country string `json:"country,omitempty"`
	// Tier ranks how prominently the brand is displayed, 1 being the front row.
	Tier int `json:"tier"`
	// Note carries a short marketing line.
	Note string `json:"note,omitempty"`
}

// Category groups the products by the scene they are demonstrated in.
type Category string

// Product categories, one per demo scene of the showroom.
const (
	CategoryDance      Category = "dance"
	CategoryCompanion  Category = "companion"
	CategoryCooking    Category = "cooking"
	CategoryCare       Category = "care"
	CategoryIndustrial Category = "industrial"
	CategoryEducation  Category = "education"
)

// Categories returns every category in display order.
func Categories() []Category {
	return []Category{
		CategoryDance,
		CategoryCompanion,
		CategoryCooking,
		CategoryCare,
		CategoryIndustrial,
		CategoryEducation,
	}
}

// KnownCategory reports whether value names a category the store carries.
func KnownCategory(value Category) bool {
	for _, category := range Categories() {
		if category == value {
			return true
		}
	}
	return false
}

// Product is one model in the catalogue.
type Product struct {
	ID       string   `json:"id"`
	BrandID  string   `json:"brand_id"`
	Name     string   `json:"name"`
	Category Category `json:"category"`
	// ListPriceFen is the sticker price in fen.
	ListPriceFen int `json:"list_price_fen"`
	// DailyRentFen is the rent of one day in fen. Zero means the model is not
	// for rent.
	DailyRentFen int `json:"daily_rent_fen"`
	// DepositFen is the deposit a rental asks for, in fen.
	DepositFen int `json:"deposit_fen"`
	// InsurancePerDayFen is the daily damage cover of a rental, in fen.
	InsurancePerDayFen int `json:"insurance_per_day_fen"`
	// WarrantyMonths is how long the store services the model for free.
	WarrantyMonths int `json:"warranty_months"`
	// Serviceable reports whether the workshop takes the model in for repair.
	Serviceable bool `json:"serviceable"`
}

// Rentable reports whether the model can be rented out.
func (p Product) Rentable() bool {
	return p.DailyRentFen > 0
}

// UnitState is where one physical robot is right now.
type UnitState string

// Unit states.
const (
	// UnitOnDisplay is standing in the showroom and can be demonstrated.
	UnitOnDisplay UnitState = "on_display"
	// UnitInStock is in the back room and can be sold or rented out.
	UnitInStock UnitState = "in_stock"
	// UnitRentedOut is with a customer.
	UnitRentedOut UnitState = "rented_out"
	// UnitInRepair is on the workbench.
	UnitInRepair UnitState = "in_repair"
	// UnitRetired has left the books.
	UnitRetired UnitState = "retired"
)

// KnownUnitState reports whether value names a state a unit can be in.
func KnownUnitState(value UnitState) bool {
	switch value {
	case UnitOnDisplay, UnitInStock, UnitRentedOut, UnitInRepair, UnitRetired:
		return true
	default:
		return false
	}
}

// Unit is one physical robot on the books.
type Unit struct {
	ID        string    `json:"id"`
	ProductID string    `json:"product_id"`
	Serial    string    `json:"serial"`
	State     UnitState `json:"state"`
	// ZoneID is the showroom zone a unit on display stands in.
	ZoneID string `json:"zone_id,omitempty"`
}

// Clone copies the unit value.
func (u *Unit) Clone() *Unit {
	if u == nil {
		return nil
	}
	out := *u
	return &out
}

// ZoneStatus reports whether a showroom zone is open for demos.
type ZoneStatus string

// Zone statuses.
const (
	// ZoneOpen is open for demos.
	ZoneOpen ZoneStatus = "open"
	// ZoneRenovating is being rebuilt and takes no new demos.
	ZoneRenovating ZoneStatus = "renovating"
)

// Zone is one part of the 1600 square metre showroom.
type Zone struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// AreaSqm is the floor area of the zone in square metres.
	AreaSqm int `json:"area_sqm"`
	// Category is the demo scene the zone is built for.
	Category Category   `json:"category"`
	Status   ZoneStatus `json:"status"`
	// OpenHour and ShutHour bound the hours the zone is staffed.
	OpenHour int `json:"open_hour"`
	ShutHour int `json:"shut_hour"`
	// Seats is how many visitors can watch one demo.
	Seats int `json:"seats"`
}

// Open reports whether the zone takes demos.
func (z Zone) Open() bool {
	return z.Status == ZoneOpen
}

// OpenHours returns the number of hours the zone is staffed per day.
func (z Zone) OpenHours() int {
	if z.ShutHour <= z.OpenHour {
		return 0
	}
	return z.ShutHour - z.OpenHour
}

// DemoSlot is one scheduled demonstration.
type DemoSlot struct {
	ID        string `json:"id"`
	ZoneID    string `json:"zone_id"`
	ProductID string `json:"product_id"`
	Date      string `json:"date"`
	StartHour int    `json:"start_hour"`
	// Title is the line the timetable shows.
	Title string `json:"title"`
	// Booked counts the visitors who signed up.
	Booked int `json:"booked"`
}

// Label renders the slot the way the timetable shows it.
func (s DemoSlot) Label() string {
	return fmt.Sprintf("%s %s %02d:00 %s", s.ZoneID, s.Date, s.StartHour, s.Title)
}

// Clone copies the slot value.
func (s *DemoSlot) Clone() *DemoSlot {
	if s == nil {
		return nil
	}
	out := *s
	return &out
}

// RentalState is where a rental order stands.
type RentalState string

// Rental states.
const (
	RentalBooked   RentalState = "booked"
	RentalOut      RentalState = "out"
	RentalReturned RentalState = "returned"
	RentalCanceled RentalState = "canceled"
)

// Rental is one rental order.
type Rental struct {
	ID       string `json:"id"`
	UnitID   string `json:"unit_id"`
	Customer string `json:"customer"`
	// From and To are the first and the last day of the rental, both included.
	From string `json:"from"`
	To   string `json:"to"`
	Days int    `json:"days"`
	// RentFen is the rent after the tier discount, in fen.
	RentFen int `json:"rent_fen"`
	// InsuranceFen is the damage cover of the whole rental, in fen.
	InsuranceFen int `json:"insurance_fen"`
	// DepositFen is the deposit the customer leaves, in fen.
	DepositFen int `json:"deposit_fen"`
	// TotalFen is what the customer pays at the counter, in fen.
	TotalFen int         `json:"total_fen"`
	State    RentalState `json:"state"`
}

// Clone copies the rental value.
func (r *Rental) Clone() *Rental {
	if r == nil {
		return nil
	}
	out := *r
	return &out
}

// TicketState is where a repair ticket stands.
type TicketState string

// Repair ticket states.
const (
	TicketReceived  TicketState = "received"
	TicketDiagnosed TicketState = "diagnosed"
	TicketRepairing TicketState = "repairing"
	TicketDone      TicketState = "done"
	TicketScrapped  TicketState = "scrapped"
)

// Ticket is one workshop job.
type Ticket struct {
	ID       string `json:"id"`
	UnitID   string `json:"unit_id"`
	Customer string `json:"customer"`
	Fault    string `json:"fault"`
	// PartIDs lists the spare parts the job reserved.
	PartIDs []string    `json:"part_ids"`
	State   TicketState `json:"state"`
	// UnderWarranty reports whether the store carries the cost.
	UnderWarranty bool `json:"under_warranty"`
	// LabourFen is the labour charge in fen.
	LabourFen int `json:"labour_fen"`
	// PartsFen is the cost of the consumed parts in fen.
	PartsFen int       `json:"parts_fen"`
	OpenedAt time.Time `json:"opened_at"`
	ClosedAt time.Time `json:"closed_at,omitempty"`
}

// Clone copies the ticket value, including its part list.
func (t *Ticket) Clone() *Ticket {
	if t == nil {
		return nil
	}
	out := *t
	if t.PartIDs != nil {
		out.PartIDs = make([]string, len(t.PartIDs))
		copy(out.PartIDs, t.PartIDs)
	}
	return &out
}

// Part is one spare part on the workshop shelf.
type Part struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// PriceFen is what the part costs the customer, in fen.
	PriceFen int `json:"price_fen"`
	// OnShelf counts how many are on the shelf right now.
	OnShelf int `json:"on_shelf"`
	// Reserved counts how many are held by open tickets.
	Reserved int `json:"reserved"`
}

// Available returns how many of the part a new ticket could still reserve.
func (p Part) Available() int {
	free := p.OnShelf - p.Reserved
	if free < 0 {
		return 0
	}
	return free
}

// ParseDate parses a calendar date in the service wide layout.
func ParseDate(value string) (time.Time, error) {
	return time.Parse(DateLayout, value)
}

// FormatDate renders a calendar date in the service wide layout.
func FormatDate(t time.Time) string {
	return t.Format(DateLayout)
}

// DaysInclusive returns the number of calendar days covered by from..to with
// both ends included. It reports an error when to is before from.
func DaysInclusive(from, to string) (int, error) {
	start, err := ParseDate(from)
	if err != nil {
		return 0, fmt.Errorf("from %q: %w", from, err)
	}
	end, err := ParseDate(to)
	if err != nil {
		return 0, fmt.Errorf("to %q: %w", to, err)
	}
	if end.Before(start) {
		return 0, fmt.Errorf("to %q is before from %q", to, from)
	}
	return int(end.Sub(start).Hours()/24) + 1, nil
}

// FormatYuan renders an amount in fen as yuan with two decimals.
func FormatYuan(fen int) string {
	negative := fen < 0
	if negative {
		fen = -fen
	}
	yuan := fen / 100
	rest := fen % 100
	sign := ""
	if negative {
		sign = "-"
	}
	return fmt.Sprintf("%s%d.%02d元", sign, yuan, rest)
}

// SortStrings orders a list of identifiers in place.
func SortStrings(values []string) {
	sort.Strings(values)
}
