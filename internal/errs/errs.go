// Package errs defines the sentinel errors shared by every robot4s package.
//
// Callers classify failures with errors.Is against these sentinels instead of
// comparing message text, because every layer adds its own context.
package errs

import "errors"

var (
	// ErrNotFound reports that a requested record does not exist.
	ErrNotFound = errors.New("record not found")

	// ErrConflict reports that a request collides with an existing record.
	ErrConflict = errors.New("record conflict")

	// ErrInvalid reports a malformed or semantically invalid request.
	ErrInvalid = errors.New("invalid request")

	// ErrUnavailable reports that a robot cannot be handed out right now,
	// because it is rented out, on the shop floor or in the workshop.
	ErrUnavailable = errors.New("unit unavailable")

	// ErrOutOfStock reports that the parts a repair needs are not on the shelf.
	ErrOutOfStock = errors.New("parts out of stock")

	// ErrClosed reports that a zone of the showroom is not open for demos.
	ErrClosed = errors.New("zone closed")

	// ErrUpstream reports a transient failure of an upstream system, for example
	// the payment gateway of the store. It is worth retrying.
	ErrUpstream = errors.New("upstream unavailable")

	// ErrBusy reports that a bounded worker pool has no free slot.
	ErrBusy = errors.New("service busy")
)

// Permanent reports whether err describes a condition that keeps failing no
// matter how often the operation is retried.
func Permanent(err error) bool {
	switch {
	case err == nil:
		return false
	case errors.Is(err, ErrNotFound),
		errors.Is(err, ErrInvalid),
		errors.Is(err, ErrConflict),
		errors.Is(err, ErrUnavailable),
		errors.Is(err, ErrClosed),
		errors.Is(err, ErrOutOfStock):
		return true
	default:
		return false
	}
}

// Retryable reports whether err is worth another attempt.
//
// A batch is worth retrying as soon as it contains one transient failure, even
// when it also contains permanent ones.
func Retryable(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, ErrUpstream) || errors.Is(err, ErrBusy) {
		return true
	}
	return !Permanent(err)
}
