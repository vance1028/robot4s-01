package api_test

import (
	"context"
	"errors"
	"net/http"
	"testing"

	"robot4s/internal/api"
	"robot4s/internal/catalog"
	"robot4s/internal/errs"
	"robot4s/internal/inventory"
	"robot4s/internal/model"
	"robot4s/internal/pricing"
	"robot4s/internal/rehearsal"
	"robot4s/internal/repair"
	"robot4s/internal/report"
	"robot4s/internal/seed"
)

func TestHealth(t *testing.T) {
	e := newEnv(t)
	var payload struct {
		Status string `json:"status"`
		Time   string `json:"time"`
	}
	decodeInto(t, e.do(t, http.MethodGet, "/healthz", nil), http.StatusOK, &payload)
	if payload.Status != "ok" {
		t.Fatalf("status = %q, want ok", payload.Status)
	}
	if payload.Time == "" {
		t.Fatal("the health response carries no time")
	}
}

func TestListBrands(t *testing.T) {
	e := newEnv(t)
	var payload struct {
		Items []model.Brand `json:"items"`
		Count int           `json:"count"`
	}
	decodeInto(t, e.do(t, http.MethodGet, "/api/brands", nil), http.StatusOK, &payload)
	if payload.Count != seed.Brands {
		t.Fatalf("count = %d, want %d", payload.Count, seed.Brands)
	}
	if payload.Items[0].Tier != 1 {
		t.Fatalf("the first brand is tier %d, want 1", payload.Items[0].Tier)
	}
}

func TestBrandRows(t *testing.T) {
	e := newEnv(t)
	var payload struct {
		Items []catalog.BrandRow `json:"items"`
		Count int                `json:"count"`
	}
	decodeInto(t, e.do(t, http.MethodGet, "/api/brands/rows", nil), http.StatusOK, &payload)
	if payload.Count != seed.Brands {
		t.Fatalf("count = %d, want %d", payload.Count, seed.Brands)
	}
	total := 0
	for _, row := range payload.Items {
		total += row.Products
	}
	if total != seed.Products {
		t.Fatalf("the rows add up to %d products, want %d", total, seed.Products)
	}
}

func TestListProducts(t *testing.T) {
	e := newEnv(t)
	var payload struct {
		Items []model.Product `json:"items"`
		Count int             `json:"count"`
	}
	decodeInto(t, e.do(t, http.MethodGet, "/api/products", nil), http.StatusOK, &payload)
	if payload.Count != seed.Products {
		t.Fatalf("count = %d, want %d", payload.Count, seed.Products)
	}

	decodeInto(t, e.do(t, http.MethodGet, "/api/products?brand_id=B-UNITREE", nil), http.StatusOK, &payload)
	if payload.Count != 8 {
		t.Fatalf("count = %d, want 8", payload.Count)
	}

	decodeInto(t, e.do(t, http.MethodGet, "/api/products?category=dance&rentable=1", nil), http.StatusOK, &payload)
	if payload.Count == 0 {
		t.Fatal("no rentable dance product")
	}
	for _, product := range payload.Items {
		if product.Category != model.CategoryDance || !product.Rentable() {
			t.Fatalf("the filter leaked %+v", product)
		}
	}
}

func TestProductPages(t *testing.T) {
	e := newEnv(t)
	var payload struct {
		Pages []catalog.Page `json:"pages"`
		Count int            `json:"count"`
		Size  int            `json:"size"`
	}
	decodeInto(t, e.do(t, http.MethodGet, "/api/products/pages?brand_id=B-UNITREE&size=3", nil),
		http.StatusOK, &payload)
	if payload.Size != 3 {
		t.Fatalf("size = %d, want 3", payload.Size)
	}
	if payload.Count != 3 {
		t.Fatalf("count = %d, want 3", payload.Count)
	}
}

func TestProductPage(t *testing.T) {
	e := newEnv(t)
	var page catalog.Page
	decodeInto(t, e.do(t, http.MethodGet, "/api/products/pages?brand_id=B-UNITREE&size=3&page=2", nil),
		http.StatusOK, &page)
	if page.Index != 2 {
		t.Fatalf("index = %d, want 2", page.Index)
	}

	rec := e.do(t, http.MethodGet, "/api/products/pages?brand_id=B-UNITREE&size=3&page=99", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404: %s", rec.Code, rec.Body.String())
	}
	rec = e.do(t, http.MethodGet, "/api/products/pages?page=abc", nil)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400: %s", rec.Code, rec.Body.String())
	}
}

