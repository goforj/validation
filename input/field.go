package input

import (
	"fmt"
	"reflect"
	"slices"

	"github.com/goforj/validation"
)

// Field declares input rules for one selected model field. Define snapshots its configuration.
type Field struct {
	name     string
	index    int
	kind     reflect.Kind
	optional bool
	checks   []func(string, reflect.Value) validation.Field
}

// Optional skips the field's rules when its JSON key is absent. Explicit null is invalid.
func (f *Field) Optional() *Field {
	f.optional = true
	return f
}

// NotBlank requires at least one non-whitespace character while preserving the submitted text.
func (f *Field) NotBlank() *Field {
	f.requireText("NotBlank")
	f.checks = append(f.checks, func(name string, v reflect.Value) validation.Field {
		return validation.String(name, v.String()).NotBlank()
	})
	return f
}

// MaxLen limits the number of Unicode code points in a string.
func (f *Field) MaxLen(max int) *Field {
	f.requireText("MaxLen")
	if max < 0 {
		panic(fmt.Sprintf("input: %s: MaxLen requires a nonnegative limit", f.name))
	}
	f.checks = append(f.checks, func(name string, v reflect.Value) validation.Field {
		return validation.String(name, v.String()).Max(max)
	})
	return f
}

// OneOf accepts the listed text values.
func (f *Field) OneOf(values ...string) *Field {
	f.requireText("OneOf")
	if len(values) == 0 {
		panic(fmt.Sprintf("input: %s: OneOf requires choices", f.name))
	}
	choices := slices.Clone(values)
	f.checks = append(f.checks, func(name string, v reflect.Value) validation.Field {
		return validation.String(name, v.String()).In(choices...)
	})
	return f
}

// Range requires a signed integer within the inclusive bounds.
func (f *Field) Range(min, max int64) *Field {
	if f.kind < reflect.Int || f.kind > reflect.Int64 || min > max {
		panic(fmt.Sprintf("input: %s: Range requires a signed integer and ordered bounds", f.name))
	}
	f.checks = append(f.checks, func(name string, v reflect.Value) validation.Field {
		return validation.Number(name, v.Int()).Between(min, max)
	})
	return f
}

// requireText rejects mismatched rules during definition.
func (f *Field) requireText(rule string) {
	if f.kind != reflect.String {
		panic(fmt.Sprintf("input: %s: %s requires a text field", f.name, rule))
	}
}
