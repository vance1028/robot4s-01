package report_test

import (
	"errors"
	"testing"
	"time"

	"robot4s/internal/catalog"
	"robot4s/internal/demo"
	"robot4s/internal/errs"
	"robot4s/internal/inventory"
	"robot4s/internal/model"
	"robot4s/internal/rental"
	"robot4s/internal/repair"
	"robot4s/internal/report"
	"robot4s/internal/seed"
	"robot4s/internal/store"
)

func fixedClock() time.Time {
	return time.Date(2026, time.April, 18, 9, 0, 0, 0, time.UTC)
}

func newService(t *testing.T) (*report.Service, *store.Store, *repair.Service, *rental.Service) {
	t.Helper()
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load the demo data set: %v", err)
	}
	cat := catalog.New(st, seed.PromoProductID)
	inv := inventory.New(st)
	dem := demo.New(st)
	ren := rental.New(st)
	rep := repair.New(st, fixedClock)
	return report.New(st, cat, inv, dem, ren, rep), st, rep, ren
}

func TestOverviewOfTheStore(t *testing.T) {
	service, _, _, _ := newService(t)
	overview := service.Overview()
	if overview.Brands != seed.Brands {
		t.Errorf("Brands = %d, want %d", overview.Brands, seed.Brands)
	}
	if overview.Products != seed.Products {
		t.Errorf("Products = %d, want %d", overview.Products, seed.Products)
	}
	if overview.ShowroomSqm != seed.ShowroomSqm {
		t.Errorf("ShowroomSqm = %d, want %d", overview.ShowroomSqm, seed.ShowroomSqm)
	}
	if overview.Zones != 7 {
		t.Errorf("Zones = %d, want 7", overview.Zones)
	}
	if overview.OpenZones != 5 {
		t.Errorf("OpenZones = %d, want 5", overview.OpenZones)
	}
	if overview.Units != 22 {
		t.Errorf("Units = %d, want 22", overview.Units)
	}
	if overview.OnDisplay != 11 {
		t.Errorf("OnDisplay = %d, want 11", overview.OnDisplay)
	}
	if overview.Parts != 40 {
		t.Errorf("Parts = %d, want 40", overview.Parts)
	}
	if overview.OpenTickets != 0 {
		t.Errorf("OpenTickets = %d, want 0", overview.OpenTickets)
	}
	if overview.OpenRentals != 0 {
		t.Errorf("OpenRentals = %d, want 0", overview.OpenRentals)
	}
	if overview.RentableProducts <= 0 || overview.RentableProducts >= overview.Products {
		t.Errorf("RentableProducts = %d of %d", overview.RentableProducts, overview.Products)
	}
	if overview.ServiceableProducts <= 0 || overview.ServiceableProducts >= overview.Products {
		t.Errorf("ServiceableProducts = %d of %d", overview.ServiceableProducts, overview.Products)
	}
}

func TestOverviewSeesTheWorkshopAndTheRentalBook(t *testing.T) {
	service, _, rep, ren := newService(t)
	if _, err := rep.Open(repair.Request{
		UnitID: "U-0008", Customer: "wang", Fault: "异响", PartIDs: []string{"SP-JOINT"},
	}); err != nil {
		t.Fatalf("Open returned %v", err)
	}
	if _, err := ren.Book(rental.Request{
		UnitID: "U-0005", Customer: "wang", From: "2026-04-20", To: "2026-04-26",
	}); err != nil {
		t.Fatalf("Book returned %v", err)
	}

	overview := service.Overview()
	if overview.OpenTickets != 1 {
		t.Errorf("OpenTickets = %d, want 1", overview.OpenTickets)
	}
	if overview.OpenRentals != 1 {
		t.Errorf("OpenRentals = %d, want 1", overview.OpenRentals)
	}
}

