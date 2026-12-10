// Package main validates the destination for webhook deliveries.
package main

import (
	"context"
	"fmt"
	"strings"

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

// main decodes the request and prints the outcome.
func main() {
	for _, body := range []string{
		`{"url":"https://example.com/events","owner_email":"ada@example.com"}`,
		`{"url":"https://example.com/events","owner_email":"ada"}`,
	} {
		request, err := webhook.Decode(context.Background(), strings.NewReader(body))
		if err != nil {
			fmt.Println(err)
			// The owner_email field must be a valid email address.
			continue
		}
		fmt.Println(request.URL)
		// https://example.com/events
	}
}

// Output:
// https://example.com/events
// The owner_email field must be a valid email address.
