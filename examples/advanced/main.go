package main

import (
	"context"
	"fmt"

	"goforj.dev/validation"
	"goforj.dev/validation/input"
)

// Product is a catalog item whose identifier must be unique within an order.
type Product struct{ ID int }

// PrintRun specifies the press and number of labels on a roll.
type PrintRun struct {
	Press  string `json:"press"`
	Labels int    `json:"labels"`
}

// snippet:print_run
var printRun = input.Define(func(job *PrintRun, r *input.Rules) {
	r.Field(&job.Press).StartsWith("press-")
	r.Field(&job.Labels).Range(100, 10000).MultipleOf(100)
})

// endsnippet:print_run

// main validates a print job and its product metadata.
func main() {
	job := PrintRun{Press: "press-north", Labels: 300}
	fmt.Println(printRun.Validate(context.Background(), &job))
	// <nil>
	collectionConstraints()
	// Output:
	// <nil>
	// <nil>
}

// collectionConstraints validates distinct identifiers and permitted map keys.
func collectionConstraints() {
	// snippet:collection_rules
	products := []Product{{ID: 1}, {ID: 2}}
	labels := map[string]string{"category": "books"}

	err := validation.Validate(
		validation.Slice("tags", []string{"go", "books"}).Unique().Contains("go"),

		validation.Slice("products", products).
			Using(validation.UniqueBy(func(product Product) int {
				return product.ID
			})),

		validation.Map("labels", labels).
			Required().HasKey("category").OnlyKeys("category").
			Each(label),
	)

	fmt.Println(err)
	// <nil>
	// endsnippet:collection_rules
}

// snippet:label_rule
// label checks a map value independently of its key.
func label(_ string, value string) []validation.Field {
	return []validation.Field{
		validation.String("", value).NotBlank(),
	}
}

// endsnippet:label_rule