func TestOverviewOfAnEmptyStore(t *testing.T) {
	st := store.New()
	cat := catalog.New(st, "")
	inv := inventory.New(st)
	dem := demo.New(st)
	ren := rental.New(st)
	rep := repair.New(st, fixedClock)
	service := report.New(st, cat, inv, dem, ren, rep)

	overview := service.Overview()
	if overview.Brands != 0 || overview.Products != 0 || overview.Zones != 0 {
		t.Fatalf("an empty store reported %+v", overview)
	}
	if overview.ShowroomSqm != 0 || overview.Units != 0 || overview.Parts != 0 {
		t.Fatalf("an empty store reported %+v", overview)
	}
}

func TestScenesCoverTheSixDemoScenes(t *testing.T) {
	service, _, _, _ := newService(t)
	rows := service.Scenes()
	if len(rows) != len(model.Categories()) {
		t.Fatalf("Scenes returned %d rows, want %d", len(rows), len(model.Categories()))
	}

	products := 0
	onDisplay := 0
	for i, row := range rows {
		if row.Category != model.Categories()[i] {
			t.Fatalf("row %d is for %s, want %s", i, row.Category, model.Categories()[i])
		}
		if row.Zone == "" {
			t.Errorf("scene %s has no zone", row.Category)
		}
		if row.Products <= 0 {
			t.Errorf("scene %s has %d products", row.Category, row.Products)
		}
		if row.CheapestLabel == "" {
			t.Errorf("scene %s has no cheapest label", row.Category)
		}
		products += row.Products
		onDisplay += row.UnitsOnDisplay
	}
	if products != seed.Products {
		t.Errorf("the scenes add up to %d products, want %d", products, seed.Products)
	}
	if onDisplay != 11 {
		t.Errorf("the scenes add up to %d robots on display, want 11", onDisplay)
	}
}

func TestScenesReportTheCookingZoneAsClosed(t *testing.T) {
	service, _, _, _ := newService(t)
	for _, row := range service.Scenes() {
		if row.Category != model.CategoryCooking {
			continue
		}
		if row.ZoneOpen {
			t.Error("the wok station should not report itself open")
		}
		if row.Zone != "炒菜机器人体验区" {
			t.Errorf("Zone = %q", row.Zone)
		}
		if row.UnitsOnDisplay != 0 {
			t.Errorf("UnitsOnDisplay = %d, want 0", row.UnitsOnDisplay)
		}
		return
	}
	t.Fatal("the cooking scene is missing")
}

func TestDayOfTheSeededTimetable(t *testing.T) {
	service, _, _, _ := newService(t)
	board, err := service.Day(seed.DemoDate)
	if err != nil {
		t.Fatalf("Day returned %v", err)
	}
	if board.Date != seed.DemoDate {
		t.Errorf("Date = %q", board.Date)
	}
	if board.Slots != 14 {
		t.Errorf("Slots = %d, want 14", board.Slots)
	}
	if board.Booked != 380 {
		t.Errorf("Booked = %d, want 380", board.Booked)
	}
	if board.FreeHours != 30 {
		t.Errorf("FreeHours = %d, want 30", board.FreeHours)
	}
	if board.ClosedZones != 2 {
		t.Errorf("ClosedZones = %d, want 2", board.ClosedZones)
	}
	if board.SlotsInClosedZones != 3 {
		t.Errorf("SlotsInClosedZones = %d, want 3", board.SlotsInClosedZones)
	}
	if len(board.Rows) != 7 {
		t.Fatalf("the board holds %d rows, want 7", len(board.Rows))
	}
}

func TestDayRowsCarryTheTitles(t *testing.T) {
	service, _, _, _ := newService(t)
	board, err := service.Day(seed.DemoDate)
	if err != nil {
		t.Fatalf("Day returned %v", err)
	}
	want := map[string]int{
		"Z-ARM": 2, "Z-CARE": 2, "Z-COOK": 3, "Z-DANCE": 3, "Z-DOG": 2, "Z-EDU": 2, "Z-FIX": 0,
	}
	slots := 0
	for _, row := range board.Rows {
		if got, ok := want[row.ZoneID]; !ok || row.Slots != got {
			t.Errorf("%s holds %d demos, want %d", row.ZoneID, row.Slots, want[row.ZoneID])
		}
		if len(row.Titles) != row.Slots {
			t.Errorf("%s lists %d titles for %d demos", row.ZoneID, len(row.Titles), row.Slots)
		}
		slots += row.Slots
	}
	if slots != board.Slots {
		t.Errorf("the rows add up to %d demos but the board says %d", slots, board.Slots)
	}
}