func TestProductLookup(t *testing.T) {
	e := newEnv(t)
	var product model.Product
	decodeInto(t, e.do(t, http.MethodGet, "/api/products/P-UNITREE-01", nil), http.StatusOK, &product)
	if product.Name != "宇树 Go2 陪伴机器狗" {
		t.Fatalf("name = %q", product.Name)
	}
	rec := e.do(t, http.MethodGet, "/api/products/P-NOPE", nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

func TestAvailabilityEndpoint(t *testing.T) {
	e := newEnv(t)
	var out inventory.Availability
	decodeInto(t, e.do(t, http.MethodGet, "/api/products/P-UNITREE-01/availability", nil), http.StatusOK, &out)
	if out.Total != 2 {
		t.Fatalf("total = %d, want 2", out.Total)
	}
}

func TestListZonesAndUnits(t *testing.T) {
	e := newEnv(t)
	var zones struct {
		Items []model.Zone `json:"items"`
		Count int          `json:"count"`
	}
	decodeInto(t, e.do(t, http.MethodGet, "/api/zones", nil), http.StatusOK, &zones)
	if zones.Count != 7 {
		t.Fatalf("count = %d, want 7", zones.Count)
	}

	var units struct {
		Items []*model.Unit `json:"items"`
		Count int           `json:"count"`
	}
	decodeInto(t, e.do(t, http.MethodGet, "/api/units", nil), http.StatusOK, &units)
	if units.Count != 22 {
		t.Fatalf("count = %d, want 22", units.Count)
	}
	decodeInto(t, e.do(t, http.MethodGet, "/api/units?state=on_display", nil), http.StatusOK, &units)
	if units.Count != 11 {
		t.Fatalf("count = %d, want 11", units.Count)
	}
}

func TestDisplayAndStockEndpoints(t *testing.T) {
	e := newEnv(t)
	var unit model.Unit
	decodeInto(t, e.do(t, http.MethodPost, "/api/units/U-0005/display",
		map[string]any{"zone_id": "Z-DOG"}), http.StatusOK, &unit)
	if unit.State != model.UnitOnDisplay || unit.ZoneID != "Z-DOG" {
		t.Fatalf("unit = %+v", unit)
	}

	decodeInto(t, e.do(t, http.MethodPost, "/api/units/U-0005/stock", map[string]any{}), http.StatusOK, &unit)
	if unit.State != model.UnitInStock {
		t.Fatalf("state = %s, want in_stock", unit.State)
	}
}

func TestDisplayIntoAClosedZone(t *testing.T) {
	e := newEnv(t)
	rec := e.do(t, http.MethodPost, "/api/units/U-0008/display", map[string]any{"zone_id": "Z-COOK"})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422: %s", rec.Code, rec.Body.String())
	}
}

func TestScheduleAndCancelDemo(t *testing.T) {
	e := newEnv(t)
	var slot model.DemoSlot
	decodeInto(t, e.do(t, http.MethodPost, "/api/demo/slots", map[string]any{
		"zone_id": "Z-DANCE", "product_id": "P-UNITREE-03", "date": "2026-04-19", "start_hour": 10,
	}), http.StatusCreated, &slot)
	if slot.ZoneID != "Z-DANCE" {
		t.Fatalf("zone = %q", slot.ZoneID)
	}

	decodeInto(t, e.do(t, http.MethodDelete, "/api/demo/slots/"+slot.ID, nil), http.StatusOK, nil)
	rec := e.do(t, http.MethodDelete, "/api/demo/slots/"+slot.ID, nil)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

func TestScheduleIntoAClosedZone(t *testing.T) {
	e := newEnv(t)
	rec := e.do(t, http.MethodPost, "/api/demo/slots", map[string]any{
		"zone_id": "Z-COOK", "product_id": "P-ORION-01", "date": "2026-04-19", "start_hour": 11,
	})
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("status = %d, want 422: %s", rec.Code, rec.Body.String())
	}
}

func TestSignUpEndpoint(t *testing.T) {
	e := newEnv(t)
	slotID := "Z-DANCE-" + seed.DemoDate + "-10"
	var slot model.DemoSlot
	decodeInto(t, e.do(t, http.MethodPost, "/api/demo/slots/"+slotID+"/signup",
		map[string]any{"visitors": 6}), http.StatusOK, &slot)
	if slot.Booked != 70 {
		t.Fatalf("booked = %d, want 70", slot.Booked)
	}

	rec := e.do(t, http.MethodPost, "/api/demo/slots/"+slotID+"/signup", map[string]any{"visitors": 100})
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409: %s", rec.Code, rec.Body.String())
	}
}

