// Package main validates the destination for webhook deliveries.
package main

import (
	"context"
	"fmt"

	"goforj.dev/validation/input"
)

// Webhook holds a delivery URL and its owner contact.
type Webhook struct {
	URL        string `json:"url"`
	OwnerEmail string `json:"owner_email"`
}

// snippet:formats
var webhook = input.Define(func(w *Webhook, r *input.Rules) {
	r.Field(&w.URL).IsURL()
	r.Field(&w.OwnerEmail).IsEmail()
})

// endsnippet:formats

// Event holds the identifiers and payload for a webhook event.
type Event struct {
	ID         string `json:"id"`
	DeliveryID string `json:"delivery_id"`
	SourceID   string `json:"source_id"`
	Payload    string `json:"payload"`
	Signature  string `json:"signature"`
}

// snippet:event
var event = input.Define(func(m *Event, r *input.Rules) {
	r.Field(&m.ID).IsUUIDv7()
	r.Field(&m.DeliveryID).IsUUIDv4()
	r.Field(&m.SourceID).IsUUID()
	r.Field(&m.Payload).IsJSON()
	r.Field(&m.Signature).IsBase64()
})

// endsnippet:event

// main checks a valid target and prints the error for a malformed field.
func main() {
	ctx := context.Background()
	target := Webhook{URL: "https://example.com/events", OwnerEmail: "ada@example.com"}
	fmt.Println(webhook.Validate(ctx, &target))
	// <nil>
	target.OwnerEmail = "ada"
	fmt.Println(webhook.Validate(ctx, &target))
	// The owner_email field must be a valid email address.

	delivery := Event{
		ID:         "01890f3e-7bdb-7cc2-98c4-dc0c0c07398f",
		DeliveryID: "550e8400-e29b-41d4-a716-446655440000",
		SourceID:   "550e8400-e29b-41d4-a716-446655440001",
		Payload:    `{"status":"ready"}`,
		Signature:  "YQ==",
	}
	fmt.Println(event.Validate(ctx, &delivery))
	// <nil>
}

// Output:
// <nil>
// The owner_email field must be a valid email address.
// <nil>
