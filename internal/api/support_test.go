package api_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"robot4s/internal/api"
	"robot4s/internal/catalog"
	"robot4s/internal/demo"
	"robot4s/internal/inventory"
	"robot4s/internal/rehearsal"
	"robot4s/internal/rental"
	"robot4s/internal/repair"
	"robot4s/internal/report"
	"robot4s/internal/seed"
	"robot4s/internal/store"
)

// env bundles the handler and the store behind it.
type env struct {
	server *api.Server
	store  *store.Store
}

// newEnv wires the whole service graph on top of the demo data set.
func newEnv(t *testing.T) *env {
	t.Helper()
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load the demo data set: %v", err)
	}
	clock := func() time.Time { return time.Date(2026, time.April, 18, 9, 0, 0, 0, time.UTC) }
	cat := catalog.New(st, seed.PromoProductID)
	inv := inventory.New(st)
	dem := demo.New(st)
	ren := rental.New(st)
	rep := repair.New(st, clock)
	run := rehearsal.New(rehearsal.Config{Budget: 2 * time.Second, Workers: 2},
		func(ctx context.Context, _ string) error { return ctx.Err() })
	server := api.NewServer(api.Deps{
		Store:     st,
		Catalog:   cat,
		Inventory: inv,
		Demo:      dem,
		Rental:    ren,
		Repair:    rep,
		Report:    report.New(st, cat, inv, dem, ren, rep),
		Rehearsal: run,
		Now:       clock,
		Logger:    log.New(io.Discard, "", 0),
	})
	return &env{server: server, store: st}
}

// do runs one request against the handler.
func (e *env) do(t *testing.T, method, target string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var reader io.Reader
	if body != nil {
		blob, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("marshal the request body: %v", err)
		}
		reader = bytes.NewReader(blob)
	}
	req := httptest.NewRequest(method, target, reader)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	e.server.ServeHTTP(rec, req)
	return rec
}

// doRaw runs one request with a body that is not valid JSON.
func (e *env) doRaw(t *testing.T, method, target, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, bytes.NewReader([]byte(body)))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	e.server.ServeHTTP(rec, req)
	return rec
}

// decodeInto reads the response body into target and checks the status code.
func decodeInto(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int, target any) {
	t.Helper()
	if rec.Code != wantStatus {
		t.Fatalf("status = %d, want %d: %s", rec.Code, wantStatus, rec.Body.String())
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json; charset=utf-8" {
		t.Fatalf("Content-Type = %q", got)
	}
	if target == nil {
		return
	}
	if err := json.Unmarshal(rec.Body.Bytes(), target); err != nil {
		t.Fatalf("decode the response: %v: %s", err, rec.Body.String())
	}
}

// recorderFor runs one request against any handler and returns the recorder.
func recorderFor(t *testing.T, handler http.Handler, method, target string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, target, nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)
	return rec
}
