// Package input validates selected fields of Go structs and binds JSON to the same fields.
package input

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"
)

// Validator holds an immutable field definition shared by Validate and Decode.
type Validator[T any] struct {
	fields []Field
}

// Rules identifies selected fields on the model supplied to Define.
type Rules struct {
	model      reflect.Value
	fields     []*Field
	references []int
}

// Define compiles selectors on a temporary model. It panics on invalid declarations
// so configuration errors surface before the application serves its first request.
func Define[T any](declare func(*T, *Rules)) *Validator[T] {
	model := new(T)
	rules := &Rules{model: reflect.ValueOf(model).Elem()}
	if rules.model.Kind() != reflect.Struct {
		panic("input: Define requires a struct model")
	}
	declare(model, rules)
	result := &Validator[T]{fields: make([]Field, len(rules.fields))}
	for i, field := range rules.fields {
		result.fields[i] = *field
		result.fields[i].checks = slices.Clone(field.checks)
		result.fields[i].owner = nil
		if field.presence != nil {
			presence := *field.presence
			result.fields[i].presence = &presence
		}
	}
	for _, index := range rules.references {
		if !slices.ContainsFunc(result.fields, func(f Field) bool { return f.index == index }) {
			panic(fmt.Sprintf("input: referenced field %s must also be selected", rules.model.Type().Field(index).Name))
		}
	}
	return result
}

// Field selects a direct exported scalar field by its address on the declaration model.
// Supported fields include time.Time and pointers to supported types.
// Its JSON key comes from the json tag or the Go field name.
func (r *Rules) Field(pointer any) *Field {
	i := r.fieldIndex(pointer)
	t := r.model.Type()
	sf := t.Field(i)
	name, options, _ := strings.Cut(sf.Tag.Get("json"), ",")
	if name == "-" || slices.Contains(strings.Split(options, ","), "string") {
		panic(fmt.Sprintf("input: %s.%s has an incompatible json tag", t, sf.Name))
	}
	if name == "" {
		name = sf.Name
	}
	for _, previous := range r.fields {
		if previous.name == name {
			panic(fmt.Sprintf("input: %s has two declarations for %q", t, name))
		}
	}
	field := &Field{owner: r, name: name, index: i, kind: scalarKind(sf.Type)}
	if field.kind == reflect.Invalid {
		panic(fmt.Sprintf("input: %s.%s requires a scalar field", t, sf.Name))
	}
	r.fields = append(r.fields, field)
	return field
}

// fieldIndex resolves an address on the declaration model without retaining caller values.
func (r *Rules) fieldIndex(pointer any) int {
	t := r.model.Type()
	for i := range t.NumField() {
		sf := t.Field(i)
		if sf.IsExported() && !sf.Anonymous && sf.Type.Size() != 0 && r.model.Field(i).Addr().Interface() == pointer {
			return i
		}
	}
	panic("input: expected the address of a direct exported field on " + t.String())
}

// textReference records a dependency for verification after all writable fields are known.
func (r *Rules) textReference(pointer any) int {
	return r.reference(pointer, reflect.String)
}

// reference resolves a peer on the declaration model, including forward references.
func (r *Rules) reference(pointer any, kind reflect.Kind) int {
	index := r.fieldIndex(pointer)
	if scalarKind(r.model.Type().Field(index).Type) != kind {
		panic("input: cross-field rule requires a peer of the same kind")
	}
	r.references = append(r.references, index)
	return index
}

// scalarKind classifies plain values, pointers and nullable database scalars.
func scalarKind(t reflect.Type) reflect.Kind {
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t == reflect.TypeFor[time.Time]() {
		return reflect.Struct
	}
	switch t.Kind() {
	case reflect.String, reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Float32, reflect.Float64:
		return t.Kind()
	}
	switch reflect.New(t).Interface().(type) {
	case interface{ SetValid(string) }:
		return reflect.String
	case interface{ SetValid(bool) }:
		return reflect.Bool
	case interface{ SetValid(int64) }:
		return reflect.Int64
	}
	return reflect.Invalid
}