func TestDemoSlotsEndpoint(t *testing.T) {
	e := newEnv(t)
	var payload struct {
		Items []*model.DemoSlot `json:"items"`
		Count int               `json:"count"`
	}
	decodeInto(t, e.do(t, http.MethodGet, "/api/demo/slots?date="+seed.DemoDate, nil), http.StatusOK, &payload)
	if payload.Count != 14 {
		t.Fatalf("count = %d, want 14", payload.Count)
	}
	decodeInto(t, e.do(t, http.MethodGet, "/api/demo/slots?zone_id=Z-COOK", nil), http.StatusOK, &payload)
	if payload.Count != 3 {
		t.Fatalf("count = %d, want 3", payload.Count)
	}
}

func TestRehearseEndpoint(t *testing.T) {
	e := newEnv(t)
	var payload struct {
		Summary rehearsal.Summary `json:"summary"`
	}
	decodeInto(t, e.do(t, http.MethodPost, "/api/demo/rehearse", map[string]any{}), http.StatusOK, &payload)
	if payload.Summary.Total != len(rehearsal.Stages()) {
		t.Fatalf("total = %d, want %d", payload.Summary.Total, len(rehearsal.Stages()))
	}
	if payload.Summary.Executed != payload.Summary.Total {
		t.Fatalf("executed = %d, want %d", payload.Summary.Executed, payload.Summary.Total)
	}
	if payload.Summary.Failed != 0 {
		t.Fatalf("failed = %d, want 0", payload.Summary.Failed)
	}
	if payload.Summary.Aborted {
		t.Fatal("aborted = true, want false")
	}
}

func TestRehearseEndpointWithGivenStages(t *testing.T) {
	e := newEnv(t)
	var payload struct {
		Summary rehearsal.Summary `json:"summary"`
	}
	decodeInto(t, e.do(t, http.MethodPost, "/api/demo/rehearse",
		map[string]any{"stages": []string{"wok-preheat", "care-ward-check"}}), http.StatusOK, &payload)
	if payload.Summary.Total != 2 || payload.Summary.Executed != 2 {
		t.Fatalf("summary = %+v", payload.Summary)
	}
}

func TestQuoteEndpoint(t *testing.T) {
	e := newEnv(t)
	var quote pricing.Quote
	decodeInto(t, e.do(t, http.MethodPost, "/api/rentals/quote", map[string]any{
		"unit_id": "U-0005", "from": "2026-04-20", "to": "2026-04-26",
	}), http.StatusOK, &quote)
	if quote.Days != 7 {
		t.Errorf("days = %d, want 7", quote.Days)
	}
	if quote.TotalFen != 335_870 {
		t.Errorf("total_fen = %d, want 335870", quote.TotalFen)
	}
}

func TestBookAndReturnEndpoints(t *testing.T) {
	e := newEnv(t)
	var order model.Rental
	decodeInto(t, e.do(t, http.MethodPost, "/api/rentals", map[string]any{
		"unit_id": "U-0005", "customer": "建湖客户", "from": "2026-04-20", "to": "2026-04-26",
	}), http.StatusCreated, &order)
	if order.State != model.RentalOut {
		t.Fatalf("state = %s, want out", order.State)
	}

	var refund pricing.Refund
	decodeInto(t, e.do(t, http.MethodPost, "/api/rentals/"+order.ID+"/return",
		map[string]any{"returned_on": "2026-04-26", "damage_fen": 0}), http.StatusOK, &refund)
	if refund.RefundFen != 200_000 {
		t.Fatalf("refund_fen = %d, want 200000", refund.RefundFen)
	}
}

