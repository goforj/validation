package input

import (
	"reflect"
	"time"

	"goforj.dev/validation"
	"goforj.dev/validation/internal/violation"
)

// Before requires a time earlier than a fixed time.Time or another selected time field.
func (f *Field) Before(bound any) *Field {
	return f.timeBound("before", "must be before the specified time", bound, time.Time.Before)
}

// After requires a time later than a fixed time.Time or another selected time field.
func (f *Field) After(bound any) *Field {
	return f.timeBound("after", "must be after the specified time", bound, time.Time.After)
}

// AtOrBefore accepts the bound itself as well as earlier instants.
func (f *Field) AtOrBefore(bound any) *Field {
	return f.timeBound("max", "must be on or before the specified time", bound, func(v, limit time.Time) bool { return !v.After(limit) })
}

// AtOrAfter accepts the bound itself as well as later instants.
func (f *Field) AtOrAfter(bound any) *Field {
	return f.timeBound("min", "must be on or after the specified time", bound, func(v, limit time.Time) bool { return !v.Before(limit) })
}

// timeBound resolves field addresses at definition time and compares the current model's instants.
func (f *Field) timeBound(code, message string, bound any, compare func(time.Time, time.Time) bool) *Field {
	if f.kind != reflect.Struct {
		panic("input: " + f.name + ": time comparison requires time.Time")
	}
	fixed, constant := bound.(time.Time)
	peer := -1
	if !constant {
		peer = f.owner.reference(bound, reflect.Struct)
	}
	return appendCheck(f, func(name string, v reflect.Value, values []reflect.Value) validation.TimeField {
		return validation.Time(name, v.Interface().(time.Time)).Using(validation.RuleFunc[time.Time](func(value time.Time) error {
			limit := fixed
			if !constant {
				if !values[peer].IsValid() {
					return violation.Builtin(code, "requires the comparison time to be present", nil)
				}
				limit = values[peer].Interface().(time.Time)
			}
			if !compare(value, limit) {
				return violation.Builtin(code, message, nil)
			}
			return nil
		}))
	})
}
