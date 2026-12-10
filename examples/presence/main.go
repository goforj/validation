package main

import (
	"fmt"

	"goforj.dev/validation"
)

// main distinguishes patch presence, explicit values, and optional pointers.
func main() {
	presence()
	providedValues()
	optionalValues()
}

// presence preserves zero and null states when validating patch values.
func presence() {
	// snippet:presence
	seats := validation.Provided(0)
	name := validation.Null[string]()

	err := validation.Validate(
		validation.Presence("seats", seats, func(value int) validation.Field {
			return validation.Number("", value).Min(0)
		}).Required(),

		validation.StringInput("name", name).Nullable().NotBlank(),
	)

	fmt.Println(err)
	// <nil>

	fmt.Println(seats.IsPresent(), name.IsNull())
	// true true
	// endsnippet:presence
}

// providedValues demonstrates that false is present and null is a separate state.
func providedValues() {
	// snippet:presence_values
	value, present := validation.Provided(false).Get()
	fmt.Println(value, present)
	// false true
	// endsnippet:presence_values
}

// optionalValues reuses one content rule for absent and supplied values.
func optionalValues() {
	// snippet:optional
	var nickname *string
	fmt.Println(validation.Validate(validation.Optional(nickname, nonBlank)))
	// <nil>

	blank := " "
	fmt.Println(validation.Validate(validation.Optional(&blank, nonBlank)))
	// The nickname field must not be blank.
	// endsnippet:optional
}

// snippet:presence_rule
// nonBlank reuses a nonblank string rule.
func nonBlank(value string) validation.Field {
	return validation.String("nickname", value).NotBlank()
}

// endsnippet:presence_rule

// Output:
// <nil>
// true true
// false true
// <nil>
// The nickname field must not be blank.
