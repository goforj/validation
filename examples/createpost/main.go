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
// Post keeps the database-assigned ID alongside the author's title and body.
type Post struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

var createPost = input.Define(func(p *Post, r *input.Rules) {
	r.Field(&p.Title).NotBlank().MaxLen(200)
	r.Field(&p.Body).NotBlank()
})

// endsnippet:post_fields

// printPost displays the model a caller could pass to its repository.
func printPost(ctx context.Context, body io.Reader) error {
	// snippet:post_decode
	post, err := createPost.Decode(ctx, body)
	if err != nil {
		return err
	}

	fmt.Printf("%s (ID %d)\n", post.Title, post.ID)
	// Field notes (ID 0)
	// endsnippet:post_decode
	return nil
}

// updatePost checks the supplied title together with the stored body.
func updatePost(ctx context.Context, payload string) error {
	// snippet:post_patch
	current := Post{ID: 42, Title: "Draft", Body: "First frost"}
	body := strings.NewReader(payload)
	updated, err := createPost.Patch(current).Decode(ctx, body)
	if err != nil {
		return err
	}
	fmt.Println(updated.ID, updated.Title, updated.Body)
	// 42 Field notes First frost
	fmt.Println(current.Title)
	// Draft
	// endsnippet:post_patch
	return nil
}

// main runs the same definition against a valid post and one with a blank body.
func main() {
	for _, body := range []string{
		`{"id":99,"title":"Field notes","body":"The first frost arrived."}`,
		`{"title":"Field notes","body":" "}`,
	} {
		if err := printPost(context.Background(), strings.NewReader(body)); err != nil {
			fmt.Println(err)
		}
	}
	for _, payload := range []string{`{"title":"Field notes","id":99}`, `{"title":" "}`} {
		if err := updatePost(context.Background(), payload); err != nil {
			fmt.Println(err)
		}
	}
}

// Output:
// Field notes (ID 0)
// The body field must not be blank.
// 42 Field notes First frost
// Draft
// The title field must not be blank.
