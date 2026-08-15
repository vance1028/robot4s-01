// Package api exposes the robot4s use cases over HTTP.
package api

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"robot4s/internal/catalog"
	"robot4s/internal/demo"
	"robot4s/internal/errs"
	"robot4s/internal/inventory"
	"robot4s/internal/model"
	"robot4s/internal/rehearsal"
	"robot4s/internal/rental"
	"robot4s/internal/repair"
	"robot4s/internal/report"
	"robot4s/internal/store"
)

// Deps are the services the HTTP layer talks to.
type Deps struct {
	Store     *store.Store
	Catalog   *catalog.Service
	Inventory *inventory.Service
	Demo      *demo.Service
	Rental    *rental.Service
	Repair    *repair.Service
	Report    *report.Service
	Rehearsal *rehearsal.Runner
	Now       func() time.Time
	Logger    *log.Logger
}

// Server is the robot4s HTTP handler.
type Server struct {
	deps Deps
	mux  *http.ServeMux
}

// NewServer wires the routes.
func NewServer(deps Deps) *Server {
	if deps.Now == nil {
		deps.Now = time.Now
	}
	s := &Server{deps: deps, mux: http.NewServeMux()}
	s.routes()
	return s
}

// ServeHTTP implements http.Handler and turns panics into 500 responses.
func (s *Server) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	defer func() {
		if rec := recover(); rec != nil {
			if s.deps.Logger != nil {
				s.deps.Logger.Printf("panic serving %s %s: %v", r.Method, r.URL.Path, rec)
			}
			writeJSON(w, http.StatusInternalServerError, map[string]string{"detail": "internal error"})
		}
	}()
	s.mux.ServeHTTP(w, r)
}

func (s *Server) routes() {
	s.mux.HandleFunc("GET /healthz", s.health)

	s.mux.HandleFunc("GET /api/brands", s.listBrands)
	s.mux.HandleFunc("GET /api/brands/rows", s.brandRows)
	s.mux.HandleFunc("GET /api/products", s.listProducts)
	s.mux.HandleFunc("GET /api/products/pages", s.productPages)
	s.mux.HandleFunc("GET /api/products/{id}", s.product)
	s.mux.HandleFunc("GET /api/products/{id}/availability", s.availability)

	s.mux.HandleFunc("GET /api/zones", s.listZones)
	s.mux.HandleFunc("GET /api/units", s.listUnits)
	s.mux.HandleFunc("POST /api/units/{id}/display", s.display)
	s.mux.HandleFunc("POST /api/units/{id}/stock", s.stock)

	s.mux.HandleFunc("GET /api/demo/board", s.demoBoard)
	s.mux.HandleFunc("GET /api/demo/slots", s.demoSlots)
	s.mux.HandleFunc("POST /api/demo/slots", s.scheduleDemo)
	s.mux.HandleFunc("POST /api/demo/slots/{id}/signup", s.signUp)
	s.mux.HandleFunc("DELETE /api/demo/slots/{id}", s.cancelDemo)
	s.mux.HandleFunc("POST /api/demo/rehearse", s.rehearse)

	s.mux.HandleFunc("POST /api/rentals/quote", s.quote)
	s.mux.HandleFunc("POST /api/rentals", s.book)
	s.mux.HandleFunc("GET /api/rentals", s.listRentals)
	s.mux.HandleFunc("POST /api/rentals/{id}/return", s.returnRental)

	s.mux.HandleFunc("GET /api/parts", s.listParts)
	s.mux.HandleFunc("GET /api/tickets", s.listTickets)
	s.mux.HandleFunc("POST /api/tickets", s.openTicket)
	s.mux.HandleFunc("POST /api/tickets/{id}/move", s.moveTicket)
	s.mux.HandleFunc("POST /api/tickets/{id}/finish", s.finishTicket)
	s.mux.HandleFunc("GET /api/tickets/{id}/bill", s.bill)

	s.mux.HandleFunc("GET /api/report/overview", s.overview)
	s.mux.HandleFunc("GET /api/report/scenes", s.scenes)
	s.mux.HandleFunc("GET /api/report/day", s.day)
	s.mux.HandleFunc("GET /api/report/money", s.money)
	s.mux.HandleFunc("GET /api/report/workshop", s.workshop)
}

func (s *Server) health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"status": "ok",
		"time":   s.deps.Now().UTC().Format(time.RFC3339),
	})
}