func TestDayOfAQuietDay(t *testing.T) {
	service, _, _, _ := newService(t)
	board, err := service.Day("2026-04-19")
	if err != nil {
		t.Fatalf("Day returned %v", err)
	}
	if board.Slots != 0 || board.Booked != 0 {
		t.Fatalf("board = %+v", board)
	}
	if len(board.Rows) != 7 {
		t.Fatalf("the board holds %d rows, want 7", len(board.Rows))
	}
	// The five open zones are staffed for 9, 9, 7, 8 and 8 hours.
	if board.FreeHours != 41 {
		t.Fatalf("FreeHours = %d, want 41", board.FreeHours)
	}
}

func TestDayRejectsABadDate(t *testing.T) {
	service, _, _, _ := newService(t)
	if _, err := service.Day("nope"); !errors.Is(err, errs.ErrInvalid) {
		t.Fatalf("Day returned %v, want ErrInvalid", err)
	}
}

func TestMoneyOfAQuietStore(t *testing.T) {
	service, _, _, _ := newService(t)
	money := service.Money()
	if money.RentFen != 0 || money.RepairFen != 0 || money.TotalFen != 0 {
		t.Fatalf("a quiet store reported %+v", money)
	}
	if money.TotalLabel != "0.00元" {
		t.Fatalf("TotalLabel = %q, want 0.00元", money.TotalLabel)
	}
}

func TestMoneySumsRentAndRepairs(t *testing.T) {
	service, _, rep, ren := newService(t)
	if _, err := ren.Book(rental.Request{
		UnitID: "U-0005", Customer: "wang", From: "2026-04-20", To: "2026-04-26",
	}); err != nil {
		t.Fatalf("Book returned %v", err)
	}

	ticket, err := rep.Open(repair.Request{
		UnitID: "U-0008", Customer: "wang", Fault: "异响",
		PartIDs: []string{"SP-JOINT"}, LabourFen: 30_000,
	})
	if err != nil {
		t.Fatalf("Open returned %v", err)
	}
	if _, err := rep.Move(ticket.ID, model.TicketDiagnosed); err != nil {
		t.Fatalf("Move returned %v", err)
	}
	if _, err := rep.Move(ticket.ID, model.TicketRepairing); err != nil {
		t.Fatalf("Move returned %v", err)
	}
	if _, err := rep.Finish(ticket.ID, repair.OutcomeRepaired); err != nil {
		t.Fatalf("Finish returned %v", err)
	}

	money := service.Money()
	if money.RentFen != 125_370 {
		t.Errorf("RentFen = %d, want 125370", money.RentFen)
	}
	if money.DepositHeldFen != 200_000 {
		t.Errorf("DepositHeldFen = %d, want 200000", money.DepositHeldFen)
	}
	if money.RepairFen != 158_000 {
		t.Errorf("RepairFen = %d, want 158000", money.RepairFen)
	}
	if money.TotalFen != 125_370+158_000 {
		t.Errorf("TotalFen = %d, want %d", money.TotalFen, 125_370+158_000)
	}
}

func TestCatalogueStockAndWorkshopViews(t *testing.T) {
	service, _, _, _ := newService(t)
	if got := len(service.Catalogue()); got != len(model.Categories()) {
		t.Errorf("Catalogue returned %d rows, want %d", got, len(model.Categories()))
	}
	if got := len(service.Stock()); got != 5 {
		t.Errorf("Stock returned %d rows, want 5", got)
	}
	if board := service.Workshop(); board.Total != 0 {
		t.Errorf("Workshop reported %+v", board)
	}
}
