package main

import (
	"encoding/json"
	"fmt"

	"goforj.dev/validation"
)

// main validates a JSON number without rounding it to a floating-point value.
func main() {
	// snippet:decimal
	amount := json.Number("1234.50")
	err := validation.Validate(validation.Decimal("amount", amount).Min("0.01").MaxScale(2))
	fmt.Println(err)
	// <nil>
	// endsnippet:decimal
}

// Output:
// <nil>
