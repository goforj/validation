package input_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"goforj.dev/validation/input"
)

// TestPatch checks omitted values, explicit zeros, rejected changes and decoder reuse.
func TestPatch(t *testing.T) {
	type record struct {
		ID    int
		Title string
		Open  bool
		Rank  *int
	}
	rules := input.Define(func(p *record, r *input.Rules) {
		r.Field(&p.Title).NotBlank()
		r.Field(&p.Open)
		r.Field(&p.Rank)
	})
	n := 3
	original := record{ID: 7, Title: "Draft", Open: true, Rank: &n}
	patch := rules.Patch(original)
	ctx := context.Background()
	got, err := patch.Decode(ctx, strings.NewReader(`{"ID":9,"Open":false,"Rank":0}`))
	if err != nil || got.ID != 7 || got.Open || got.Title != "Draft" || *got.Rank != 0 || n != 3 {
		t.Fatal(got, err)
	}
	again, err := patch.Decode(ctx, strings.NewReader("{}"))
	if err != nil || *again != original {
		t.Fatal(again, err)
	}
	for _, body := range []string{`{"Title":" "}`, `{"Rank":null}`, `{"Rank":"x"}`, `[]`} {
		if v, err := patch.Decode(ctx, strings.NewReader(body)); err == nil || v != nil {
			t.Fatal(body, v, err)
		}
	}
	original.Title = ""
	if v, err := rules.Patch(original).Decode(ctx, strings.NewReader("{}")); err == nil || v != nil {
		t.Fatal(v, err)
	}
}

// writeOnly exposes a database setter without the reader needed for omitted fields.
type writeOnly struct{ value string }

// SetValid stores the decoded value.
func (v *writeOnly) SetValid(s string) { v.value = s }

// TestPatchUnreadable checks that omitted fields cannot silently bypass validation.
func TestPatchUnreadable(t *testing.T) {
	type record struct{ Title writeOnly }
	rules := input.Define(func(p *record, r *input.Rules) { r.Field(&p.Title) })
	_, err := rules.Patch(record{}).Decode(context.Background(), strings.NewReader("{}"))
	if err == nil || errors.Is(err, input.ErrInvalidPayload) {
		t.Fatal(err)
	}
}

// indirectText stores a nullable scalar through a shared pointer.
type indirectText struct{ text *string }

// SetValid updates an allocated cell in place.
func (p *indirectText) SetValid(s string) {
	if p.text == nil {
		p.text = new(string)
	}
	*p.text = s
}

// TestPatchSetterIsolation protects the original record even if a later field fails.
func TestPatchSetterIsolation(t *testing.T) {
	type row struct {
		Value indirectText
		Title string
	}
	rules := input.Define(func(p *row, r *input.Rules) {
		r.Field(&p.Value)
		r.Field(&p.Title).NotBlank()
	})
	text := "old"
	original := row{Value: indirectText{text: &text}, Title: "draft"}
	patch := rules.Patch(original)
	if _, err := patch.Decode(context.Background(), strings.NewReader(`{"Value":"new","Title":" "}`)); err == nil || text != "old" {
		t.Fatal(text, err)
	}
	updated, err := patch.Decode(context.Background(), strings.NewReader(`{"Value":"new"}`))
	if err != nil || *updated.Value.text != "new" || text != "old" {
		t.Fatal(text, updated, err)
	}
}