func TestBookAnUnavailableRobot(t *testing.T) {
	e := newEnv(t)
	rec := e.do(t, http.MethodPost, "/api/rentals", map[string]any{
		"unit_id": "U-0001", "customer": "wang", "from": "2026-04-20", "to": "2026-04-26",
	})
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409: %s", rec.Code, rec.Body.String())
	}
}

func TestListRentalsEndpoint(t *testing.T) {
	e := newEnv(t)
	var payload struct {
		Count  int `json:"count"`
		Totals struct {
			Orders int `json:"orders"`
			Out    int `json:"out"`
		} `json:"totals"`
	}
	decodeInto(t, e.do(t, http.MethodGet, "/api/rentals", nil), http.StatusOK, &payload)
	if payload.Count != 0 {
		t.Fatalf("count = %d, want 0", payload.Count)
	}

	if rec := e.do(t, http.MethodPost, "/api/rentals", map[string]any{
		"unit_id": "U-0005", "customer": "wang", "from": "2026-04-20", "to": "2026-04-26",
	}); rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201: %s", rec.Code, rec.Body.String())
	}
	decodeInto(t, e.do(t, http.MethodGet, "/api/rentals", nil), http.StatusOK, &payload)
	if payload.Count != 1 || payload.Totals.Out != 1 {
		t.Fatalf("payload = %+v", payload)
	}
}

func TestPartsEndpoint(t *testing.T) {
	e := newEnv(t)
	var payload struct {
		Items []model.Part `json:"items"`
		Count int          `json:"count"`
	}
	decodeInto(t, e.do(t, http.MethodGet, "/api/parts", nil), http.StatusOK, &payload)
	if payload.Count != 7 {
		t.Fatalf("count = %d, want 7", payload.Count)
	}
}

func TestTicketLifecycleEndpoints(t *testing.T) {
	e := newEnv(t)
	var ticket model.Ticket
	decodeInto(t, e.do(t, http.MethodPost, "/api/tickets", map[string]any{
		"unit_id": "U-0008", "customer": "wang", "fault": "关节异响",
		"part_ids": []string{"SP-JOINT"}, "labour_fen": 30_000,
	}), http.StatusCreated, &ticket)
	if ticket.State != model.TicketReceived {
		t.Fatalf("state = %s, want received", ticket.State)
	}

	for _, to := range []string{"diagnosed", "repairing"} {
		decodeInto(t, e.do(t, http.MethodPost, "/api/tickets/"+ticket.ID+"/move",
			map[string]any{"to": to}), http.StatusOK, &ticket)
		if string(ticket.State) != to {
			t.Fatalf("state = %s, want %s", ticket.State, to)
		}
	}

	decodeInto(t, e.do(t, http.MethodPost, "/api/tickets/"+ticket.ID+"/finish",
		map[string]any{"outcome": "repaired"}), http.StatusOK, &ticket)
	if ticket.State != model.TicketDone {
		t.Fatalf("state = %s, want done", ticket.State)
	}

	var bill repair.Bill
	decodeInto(t, e.do(t, http.MethodGet, "/api/tickets/"+ticket.ID+"/bill", nil), http.StatusOK, &bill)
	if bill.TotalFen != 158_000 {
		t.Fatalf("total_fen = %d, want 158000", bill.TotalFen)
	}
}

func TestOpenTicketWithoutParts(t *testing.T) {
	e := newEnv(t)
	rec := e.do(t, http.MethodPost, "/api/tickets", map[string]any{
		"unit_id": "U-0008", "customer": "wang", "fault": "异响",
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201: %s", rec.Code, rec.Body.String())
	}
}

func TestOpenTicketForARobotOnTheBench(t *testing.T) {
	e := newEnv(t)
	rec := e.do(t, http.MethodPost, "/api/tickets", map[string]any{
		"unit_id": "U-0010", "customer": "wang", "fault": "异响",
	})
	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409: %s", rec.Code, rec.Body.String())
	}
}

