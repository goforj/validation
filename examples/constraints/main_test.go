package main

import (
	"errors"
	"regexp/syntax"
	"testing"
)

// TestInvalidPattern reports authoring errors instead of panicking during construction.
func TestInvalidPattern(t *testing.T) {
	var invalid *syntax.Error
	if err := validateConstraints("["); !errors.As(err, &invalid) {
		t.Fatalf("expected a pattern error, got %v", err)
	}
}
