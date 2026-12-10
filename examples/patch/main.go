// Package main validates a change to a profile's email address.
package main

import (
	"context"
	"fmt"

	"goforj.dev/validation/input"
)

// ProfilePatch records whether the caller supplied an email address.
type ProfilePatch struct {
	Email *string `json:"email"`
}

// snippet:patch
var profile = input.Define(func(p *ProfilePatch, r *input.Rules) {
	r.Field(&p.Email).Optional().IsEmail()
})

// endsnippet:patch

// main checks an omitted address and a supplied invalid address.
func main() {
	ctx := context.Background()
	fmt.Println(profile.Validate(ctx, &ProfilePatch{}))
	// <nil>

	email := "ada"
	fmt.Println(profile.Validate(ctx, &ProfilePatch{Email: &email}))
	// The email field must be a valid email address.
}

// Output:
// <nil>
// The email field must be a valid email address.