func (s *Server) listBrands(w http.ResponseWriter, _ *http.Request) {
	items := s.deps.Catalog.Brands()
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (s *Server) brandRows(w http.ResponseWriter, _ *http.Request) {
	items := s.deps.Catalog.ByBrand()
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

// filterFrom reads a catalogue filter off the query string.
func filterFrom(r *http.Request) catalog.Filter {
	q := r.URL.Query()
	filter := catalog.Filter{
		BrandID:  q.Get("brand_id"),
		Category: model.Category(q.Get("category")),
		Query:    q.Get("q"),
	}
	if q.Get("rentable") == "1" {
		filter.RentableOnly = true
	}
	if value, err := strconv.Atoi(q.Get("max_price_fen")); err == nil {
		filter.MaxPriceFen = value
	}
	return filter
}

func (s *Server) listProducts(w http.ResponseWriter, r *http.Request) {
	items := s.deps.Catalog.Find(filterFrom(r))
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (s *Server) productPages(w http.ResponseWriter, r *http.Request) {
	size := catalog.DefaultPageSize
	if value, err := strconv.Atoi(r.URL.Query().Get("size")); err == nil && value > 0 {
		size = value
	}
	pages, err := s.deps.Catalog.Pages(filterFrom(r), size)
	if err != nil {
		writeError(w, err)
		return
	}
	if raw := r.URL.Query().Get("page"); raw != "" {
		index, convErr := strconv.Atoi(raw)
		if convErr != nil {
			writeError(w, fmt.Errorf("page %q: %w", raw, errs.ErrInvalid))
			return
		}
		page, pageErr := s.deps.Catalog.Page(filterFrom(r), size, index)
		if pageErr != nil {
			writeError(w, pageErr)
			return
		}
		writeJSON(w, http.StatusOK, page)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"pages": pages, "count": len(pages), "size": size})
}

func (s *Server) product(w http.ResponseWriter, r *http.Request) {
	product, err := s.deps.Store.Product(r.PathValue("id"))
	if err != nil {
		writeError(w, fmt.Errorf("product %s: %w", r.PathValue("id"), err))
		return
	}
	writeJSON(w, http.StatusOK, product)
}

func (s *Server) availability(w http.ResponseWriter, r *http.Request) {
	out, err := s.deps.Inventory.Availability(r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func (s *Server) listZones(w http.ResponseWriter, _ *http.Request) {
	items := s.deps.Store.ListZones()
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (s *Server) listUnits(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	items := s.deps.Inventory.Units(store.UnitFilter{
		ProductID: q.Get("product_id"),
		ZoneID:    q.Get("zone_id"),
		State:     model.UnitState(q.Get("state")),
	})
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (s *Server) display(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ZoneID string `json:"zone_id"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, err)
		return
	}
	unit, err := s.deps.Inventory.Display(r.PathValue("id"), req.ZoneID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, unit)
}

func (s *Server) stock(w http.ResponseWriter, r *http.Request) {
	unit, err := s.deps.Inventory.Stock(r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, unit)
}

func (s *Server) demoBoard(w http.ResponseWriter, r *http.Request) {
	board, err := s.deps.Demo.Board(r.URL.Query().Get("date"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, board)
}

func (s *Server) demoSlots(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	items := s.deps.Demo.Slots(store.SlotFilter{
		ZoneID:    q.Get("zone_id"),
		ProductID: q.Get("product_id"),
		Date:      q.Get("date"),
	})
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (s *Server) scheduleDemo(w http.ResponseWriter, r *http.Request) {
	var req demo.Request
	if err := decode(r, &req); err != nil {
		writeError(w, err)
		return
	}
	slot, err := s.deps.Demo.Schedule(req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, slot)
}

func (s *Server) signUp(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Visitors int `json:"visitors"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, err)
		return
	}
	slot, err := s.deps.Demo.SignUp(r.PathValue("id"), req.Visitors)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, slot)
}

func (s *Server) cancelDemo(w http.ResponseWriter, r *http.Request) {
	if err := s.deps.Demo.Cancel(r.PathValue("id")); err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"canceled": r.PathValue("id")})
}

func (s *Server) rehearse(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Stages []string `json:"stages"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, err)
		return
	}
	stages := req.Stages
	if len(stages) == 0 {
		stages = rehearsal.Stages()
	}
	summary, err := s.deps.Rehearsal.Run(r.Context(), stages)
	if err == nil {
		writeJSON(w, http.StatusOK, map[string]any{"summary": summary})
		return
	}
	writeJSON(w, http.StatusAccepted, map[string]any{"summary": summary, "detail": err.Error()})
}

func (s *Server) quote(w http.ResponseWriter, r *http.Request) {
	var req struct {
		UnitID string `json:"unit_id"`
		From   string `json:"from"`
		To     string `json:"to"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, err)
		return
	}
	quote, err := s.deps.Rental.Quote(req.UnitID, req.From, req.To)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, quote)
}

