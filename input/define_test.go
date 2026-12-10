package input_test

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/goforj/validation"
	"github.com/goforj/validation/input"
)

type post struct {
	ID       int
	Title    string `json:"title"`
	Format   string `json:"format"`
	Comments bool   `json:"allow_comments"`
	Minutes  *int   `json:"reading_minutes"`
}

// TestBinding exercises the same reusable definition across request shapes and goroutines.
func TestBinding(t *testing.T) {
	choices := []string{"plain", "markdown"}
	var retained *input.Field
	schema := input.Define(func(p *post, r *input.Rules) {
		retained = r.Field(&p.Title).NotBlank().MaxLen(3)
		r.Field(&p.Format).OneOf(choices...).Optional()
		r.Field(&p.Comments)
		r.Field(&p.Minutes).Optional().Range(1, 120)
	})
	retained.Optional().MaxLen(0)
	choices[0] = "changed"
	var group sync.WaitGroup
	for i := 0; i < 10; i++ {
		group.Add(1)
		go func() {
			defer group.Done()
			p, err := schema.Decode(context.Background(), strings.NewReader(`{"title":"界界界","ID":10,"Title":"wrong","allow_comments":false,"format":"plain","reading_minutes":1}`))
			if err != nil || p == nil || p.Title != "界界界" || p.ID != 0 || p.Comments || p.Minutes == nil || *p.Minutes != 1 {
				t.Errorf("post = %+v, error = %v", p, err)
			}
		}()
	}
	group.Wait()
	for _, test := range []struct{ json, field, code string }{
		{`{"title":"x"}`, "allow_comments", "required"},
		{`{"allow_comments":false}`, "title", "required"},
		{`{"title":" ","allow_comments":true}`, "title", "not_blank"},
		{`{"title":"long","allow_comments":false}`, "title", "max"},
		{`{"title":"x","allow_comments":true,"reading_minutes":0}`, "reading_minutes", "between"},
		{`{"title":"x","allow_comments":false,"format":"html"}`, "format", "in"},
	} {
		p, err := schema.Decode(context.Background(), strings.NewReader(test.json))
		var invalid *validation.Errors
		if p != nil || !errors.As(err, &invalid) || invalid.Issues()[0].Path != test.field || invalid.FieldCodes()[test.field] != test.code {
			t.Errorf("%s: %v", test.json, err)
		}
	}
	for _, raw := range []string{"", "null", "[]", "{}{}", `{"title":null}`, `{"reading_minutes":"1"}`, `{"reading_minutes":null}`} {
		_, err := schema.Decode(context.Background(), strings.NewReader(raw))
		var bad interface{ FieldCodes() map[string]string }
		if !errors.Is(err, input.ErrInvalidPayload) || !errors.As(err, &bad) || bad.FieldCodes() != nil || err.Error() == "" {
			t.Errorf("%s: %v", raw, err)
		}
	}
	p, err := schema.Decode(context.Background(), strings.NewReader(`{"title":"x","allow_comments":true}`))
	if err != nil || p.Minutes != nil {
		t.Fatalf("omitted pointer: %+v, %v", p, err)
	}
}

// TestInvalidDefinitions fail at declaration time, before requests can reach a bad rule.
func TestInvalidDefinitions(t *testing.T) {
	for _, declare := range []func(*post, *input.Rules){
		func(p *post, r *input.Rules) { r.Field(&p.ID).NotBlank() },
		func(p *post, r *input.Rules) { r.Field(&p.Title).Range(0, 10) },
		func(p *post, r *input.Rules) { r.Field(&p.ID).Range(2, 1) },
		func(p *post, r *input.Rules) { r.Field(&p.Title).OneOf() },
		func(p *post, r *input.Rules) { r.Field(&p.Title).MaxLen(-1) },
		func(p *post, r *input.Rules) { r.Field(&p.Title); r.Field(&p.Title) },
		func(p *post, r *input.Rules) { r.Field(new(string)) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("expected invalid declaration to panic")
				}
			}()
			input.Define(declare)
		}()
	}
}

// ExampleDefine binds only the fields an author may supply.
func ExampleDefine() {
	create := input.Define(func(p *post, r *input.Rules) {
		r.Field(&p.Title).NotBlank()
	})
	p, err := create.Decode(context.Background(), strings.NewReader(`{"title":"First post","ID":42}`))
	fmt.Println(p.Title, p.ID, err)
	// Output: First post 0 <nil>
}
