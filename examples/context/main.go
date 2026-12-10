package main

import (
	"context"
	"errors"
	"fmt"

	"goforj.dev/validation"
)

// main keeps an unavailable application dependency separate from invalid input.
func main() {
	// snippet:context
	unavailable := errors.New("directory unavailable")

	lookup := validation.ContextRuleFunc[string](func(context.Context, string) error { return unavailable })
	email := validation.String("email", "ada@example.com").IsEmail().Using(lookup)
	err := validation.ValidateContext(context.Background(), email)

	fmt.Println(errors.Is(err, unavailable))
	// true
	// endsnippet:context

	// Output:
	// true
}