func TestListTicketsEndpoint(t *testing.T) {
	e := newEnv(t)
	var payload struct {
		Count int          `json:"count"`
		Board repair.Board `json:"board"`
	}
	decodeInto(t, e.do(t, http.MethodGet, "/api/tickets", nil), http.StatusOK, &payload)
	if payload.Count != 0 || payload.Board.Total != 0 {
		t.Fatalf("payload = %+v", payload)
	}
}

func TestReportEndpoints(t *testing.T) {
	e := newEnv(t)

	var overview report.Overview
	decodeInto(t, e.do(t, http.MethodGet, "/api/report/overview", nil), http.StatusOK, &overview)
	if overview.ShowroomSqm != seed.ShowroomSqm {
		t.Errorf("showroom_sqm = %d, want %d", overview.ShowroomSqm, seed.ShowroomSqm)
	}
	if overview.Brands != seed.Brands {
		t.Errorf("brands = %d, want %d", overview.Brands, seed.Brands)
	}

	var scenes struct {
		Items []report.SceneRow `json:"items"`
		Count int               `json:"count"`
	}
	decodeInto(t, e.do(t, http.MethodGet, "/api/report/scenes", nil), http.StatusOK, &scenes)
	if scenes.Count != len(model.Categories()) {
		t.Errorf("count = %d, want %d", scenes.Count, len(model.Categories()))
	}

	var money report.Money
	decodeInto(t, e.do(t, http.MethodGet, "/api/report/money", nil), http.StatusOK, &money)
	if money.TotalFen != 0 {
		t.Errorf("total_fen = %d, want 0", money.TotalFen)
	}

	var workshop repair.Board
	decodeInto(t, e.do(t, http.MethodGet, "/api/report/workshop", nil), http.StatusOK, &workshop)
	if workshop.Total != 0 {
		t.Errorf("total = %d, want 0", workshop.Total)
	}
}

func TestBadBodies(t *testing.T) {
	e := newEnv(t)
	cases := []struct {
		target string
		body   string
	}{
		{"/api/demo/slots", "{ not json"},
		{"/api/rentals", `{"unit_id":"U-0005","surprise":1}`},
		{"/api/tickets", "{"},
	}
	for _, tc := range cases {
		rec := e.doRaw(t, http.MethodPost, tc.target, tc.body)
		if rec.Code != http.StatusBadRequest {
			t.Errorf("%s: status = %d, want 400: %s", tc.target, rec.Code, rec.Body.String())
		}
	}
}

func TestUnknownRoute(t *testing.T) {
	e := newEnv(t)
	if rec := e.do(t, http.MethodGet, "/api/nope", nil); rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", rec.Code)
	}
}

func TestWrongMethod(t *testing.T) {
	e := newEnv(t)
	if rec := e.do(t, http.MethodDelete, "/api/brands", nil); rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want 405", rec.Code)
	}
}

func TestServeHTTPTurnsAPanicIntoAnError(t *testing.T) {
	server := api.NewServer(api.Deps{})
	rec := recorderFor(t, server, http.MethodGet, "/api/zones")
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500: %s", rec.Code, rec.Body.String())
	}
}

func TestStatusFor(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want int
	}{
		{"nil", nil, http.StatusOK},
		{"not found", errs.ErrNotFound, http.StatusNotFound},
		{"invalid", errs.ErrInvalid, http.StatusBadRequest},
		{"conflict", errs.ErrConflict, http.StatusConflict},
		{"unavailable", errs.ErrUnavailable, http.StatusConflict},
		{"closed", errs.ErrClosed, http.StatusUnprocessableEntity},
		{"out of stock", errs.ErrOutOfStock, http.StatusUnprocessableEntity},
		{"busy", errs.ErrBusy, http.StatusServiceUnavailable},
		{"upstream", errs.ErrUpstream, http.StatusBadGateway},
		{"unknown", errors.New("boom"), http.StatusInternalServerError},
		{"canceled", context.Canceled, http.StatusInternalServerError},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := api.StatusFor(tc.err); got != tc.want {
				t.Fatalf("StatusFor(%v) = %d, want %d", tc.err, got, tc.want)
			}
		})
	}
}
