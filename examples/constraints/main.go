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

// snippet:constraints
var skuPattern = regexp.MustCompile(`^[A-Z]+-[0-9]+$`)
var catalogItem = input.Define(func(i *Item, r *input.Rules) {
	r.Field(&i.SKU).NotBlank().Match(skuPattern)
	r.Field(&i.ReorderAt).Min(1)
})

// endsnippet:constraints

// ProductLabel holds the text printed on a product label.
type ProductLabel struct {
	SKU      string `json:"sku"`
	Language string `json:"language"`
	Title    string `json:"title"`
	Template string `json:"template"`
	Barcode  string `json:"barcode"`
}

// snippet:productlabel
var productLabel = input.Define(func(m *ProductLabel, r *input.Rules) {
	r.Field(&m.SKU).IsAlphanumeric().IsUppercase()
	r.Field(&m.Language).IsAlpha().IsLowercase()
	r.Field(&m.Title).IsUTF8().NotContains("\n")
	r.Field(&m.Template).IsASCII().StartsWith("labels/").EndsWith(".txt")
	r.Field(&m.Barcode).Contains("-")
})

// endsnippet:productlabel

// main checks an item already loaded by the application.
func main() {
	ctx := context.Background()
	item := Item{SKU: "BOOK-42", ReorderAt: 0}
	fmt.Println(catalogItem.Validate(ctx, &item))
	// The reorder_at field must be at least 1.
	label := ProductLabel{
		SKU:      "A123",
		Language: "fr",
		Title:    "Café",
		Template: "labels/shelf.txt",
		Barcode:  "BOOK-42",
	}
	fmt.Println(productLabel.Validate(ctx, &label))
	// <nil>
}

// Output:
// The reorder_at field must be at least 1.
// <nil>
