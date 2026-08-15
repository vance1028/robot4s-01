package errs_test

import (
	"errors"
	"fmt"
	"testing"

	"robot4s/internal/errs"
)

func all() []error {
	return []error{
		errs.ErrNotFound,
		errs.ErrConflict,
		errs.ErrInvalid,
		errs.ErrUnavailable,
		errs.ErrOutOfStock,
		errs.ErrClosed,
		errs.ErrUpstream,
		errs.ErrBusy,
	}
}

func TestSentinelsAreDistinct(t *testing.T) {
	sentinels := all()
	for i := range sentinels {
		for j := range sentinels {
			if i == j {
				continue
			}
			if errors.Is(sentinels[i], sentinels[j]) {
				t.Fatalf("%v and %v are not distinct", sentinels[i], sentinels[j])
			}
		}
	}
}

func TestSentinelsCarryAMessage(t *testing.T) {
	for _, sentinel := range all() {
		if sentinel.Error() == "" {
			t.Fatal("a sentinel carries no message")
		}
	}
}

func TestSentinelsSurviveWrapping(t *testing.T) {
	wrapped := fmt.Errorf("layer two: %w", fmt.Errorf("layer one: %w", errs.ErrOutOfStock))
	if !errors.Is(wrapped, errs.ErrOutOfStock) {
		t.Fatalf("wrapped error lost its sentinel: %v", wrapped)
	}
	if errors.Is(wrapped, errs.ErrInvalid) {
		t.Fatalf("wrapped error matched the wrong sentinel: %v", wrapped)
	}
}

func TestPermanent(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"nil", nil, false},
		{"not found", errs.ErrNotFound, true},
		{"invalid", errs.ErrInvalid, true},
		{"conflict", errs.ErrConflict, true},
		{"unavailable", errs.ErrUnavailable, true},
		{"closed", errs.ErrClosed, true},
		{"out of stock", errs.ErrOutOfStock, true},
		{"upstream", errs.ErrUpstream, false},
		{"busy", errs.ErrBusy, false},
		{"unknown", errors.New("boom"), false},
		{"wrapped closed", fmt.Errorf("ctx: %w", errs.ErrClosed), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := errs.Permanent(tc.err); got != tc.want {
				t.Fatalf("Permanent(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

func TestRetryable(t *testing.T) {
	cases := []struct {
		name string
		err  error
		want bool
	}{
		{"nil", nil, false},
		{"upstream", errs.ErrUpstream, true},
		{"busy", errs.ErrBusy, true},
		{"invalid", errs.ErrInvalid, false},
		{"not found", errs.ErrNotFound, false},
		{"out of stock", errs.ErrOutOfStock, false},
		{"closed", errs.ErrClosed, false},
		{"unknown", errors.New("boom"), true},
		{"wrapped upstream", fmt.Errorf("ctx: %w", errs.ErrUpstream), true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := errs.Retryable(tc.err); got != tc.want {
				t.Fatalf("Retryable(%v) = %v, want %v", tc.err, got, tc.want)
			}
		})
	}
}

func TestRetryableWhenTransientAndPermanentAreJoined(t *testing.T) {
	joined := errors.Join(errs.ErrInvalid, errs.ErrUpstream)
	if !errs.Retryable(joined) {
		t.Fatalf("a batch holding one transient failure should be retryable: %v", joined)
	}
	if !errors.Is(joined, errs.ErrInvalid) || !errors.Is(joined, errs.ErrUpstream) {
		t.Fatalf("joined error lost one of its sentinels: %v", joined)
	}
}
