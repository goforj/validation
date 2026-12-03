package main

import (
	"fmt"
	"regexp"

	"github.com/goforj/validation"
)

// snippet:constraints
// validateConstraints reports an invalid pattern before applying the field rules.
func validateConstraints(pattern string) error {
	skuPattern, err := regexp.Compile(pattern)
	if err != nil {
		return err
	}

	return validation.Validate(
		validation.String("name", "Ada").Required().NotBlank().Min(2).Max(100),

		validation.String("company", "").RequiredIf(false).Max(200),
		validation.String("role", "member").In("member", "admin"),

		validation.String("confirmation", "correct horse").Equal("correct horse"),
		validation.String("sku", "BOOK-42").Match(skuPattern),

		validation.Number("age", 36).Min(18).Max(120),
		validation.Bool("terms", true).Accepted(),
	)
}

// main demonstrates explicit value constraints without coercion or empty-value skipping.
func main() {
	fmt.Println(validateConstraints(`^[A-Z]+-\d+$`))
	// <nil>
}

// endsnippet:constraints

// Output:
// <nil>