func (s *Server) book(w http.ResponseWriter, r *http.Request) {
	var req rental.Request
	if err := decode(r, &req); err != nil {
		writeError(w, err)
		return
	}
	order, err := s.deps.Rental.Book(req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, order)
}

func (s *Server) listRentals(w http.ResponseWriter, r *http.Request) {
	items := s.deps.Rental.Rentals(r.URL.Query().Get("unit_id"))
	writeJSON(w, http.StatusOK, map[string]any{
		"items":  items,
		"count":  len(items),
		"totals": s.deps.Rental.Totals(),
	})
}

func (s *Server) returnRental(w http.ResponseWriter, r *http.Request) {
	var req struct {
		ReturnedOn string `json:"returned_on"`
		DamageFen  int    `json:"damage_fen"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, err)
		return
	}
	refund, err := s.deps.Rental.Return(r.PathValue("id"), req.ReturnedOn, req.DamageFen)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, refund)
}

func (s *Server) listParts(w http.ResponseWriter, _ *http.Request) {
	items := s.deps.Store.ListParts()
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (s *Server) listTickets(w http.ResponseWriter, r *http.Request) {
	items := s.deps.Repair.Tickets(r.URL.Query().Get("unit_id"))
	writeJSON(w, http.StatusOK, map[string]any{
		"items": items,
		"count": len(items),
		"board": s.deps.Repair.Board(),
	})
}

func (s *Server) openTicket(w http.ResponseWriter, r *http.Request) {
	var req repair.Request
	if err := decode(r, &req); err != nil {
		writeError(w, err)
		return
	}
	ticket, err := s.deps.Repair.Open(req)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, ticket)
}

func (s *Server) moveTicket(w http.ResponseWriter, r *http.Request) {
	var req struct {
		To string `json:"to"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, err)
		return
	}
	ticket, err := s.deps.Repair.Move(r.PathValue("id"), model.TicketState(req.To))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ticket)
}

func (s *Server) finishTicket(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Outcome string `json:"outcome"`
	}
	if err := decode(r, &req); err != nil {
		writeError(w, err)
		return
	}
	ticket, err := s.deps.Repair.Finish(r.PathValue("id"), repair.Outcome(req.Outcome))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, ticket)
}

func (s *Server) bill(w http.ResponseWriter, r *http.Request) {
	bill, err := s.deps.Repair.Bill(r.PathValue("id"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, bill)
}

func (s *Server) overview(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.deps.Report.Overview())
}

func (s *Server) scenes(w http.ResponseWriter, _ *http.Request) {
	items := s.deps.Report.Scenes()
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "count": len(items)})
}

func (s *Server) day(w http.ResponseWriter, r *http.Request) {
	board, err := s.deps.Report.Day(r.URL.Query().Get("date"))
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, board)
}

func (s *Server) money(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.deps.Report.Money())
}

func (s *Server) workshop(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, s.deps.Report.Workshop())
}

func decode(r *http.Request, target any) error {
	if r.Body == nil {
		return fmt.Errorf("decode body: empty body: %w", errs.ErrInvalid)
	}
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(target); err != nil {
		return fmt.Errorf("decode body: %v: %w", err, errs.ErrInvalid)
	}
	return nil
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if payload == nil {
		return
	}
	_ = json.NewEncoder(w).Encode(payload)
}

func writeError(w http.ResponseWriter, err error) {
	writeJSON(w, StatusFor(err), map[string]string{"detail": err.Error()})
}

// StatusFor maps a service error onto an HTTP status code.
func StatusFor(err error) int {
	switch {
	case err == nil:
		return http.StatusOK
	case errors.Is(err, errs.ErrNotFound):
		return http.StatusNotFound
	case errors.Is(err, errs.ErrInvalid):
		return http.StatusBadRequest
	case errors.Is(err, errs.ErrConflict), errors.Is(err, errs.ErrUnavailable):
		return http.StatusConflict
	case errors.Is(err, errs.ErrClosed), errors.Is(err, errs.ErrOutOfStock):
		return http.StatusUnprocessableEntity
	case errors.Is(err, errs.ErrBusy):
		return http.StatusServiceUnavailable
	case errors.Is(err, errs.ErrUpstream):
		return http.StatusBadGateway
	default:
		return http.StatusInternalServerError
	}
}
