// Package main validates a network device enrollment.
package main

import (
	"context"
	"fmt"
	"strings"

	"goforj.dev/validation/input"
)

// Device identifies a device on the network.
type Device struct {
	ID   string `json:"id"`
	Host string `json:"host"`
	MAC  string `json:"mac"`
}

// snippet:moreformats
var enroll = input.Define(func(d *Device, r *input.Rules) {
	r.Field(&d.ID).IsULID()
	r.Field(&d.Host).IsHostname()
	r.Field(&d.MAC).IsMAC()
})

// endsnippet:moreformats

// main decodes the request and prints the outcome.
func main() {
	for _, body := range []string{
		`{"id":"01ARZ3NDEKTSV4RRFFQ69G5FAV","host":"printer.example.com","mac":"00:11:22:33:44:55"}`,
		`{"id":"01ARZ3NDEKTSV4RRFFQ69G5FAV","host":"printer.example.com","mac":"123"}`,
	} {
		request, err := enroll.Decode(context.Background(), strings.NewReader(body))
		if err != nil {
			fmt.Println(err)
			// The mac field must be a valid MAC address.
			continue
		}
		fmt.Println(request.Host)
		// printer.example.com
	}
}

// Output:
// printer.example.com
// The mac field must be a valid MAC address.
