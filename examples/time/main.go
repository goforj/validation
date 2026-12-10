// Package main validates the start and end of a booking.
package main

import (
	"context"
	"fmt"
	"strings"
	"time"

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

// main decodes the request and prints the outcome.
func main() {
	for _, body := range []string{
		`{"starts_at":"2026-11-10T10:00:00Z","ends_at":"2026-11-10T12:00:00Z"}`,
		`{"starts_at":"2026-11-10T10:00:00Z","ends_at":"2026-11-10T09:00:00Z"}`,
	} {
		request, err := booking.Decode(context.Background(), strings.NewReader(body))
		if err != nil {
			fmt.Println(err)
			// The ends_at field must be after the specified time.
			continue
		}
		fmt.Println(request.EndsAt.Sub(request.StartsAt))
		// 2h0m0s
	}
}

// Output:
// 2h0m0s
// The ends_at field must be after the specified time.
