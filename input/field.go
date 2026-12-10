package input

import (
	"fmt"
	"reflect"
	"slices"
	"time"

	"goforj.dev/validation"
)

// Field declares input rules for one selected model field. Define snapshots its configuration.
type Field struct {
	name         string
	index        int
	kind         reflect.Kind
	optional     bool
	owner        *Rules
	checks       []fieldCheck
	presence     *presenceRule
	lastPresence bool
}

// fieldCheck builds a value rule with the current model's selected values.
type fieldCheck struct {
	build   func(string, reflect.Value, []reflect.Value, string) validation.Field
	message string
}

// presenceRule distinguishes unconditional value requirements from conditions on another field.
type presenceRule struct {
	when    func([]reflect.Value) bool
	message string
}

// Optional skips absent values. A present empty string, zero, or false still runs the rules.
func (f *Field) Optional() *Field {
	f.optional = true
	return f
}

// Required rejects an empty string or zero time. Optional still allows an absent field.
func (f *Field) Required() *Field {
	return f.requirePresence("Required", nil)
}

// RequiredWhen requires nonempty text or a nonzero time when the selected text field equals expected.
// Otherwise the field may be omitted. The referenced field may be declared later.
func (f *Field) RequiredWhen(other any, expected string) *Field {
	index := f.owner.textReference(other)
	return f.requirePresence("RequiredWhen", func(values []reflect.Value) bool {
		value := values[index]
		return value.IsValid() && value.String() == expected
	})
}

// requirePresence prevents a later declaration from silently replacing a presence condition.
func (f *Field) requirePresence(rule string, when func([]reflect.Value) bool) *Field {
	if f.kind != reflect.String && f.kind != reflect.Struct {
		panic("input: " + f.name + ": " + rule + " requires text or time.Time")
	}
	if f.presence != nil {
		panic(fmt.Sprintf("input: %s: declare only one of Required and RequiredWhen", f.name))
	}
	f.presence = &presenceRule{when: when}
	f.lastPresence = true
	return f
}

// Message overrides the preceding rule's message while preserving its error code.
func (f *Field) Message(message string) *Field {
	if f.lastPresence {
		f.presence.message = message
	} else if n := len(f.checks); n > 0 {
		f.checks[n-1].message = message
	} else {
		panic(fmt.Sprintf("input: %s: Message requires a preceding rule", f.name))
	}
	return f
}

// appendCheck keeps the root package's rule codes and messages on selected model fields.
func appendCheck[F interface {
	validation.Field
	Message(string) F
}](f *Field, build func(string, reflect.Value, []reflect.Value) F) *Field {
	f.checks = append(f.checks, fieldCheck{build: func(name string, value reflect.Value, values []reflect.Value, message string) validation.Field {
		check := build(name, value, values)
		if message != "" {
			check = check.Message(message)
		}
		return check
	}})
	f.lastPresence = false
	return f
}

// NotBlank requires at least one non-whitespace character while preserving the submitted text.
func (f *Field) NotBlank() *Field {
	f.requireText("NotBlank")
	return appendCheck(f, func(name string, v reflect.Value, _ []reflect.Value) validation.StringField[string] {
		return validation.String(name, v.String()).NotBlank()
	})
}

// MinLen requires at least min Unicode code points in a string.
func (f *Field) MinLen(min int) *Field {
	f.requireText("MinLen")
	if min < 0 {
		panic(fmt.Sprintf("input: %s: MinLen requires a nonnegative limit", f.name))
	}
	return appendCheck(f, func(name string, v reflect.Value, _ []reflect.Value) validation.StringField[string] {
		return validation.String(name, v.String()).Min(min)
	})
}

// MaxLen limits the number of Unicode code points in a string.
func (f *Field) MaxLen(max int) *Field {
	f.requireText("MaxLen")
	if max < 0 {
		panic(fmt.Sprintf("input: %s: MaxLen requires a nonnegative limit", f.name))
	}
	return appendCheck(f, func(name string, v reflect.Value, _ []reflect.Value) validation.StringField[string] {
		return validation.String(name, v.String()).Max(max)
	})
}

// IsEmail requires a valid email address using the root package's email rule.
func (f *Field) IsEmail() *Field {
	return f.textRule("IsEmail", validation.StringField[string].IsEmail)
}

// SameAs compares text or time with another selected field. A time field
// also accepts a fixed time.Time and compares instants across time zones.
func (f *Field) SameAs(other any) *Field {
	if f.kind == reflect.Struct {
		return f.timeBound("equal", "must match the expected time", other, time.Time.Equal)
	}
	f.requireText("SameAs")
	index := f.owner.textReference(other)
	return appendCheck(f, func(name string, v reflect.Value, values []reflect.Value) validation.BoolField[bool] {
		peer := values[index]
		return validation.Bool(name, peer.IsValid() && peer.String() == v.String()).Equal(true)
	})
}

// OneOf accepts the listed text values.
func (f *Field) OneOf(values ...string) *Field {
	f.requireText("OneOf")
	if len(values) == 0 {
		panic(fmt.Sprintf("input: %s: OneOf requires choices", f.name))
	}
	choices := slices.Clone(values)
	return appendCheck(f, func(name string, v reflect.Value, _ []reflect.Value) validation.StringField[string] {
		return validation.String(name, v.String()).In(choices...)
	})
}

// Min requires a signed integer greater than or equal to min.
func (f *Field) Min(min int64) *Field {
	f.requireSigned("Min")
	return appendCheck(f, func(name string, v reflect.Value, _ []reflect.Value) validation.NumberField[int64] {
		return validation.Number(name, v.Int()).Min(min)
	})
}

// MultipleOf requires a signed integer divisible by divisor.
func (f *Field) MultipleOf(divisor int64) *Field {
	f.requireSigned("MultipleOf")
	if divisor == 0 {
		panic("input: MultipleOf requires a nonzero divisor")
	}
	return appendCheck(f, func(name string, v reflect.Value, _ []reflect.Value) validation.NumberField[int64] {
		return validation.Number(name, v.Int()).MultipleOf(divisor)
	})
}

// Range requires a signed integer within the inclusive bounds.
func (f *Field) Range(min, max int64) *Field {
	f.requireSigned("Range")
	if min > max {
		panic(fmt.Sprintf("input: %s: Range requires ordered bounds", f.name))
	}
	return appendCheck(f, func(name string, v reflect.Value, _ []reflect.Value) validation.NumberField[int64] {
		return validation.Number(name, v.Int()).Between(min, max)
	})
}

// Accepted requires a true boolean value.
func (f *Field) Accepted() *Field {
	if f.kind != reflect.Bool {
		panic(fmt.Sprintf("input: %s: Accepted requires a boolean field", f.name))
	}
	return appendCheck(f, func(name string, v reflect.Value, _ []reflect.Value) validation.BoolField[bool] {
		return validation.Bool(name, v.Bool()).Accepted()
	})
}

// requireSigned rejects declarations that would narrow unsigned or floating-point values.
func (f *Field) requireSigned(rule string) {
	if f.kind < reflect.Int || f.kind > reflect.Int64 {
		panic(fmt.Sprintf("input: %s: %s requires a signed integer field", f.name, rule))
	}
}

// requireText rejects mismatched rules during definition.
func (f *Field) requireText(rule string) {
	if f.kind != reflect.String {
		panic(fmt.Sprintf("input: %s: %s requires a text field", f.name, rule))
	}
}
