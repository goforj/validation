package input_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/goforj/validation/input"
)

type nullableText struct{ value string }
type nullableInt struct{ value int64 }
type nullableBool struct{ value bool }

// SetValid marks a supplied text value.
func (n *nullableText) SetValid(v string) { n.value = v }

// SetValid marks a supplied integer value.
func (n *nullableInt) SetValid(v int64) { n.value = v }

// SetValid marks a supplied boolean value.
func (n *nullableBool) SetValid(v bool) { n.value = v }

// TestNullableScalars checks the SetValid contract used by database-generated model fields.
func TestNullableScalars(t *testing.T) {
	type model struct {
		Title   nullableText
		Count   nullableInt
		Enabled nullableBool
	}
	schema := input.Define(func(m *model, r *input.Rules) {
		r.Field(&m.Title).NotBlank()
		r.Field(&m.Count).Range(1, 2)
		r.Field(&m.Enabled)
	})
	m, err := schema.Decode(context.Background(), strings.NewReader(`{"Title":"ok","Count":1,"Enabled":true}`))
	if err != nil || m.Title.value != "ok" || m.Count.value != 1 || !m.Enabled.value {
		t.Fatalf("got %+v, %v", m, err)
	}
	_, err = schema.Decode(context.Background(), strings.NewReader(`{"Title":"ok","Count":"1","Enabled":true}`))
	if !errors.Is(err, input.ErrInvalidPayload) {
		t.Fatal(err)
	}
	want := errors.New("read failed")
	_, err = schema.Decode(context.Background(), iotest.ErrReader(want))
	if !errors.Is(err, want) {
		t.Fatal(err)
	}
}

// TestUnsupportedSelectors catches model metadata that cannot be represented by the scalar binder.
func TestUnsupportedSelectors(t *testing.T) {
	type model struct {
		hidden  string
		Ignored string `json:"-"`
		Quoted  int    `json:",string"`
		Nested  struct{ A int }
		Z       struct{}
	}
	for _, call := range []func(){
		func() { input.Define(func(_ *int, _ *input.Rules) {}) },
		func() { input.Define(func(m *model, r *input.Rules) { r.Field(&m.hidden) }) },
		func() { input.Define(func(m *model, r *input.Rules) { r.Field(&m.Ignored) }) },
		func() { input.Define(func(m *model, r *input.Rules) { r.Field(&m.Quoted) }) },
		func() { input.Define(func(m *model, r *input.Rules) { r.Field(&m.Nested) }) },
		func() { input.Define(func(m *model, r *input.Rules) { r.Field(&m.Z) }) },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("expected declaration error")
				}
			}()
			call()
		}()
	}
}
