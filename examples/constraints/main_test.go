package main

import (
	"context"
	"errors"
	"testing"

	"goforj.dev/validation"
)

// TestCatalogItem checks that an invalid product code identifies the writable SKU field.
func TestCatalogItem(t *testing.T) {
	var failures *validation.Errors
	err := catalogItem.Validate(context.Background(), &Item{SKU: "27", ReorderAt: 1})
	if !errors.As(err, &failures) || failures.FieldCodes()["sku"] != "match" {
		t.Fatal(err)
	}
}
