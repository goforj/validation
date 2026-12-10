package input

import (
	"context"
	"database/sql/driver"
	"fmt"
	"reflect"
	"time"

	"goforj.dev/validation"
)

// Validate checks an existing model without assigning any fields. Plain scalar values,
// including zero and false, are present. Nil pointers and database nulls are absent.
// A nullable type with SetValid must also implement driver.Valuer to read an existing value.
func (v *Validator[T]) Validate(ctx context.Context, model *T) error {
	if model == nil {
		return ErrInvalidPayload
	}
	target := reflect.ValueOf(model).Elem()
	values := make([]reflect.Value, target.NumField())
	for _, field := range v.fields {
		value, err := field.read(target.Field(field.index))
		if err != nil {
			return fmt.Errorf("input: read field %s: %w", field.name, err)
		}
		values[field.index] = value
	}
	return v.validate(ctx, values)
}

// read preserves absence and uses the database type's public scalar representation.
func (f Field) read(value reflect.Value) (reflect.Value, error) {
	value = reflect.Indirect(value)
	if !value.IsValid() || value.Kind() == f.kind {
		return value, nil
	}
	reader, ok := value.Addr().Interface().(driver.Valuer)
	if !ok {
		return reflect.Value{}, fmt.Errorf("%s must implement driver.Valuer to validate a stored value", value.Type())
	}
	scalar, err := reader.Value()
	result := reflect.ValueOf(scalar)
	if err == nil && result.IsValid() && result.Kind() != f.kind {
		return reflect.Value{}, fmt.Errorf("expected %s, got %s", f.kind, result.Kind())
	}
	return result, err
}

// validate evaluates presence and cross-field rules against a complete snapshot.
func (v *Validator[T]) validate(ctx context.Context, values []reflect.Value) error {
	var checks []validation.Field
	for _, field := range v.fields {
		value := values[field.index]
		requireKey, requireValue := !field.optional, field.presence != nil
		if rule := field.presence; rule != nil && rule.when != nil {
			requireKey = rule.when(values)
			requireValue = requireKey
		}
		if !value.IsValid() && !requireKey {
			continue
		}
		if !value.IsValid() || (requireValue && emptyRequiredValue(value)) {
			check := validation.String(field.name, "").Required()
			if rule := field.presence; rule != nil && rule.message != "" {
				check = check.Message(rule.message)
			}
			checks = append(checks, check)
			continue
		}
		for _, check := range field.checks {
			checks = append(checks, check.build(field.name, value, values, check.message))
		}
	}
	return validation.ValidateContext(ctx, checks...)
}

// emptyRequiredValue uses instant semantics for times and preserves whitespace in strings.
func emptyRequiredValue(value reflect.Value) bool {
	if value.Kind() == reflect.String {
		return value.String() == ""
	}
	return value.Interface().(time.Time).IsZero()
}
