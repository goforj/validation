// Package main validates the start and end of a booking.
package main

import (
	"context"
	"fmt"
	"time"

	"goforj.dev/validation"
	"goforj.dev/validation/input"
)

// Booking holds the start and end of a reservation.
type Booking struct {
	StartsAt time.Time `json:"starts_at"`
	EndsAt   time.Time `json:"ends_at"`
}

// snippet:time
var booking = input.Define(func(b *Booking, r *input.Rules) {
	r.Field(&b.StartsAt).Required()
	r.Field(&b.EndsAt).Required().After(&b.StartsAt)
})

// endsnippet:time

// Pickup holds the pickup date and the local dispatch cutoff.
type Pickup struct {
	Date           string `json:"date"`
	DispatchCutoff string `json:"dispatch_cutoff"`
}

// snippet:pickup
var pickup = input.Define(func(m *Pickup, r *input.Rules) {
	r.Field(&m.Date).IsDate(time.DateOnly)
	r.Field(&m.DispatchCutoff).IsDateIn("2006-01-02 15:04", time.UTC)
})

// endsnippet:pickup

// main compares a booking's endpoints and validates the pickup and renewal dates.
func main() {
	ctx := context.Background()
	start := time.Date(2026, time.November, 10, 10, 0, 0, 0, time.UTC)
	stay := Booking{StartsAt: start, EndsAt: start.Add(2 * time.Hour)}
	fmt.Println(booking.Validate(ctx, &stay))
	// <nil>

	stay.EndsAt = start
	fmt.Println(booking.Validate(ctx, &stay))
	// The ends_at field must be after the specified time.

	schedule := Pickup{
		Date:           "2026-11-10",
		DispatchCutoff: "2026-11-09 18:00",
	}
	fmt.Println(pickup.Validate(ctx, &schedule))
	// <nil>

	// snippet:renewal
	expiresAt := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	renewAt := expiresAt.AddDate(0, 0, -7)
	err := validation.Validate(validation.Time("renew_at", renewAt).Before(expiresAt))
	fmt.Println(err)
	// <nil>
	// endsnippet:renewal
}

// Output:
// <nil>
// The ends_at field must be after the specified time.
// <nil>
// <nil>
