package input

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"reflect"
)

// ErrInvalidPayload identifies malformed JSON objects and incompatible JSON field types.
var ErrInvalidPayload error = invalidPayload{}

// invalidPayload provides the field-code contract for input that could not be decoded.
type invalidPayload struct{}

// Error describes the malformed object without retaining submitted data.
func (invalidPayload) Error() string { return "invalid input payload" }

// FieldCodes returns nil because malformed input has no validated fields.
func (invalidPayload) FieldCodes() map[string]string { return nil }

// Decode reads one JSON object and returns a fresh model only after all selected fields pass.
// Unknown keys are ignored. A missing required key is a validation error.
func (v *Validator[T]) Decode(ctx context.Context, body io.Reader) (*T, error) {
	return v.decode(ctx, body, nil)
}

// PatchInput decodes changes against a shallow copy of the current record.
type PatchInput[T any] struct {
	rules   *Validator[T]
	current T
}

// Patch keeps omitted fields and validates the complete result. Explicit zero
// values replace existing values. Null is rejected, as in Decode. Use an
// update-specific definition to restrict the fields a caller may change.
func (v *Validator[T]) Patch(current T) PatchInput[T] {
	return PatchInput[T]{rules: v, current: current}
}

// Decode returns a separate record on each call. Unselected keys are ignored.
func (p PatchInput[T]) Decode(ctx context.Context, body io.Reader) (*T, error) {
	return p.rules.decode(ctx, body, &p.current)
}

// decode uses the stored value of omitted fields only for partial updates.
func (v *Validator[T]) decode(ctx context.Context, body io.Reader, model *T) (*T, error) {
	data, err := io.ReadAll(body)
	if err != nil {
		return nil, err
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(data, &object); err != nil || object == nil {
		return nil, ErrInvalidPayload
	}
	patch := model != nil
	if !patch {
		model = new(T)
	}
	target := reflect.ValueOf(model).Elem()
	values := make([]reflect.Value, target.NumField())
	for _, field := range v.fields {
		raw, present := object[field.name]
		if !present {
			if patch {
				value, err := field.read(target.Field(field.index))
				if err != nil {
					return nil, fmt.Errorf("input: read field %s: %w", field.name, err)
				}
				values[field.index] = value
			}
			continue
		}
		if bytes.Equal(raw, []byte("null")) {
			return nil, fmt.Errorf("%w: %s cannot be null", ErrInvalidPayload, field.name)
		}
		dest := target.Field(field.index)
		// A custom setter may write through a pointer shared with the stored record.
		// Start supplied fields from zero, just as for a new record.
		dest.SetZero()
		value, err := decodeScalar(raw, dest)
		if err != nil {
			return nil, fmt.Errorf("%w: invalid %s", ErrInvalidPayload, field.name)
		}
		values[field.index] = value
	}
	if err := v.validate(ctx, values); err != nil {
		return nil, err
	}
	return model, nil
}

// decodeScalar uses the wire scalar type for nullable database fields as well.
func decodeScalar(raw json.RawMessage, dest reflect.Value) (reflect.Value, error) {
	if dest.Kind() == reflect.Pointer {
		dest.Set(reflect.New(dest.Type().Elem()))
		dest = dest.Elem()
	}
	switch target := dest.Addr().Interface().(type) {
	case interface{ SetValid(string) }:
		return decodeNullable(raw, target.SetValid)
	case interface{ SetValid(bool) }:
		return decodeNullable(raw, target.SetValid)
	case interface{ SetValid(int64) }:
		return decodeNullable(raw, target.SetValid)
	}
	return dest, json.Unmarshal(raw, dest.Addr().Interface())
}

// decodeNullable preserves omitted database values while checking supplied JSON types strictly.
func decodeNullable[T any](raw json.RawMessage, set func(T)) (reflect.Value, error) {
	var value T
	if err := json.Unmarshal(raw, &value); err != nil {
		return reflect.Value{}, err
	}
	set(value)
	return reflect.ValueOf(value), nil
}
