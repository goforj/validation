// Package main applies a reusable scheduling rule to a domain value.
package main

import (
	"fmt"

	"goforj.dev/validation"
)

// DeliveryDays is the number of days until the requested delivery.
type DeliveryDays int

// main checks a delivery window with a typed rule.
func main() {
	// snippet:domain
	window := validation.RuleFunc[DeliveryDays](func(days DeliveryDays) error {
		if days < 0 || days > 30 {
			return validation.Invalid("delivery_window", "Choose delivery within 30 days.")
		}
		return nil
	})

	err := validation.Validate(validation.Value("delivery_days", DeliveryDays(7)).Using(window))
	fmt.Println(err)
	// <nil>
	fmt.Println(window.Validate(40))
	// Choose delivery within 30 days.
	// endsnippet:domain
}

// Output:
// <nil>
// Choose delivery within 30 days.
