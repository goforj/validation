// Package main validates a JSON PATCH request using the standard HTTP handler interface.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"

	"goforj.dev/validation"
)

// snippet:http_patch
// profilePatch lets clients omit the email or explicitly clear it with null.
type profilePatch struct {
	Email validation.Input[string] `json:"email"`
}

// endsnippet:http_patch

// snippet:availability
// validate runs the application's availability check only for well-formed addresses.
func (p profilePatch) validate(ctx context.Context, available func(context.Context, string) error) error {
	email := validation.StringInput("email", p.Email).Nullable().IsEmail().Check(available)
	return validation.ValidateContext(ctx, email)
}

// endsnippet:availability

// updateProfile keeps malformed requests, invalid fields, and service failures distinct.
func updateProfile(available func(context.Context, string) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 4096))
		if err != nil {
			var oversized *http.MaxBytesError
			if errors.As(err, &oversized) {
				http.Error(w, "Request body too large", http.StatusRequestEntityTooLarge)
				return
			}
			http.Error(w, "Could not read request", http.StatusBadRequest)
			return
		}
		var patch *profilePatch
		if err := json.Unmarshal(body, &patch); err != nil || patch == nil {
			http.Error(w, "Invalid profile payload", http.StatusBadRequest)
			return
		}
		if err := patch.validate(r.Context(), available); err != nil {
			var failures *validation.Errors
			if errors.As(err, &failures) {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnprocessableEntity)
				_ = json.NewEncoder(w).Encode(failures.Messages())
				return
			}
			http.Error(w, "Could not validate profile", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}
}

// main exercises a PATCH handler with an application-owned email policy.
func main() {
	handler := updateProfile(func(_ context.Context, email string) error {
		if email == "taken@example.com" {
			return validation.Invalid("taken", "That email address is already in use.")
		}
		return nil
	})
	for _, body := range []string{`{}`, `{"email":null}`, `{"email":"ada@example.com"}`, `{"email":"taken@example.com"}`} {
		res := httptest.NewRecorder()
		handler.ServeHTTP(res, httptest.NewRequest(http.MethodPatch, "/profile", strings.NewReader(body)))
		fmt.Printf("%s -> %d\n%s", body, res.Code, res.Body.String())
	}
	// Output:
	// {} -> 204
	// {"email":null} -> 204
	// {"email":"ada@example.com"} -> 204
	// {"email":"taken@example.com"} -> 422
	// {"email":["That email address is already in use."]}
}
