package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/goforj/validation"
	"github.com/goforj/validation/input"
)

// Registration contains account input already decoded by the application.
type Registration struct {
	Name                 string `json:"name"`
	Email                string `json:"email"`
	Password             string `json:"password"`
	PasswordConfirmation string `json:"password_confirmation"`
	AccountType          string `json:"account_type"`
	Company              string `json:"company"`
	Age                  int    `json:"age"`
	Terms                bool   `json:"terms"`
}

// snippet:registration
var registration = input.Define(func(u *Registration, r *input.Rules) {
	r.Field(&u.Name).Required().MinLen(2).MaxLen(100)
	r.Field(&u.Email).Required().IsEmail().Message("Enter a valid email address.")

	r.Field(&u.Password).Required().MinLen(12)
	r.Field(&u.PasswordConfirmation).Required().SameAs(&u.Password)

	r.Field(&u.AccountType).OneOf("personal", "business")
	r.Field(&u.Company).RequiredWhen(&u.AccountType, "business")

	r.Field(&u.Age).Min(18)
	r.Field(&u.Terms).Accepted()
})

// endsnippet:registration

// main demonstrates grouped registration rules and useful errors for invalid input.
func main() {
	// snippet:quickstart
	err := validation.Validate(
		validation.String("name", "Ada").Required().Min(2),
		validation.String("email", "ada@example.com").Required().IsEmail(),
		validation.Number("age", 36).Min(18),
		validation.Bool("terms", true).Accepted(),
	)

	fmt.Println(err)
	// <nil>
	// endsnippet:quickstart

	req := Registration{
		Name:                 "Ada",
		Email:                "not-an-email",
		Password:             "long-enough-password",
		PasswordConfirmation: "a-different-password",
		AccountType:          "business",
		Company:              "",
		Age:                  36,
		Terms:                false,
	}

	// snippet:validate_registration
	registrationErr := registration.Validate(context.Background(), &req)
	// endsnippet:validate_registration

	// snippet:quickstart_errors
	var failures *validation.Errors
	if errors.As(registrationErr, &failures) {
		fmt.Println(failures.First("email"))
		// Enter a valid email address.

		for _, issue := range failures.Issues() {
			fmt.Println(issue.Path, issue.Code)
		}
		// email email
		// password_confirmation equal
		// company required
		// terms accepted
	}
	// endsnippet:quickstart_errors
}

// Output:
// <nil>
// Enter a valid email address.
// email email
// password_confirmation equal
// company required
// terms accepted
