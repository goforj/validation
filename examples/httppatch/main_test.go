package main

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/iotest"
)

// TestPatchResponses checks the wire response and which inputs reach the availability service.
func TestPatchResponses(t *testing.T) {
	offline := errors.New("private connection details")
	for _, tt := range []struct {
		name   string
		body   io.Reader
		status int
		reply  string
		calls  int
	}{
		{"unreadable", iotest.ErrReader(offline), 400, "Could not read request\n", 0},
		{"too large", strings.NewReader(strings.Repeat(" ", 4097)), 413, "Request body too large\n", 0},
		{"trailing JSON", strings.NewReader("{}{}"), 400, "Invalid profile payload\n", 0},
		{"wrong field type", strings.NewReader(`{"email":42}`), 400, "Invalid profile payload\n", 0},
		{"null body", strings.NewReader("null"), 400, "Invalid profile payload\n", 0},
		{"invalid email", strings.NewReader(`{"email":"bad"}`), 422, "{\"email\":[\"The email field must be a valid email address.\"]}\n", 0},
		{"dependency failure", strings.NewReader(`{"email":"ada@example.com"}`), 500, "Could not validate profile\n", 1},
	} {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequestWithContext(t.Context(), http.MethodPatch, "/profile", tt.body)
			res := httptest.NewRecorder()
			calls := 0
			updateProfile(func(ctx context.Context, _ string) error {
				calls++
				if ctx.Done() != req.Context().Done() {
					t.Fatal("availability check lost the request context")
				}
				return offline
			}).ServeHTTP(res, req)
			if res.Code != tt.status || res.Body.String() != tt.reply || calls != tt.calls {
				t.Fatalf("status %d, body %q, calls %d", res.Code, res.Body.String(), calls)
			}
			if tt.status == 422 && res.Header().Get("Content-Type") != "application/json" {
				t.Fatal("field errors must be JSON")
			}
		})
	}
}
