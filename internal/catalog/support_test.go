package catalog_test

import (
	"testing"

	"robot4s/internal/catalog"
	"robot4s/internal/seed"
	"robot4s/internal/store"
)

// newService returns a catalogue service backed by the demo data set.
func newService(t *testing.T) (*catalog.Service, *store.Store) {
	t.Helper()
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load the demo data set: %v", err)
	}
	return catalog.New(st, seed.PromoProductID), st
}

// newServiceWithoutPromo returns a catalogue service that pushes nothing.
func newServiceWithoutPromo(t *testing.T) *catalog.Service {
	t.Helper()
	st := store.New()
	if err := seed.Load(st); err != nil {
		t.Fatalf("load the demo data set: %v", err)
	}
	return catalog.New(st, "")
}
