package main

import (
	"fmt"

	"goforj.dev/validation"
)

// main checks the currencies accepted at checkout.
func main() {
	// snippet:currency
	err := validation.Validate(validation.Currency("currency", validation.EUR).USD().EUR().GBP())
	fmt.Println(err)
	// <nil>
	// endsnippet:currency
}

// Output:
// <nil>
