// Package main validates the fields on a catalog item.
package main

import (
	"context"
	"fmt"
	"regexp"

	"goforj.dev/validation/input"
)

// Item identifies a product and its reorder threshold.
type Item struct {
	SKU       string `json:"sku"`
	ReorderAt int    `json:"reorder_at"`
}

var skuPattern = regexp.MustCompile(`^[A-Z]+-[0-9]+$`)

// snippet:constraints
var catalogItem = input.Define(func(i *Item, r *input.Rules) {
	r.Field(&i.SKU).Match(skuPattern)
	r.Field(&i.ReorderAt).Min(1)
})

// endsnippet:constraints

// main checks an item already loaded by the application.
func main() {
	item := Item{SKU: "BOOK-42", ReorderAt: 0}
	fmt.Println(catalogItem.Validate(context.Background(), &item))
	// The reorder_at field must be at least 1.
}

// Output:
// The reorder_at field must be at least 1.
