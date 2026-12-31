// Package main validates the fields an author can supply when creating a post.
package main

import (
	"context"
	"fmt"
	"io"
	"strings"

	"goforj.dev/validation/input"
)

// snippet:post_fields
// Post keeps the database ID alongside the fields an author can edit.
type Post struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Body     string `json:"body"`
	Comments bool   `json:"comments"`
}

// postRules selects the fields shared by create and update requests.
var postRules = input.Define(func(p *Post, r *input.Rules) {
	r.Field(&p.Title).NotBlank().MaxLen(200)
	r.Field(&p.Body).NotBlank()
	r.Field(&p.Comments).Optional()
})

// endsnippet:post_fields

// printPost displays the model a caller could pass to its repository.
func printPost(ctx context.Context, body io.Reader) error {
	// snippet:post_decode
	post, err := postRules.Decode(ctx, body)
	if err != nil {
		return err
	}

	fmt.Printf("%s (ID %d)\n", post.Title, post.ID)
	// Field notes (ID 0)
	// endsnippet:post_decode
	return nil
}

// updatePost applies a partial request to a copy of the stored post.
func updatePost(ctx context.Context, payload string) error {
	// snippet:post_patch
	current := Post{
		ID:       42,
		Title:    "Field notes",
		Body:     "First frost",
		Comments: true,
	}
	body := strings.NewReader(payload)
	updated, err := postRules.Patch(current).Decode(ctx, body)
	if err != nil {
		return err
	}
	fmt.Println(updated.ID, updated.Title, updated.Comments)
	// 42 Field notes false
	fmt.Println(current.Comments)
	// true
	// endsnippet:post_patch
	return nil
}

// main exercises valid and invalid requests for both operations.
func main() {
	for _, body := range []string{
		`{"id":99,"title":"Field notes","body":"The first frost arrived."}`,
		`{"title":"Field notes","body":" "}`,
	} {
		if err := printPost(context.Background(), strings.NewReader(body)); err != nil {
			fmt.Println(err)
		}
	}
	for _, payload := range []string{`{"comments":false,"id":99}`, `{"title":" "}`} {
		if err := updatePost(context.Background(), payload); err != nil {
			fmt.Println(err)
		}
	}
}

// Output:
// Field notes (ID 0)
// The body field must not be blank.
// 42 Field notes false
// true
// The title field must not be blank.
