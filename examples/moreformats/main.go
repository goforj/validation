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

// Network holds the addresses advertised by a network interface.
type Network struct {
	Subnet  string `json:"subnet"`
	Gateway string `json:"gateway"`
	IPv4    string `json:"ipv4"`
	IPv6    string `json:"ipv6"`
}

// snippet:network
var network = input.Define(func(m *Network, r *input.Rules) {
	r.Field(&m.Subnet).IsCIDR()
	r.Field(&m.Gateway).IsIP()
	r.Field(&m.IPv4).IsIPv4()
	r.Field(&m.IPv6).IsIPv6()
})

// endsnippet:network

// Activation holds the contact and credentials for device activation.
type Activation struct {
	Phone string `json:"phone"`
	Token string `json:"token"`
	PIN   string `json:"pin"`
}

// snippet:activation
var activation = input.Define(func(m *Activation, r *input.Rules) {
	r.Field(&m.Phone).IsE164()
	r.Field(&m.Token).IsBase64URL()
	r.Field(&m.PIN).IsDigits().Len(6)
})

// endsnippet:activation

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
	sampleNetwork := Network{
		Subnet:  "192.0.2.0/24",
		Gateway: "192.0.2.1",
		IPv4:    "192.0.2.2",
		IPv6:    "2001:db8::2",
	}
	fmt.Println(network.Validate(context.Background(), &sampleNetwork))
	// <nil>
	sampleActivation := Activation{
		Phone: "+14155552671",
		Token: "__8",
		PIN:   "012345",
	}
	fmt.Println(activation.Validate(context.Background(), &sampleActivation))
	// <nil>
}

// Output:
// printer.example.com
// The mac field must be a valid MAC address.
// <nil>
// <nil>
