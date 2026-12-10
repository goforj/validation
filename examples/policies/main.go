package main

import (
	"errors"
	"fmt"
	"strings"

	"goforj.dev/validation"
)

// main demonstrates reusable rule composition and configurable evaluation policies.
func main() {
	composition()
	policies()
}

// snippet:composition_rules
// prefix accepts codes from one order namespace.
func prefix(text string) validation.Rule[string] {
	return validation.RuleFunc[string](func(code string) error {
		if strings.HasPrefix(code, text) {
			return nil
		}
		return validation.Invalid("prefix", "Unexpected order prefix.")
	})
}

// endsnippet:composition_rules

// composition accepts purchase orders and invoices, excluding test purchases.
func composition() {
	// snippet:composition
	orderCode := validation.All(
		validation.Any(prefix("PO-"), prefix("INV-")),
		validation.Not(prefix("PO-TEST-")),
	)
	fmt.Println(orderCode.Validate("INV-42"))
	// <nil>
	fmt.Println(orderCode.Validate("PO-TEST-42"))
	// must not satisfy the excluded rule
	// endsnippet:composition
}

// policies changes error collection and presentation without rebuilding field rules.
func policies() {
	// snippet:policies
	validator := validation.New().CollectAll().FormatMessages(func(issue validation.Issue) string {
		return issue.Path + ": " + issue.Code
	})

	name := validation.String("name", "a").Min(3).Contains("z")
	err := validator.Validate(name)

	var failures *validation.Errors
	if errors.As(err, &failures) {
		fmt.Println(failures.Messages()["name"])
		// [name: min name: contains]
	}

	err = validator.StopOnFirstError().Validate(name, validation.Number("age", 0).Min(18))

	fmt.Println(err)
	// name: min
	// endsnippet:policies
}

// Output:
// <nil>
// must not satisfy the excluded rule
// [name: min name: contains]
// name: min
