package input

import (
	"reflect"
	"regexp"
	"time"

	"goforj.dev/validation"
)

// textRule attaches the root string rule to a model field and uses its JSON key for errors.
func (f *Field) textRule(name string, apply func(validation.StringField[string]) validation.StringField[string]) *Field {
	f.requireText(name)
	return appendCheck(f, func(key string, value reflect.Value, _ []reflect.Value) validation.StringField[string] {
		return apply(validation.String(key, value.String()))
	})
}

// IsURL requires an absolute HTTP or HTTPS URL with a host.
func (f *Field) IsURL() *Field {
	return f.textRule("IsURL", validation.StringField[string].IsURL)
}

// IsUUID requires a canonical UUID, including nil and max UUIDs.
func (f *Field) IsUUID() *Field {
	return f.textRule("IsUUID", validation.StringField[string].IsUUID)
}

// IsUUIDv4 requires a canonical version 4 UUID.
func (f *Field) IsUUIDv4() *Field {
	return f.textRule("IsUUIDv4", validation.StringField[string].IsUUIDv4)
}

// IsUUIDv7 requires a canonical version 7 UUID.
func (f *Field) IsUUIDv7() *Field {
	return f.textRule("IsUUIDv7", validation.StringField[string].IsUUIDv7)
}

// IsIP requires an unzoned IP address literal.
func (f *Field) IsIP() *Field {
	return f.textRule("IsIP", validation.StringField[string].IsIP)
}

// IsIPv4 requires an IPv4 address literal.
func (f *Field) IsIPv4() *Field {
	return f.textRule("IsIPv4", validation.StringField[string].IsIPv4)
}

// IsIPv6 requires an unzoned IPv6 address literal.
func (f *Field) IsIPv6() *Field {
	return f.textRule("IsIPv6", validation.StringField[string].IsIPv6)
}

// IsJSON requires any valid JSON document, including scalar values.
func (f *Field) IsJSON() *Field {
	return f.textRule("IsJSON", validation.StringField[string].IsJSON)
}

// IsBase64 requires strict standard padded Base64 without whitespace.
func (f *Field) IsBase64() *Field {
	return f.textRule("IsBase64", validation.StringField[string].IsBase64)
}

// IsULID requires a case-insensitive 128-bit ULID.
func (f *Field) IsULID() *Field {
	return f.textRule("IsULID", validation.StringField[string].IsULID)
}

// IsHostname requires ASCII DNS labels, optionally ending in a root dot.
func (f *Field) IsHostname() *Field {
	return f.textRule("IsHostname", validation.StringField[string].IsHostname)
}

// IsCIDR requires an IP prefix without normalizing host bits.
func (f *Field) IsCIDR() *Field {
	return f.textRule("IsCIDR", validation.StringField[string].IsCIDR)
}

// IsMAC requires a 48-bit or 64-bit link-layer address.
func (f *Field) IsMAC() *Field {
	return f.textRule("IsMAC", validation.StringField[string].IsMAC)
}

// IsE164 requires international phone-number syntax, without assignment checks.
func (f *Field) IsE164() *Field {
	return f.textRule("IsE164", validation.StringField[string].IsE164)
}

// IsBase64URL requires strict padded or raw URL-safe Base64.
func (f *Field) IsBase64URL() *Field {
	return f.textRule("IsBase64URL", validation.StringField[string].IsBase64URL)
}

// IsAlpha requires nonempty ASCII letters.
func (f *Field) IsAlpha() *Field {
	return f.textRule("IsAlpha", validation.StringField[string].IsAlpha)
}

// IsAlphanumeric requires nonempty ASCII letters and digits.
func (f *Field) IsAlphanumeric() *Field {
	return f.textRule("IsAlphanumeric", validation.StringField[string].IsAlphanumeric)
}

// IsDigits requires nonempty ASCII decimal digits.
func (f *Field) IsDigits() *Field {
	return f.textRule("IsDigits", validation.StringField[string].IsDigits)
}

// IsASCII requires nonempty ASCII text, including control bytes.
func (f *Field) IsASCII() *Field {
	return f.textRule("IsASCII", validation.StringField[string].IsASCII)
}

// IsLowercase requires valid UTF-8 with at least one cased letter and no uppercase or titlecase letters.
func (f *Field) IsLowercase() *Field {
	return f.textRule("IsLowercase", validation.StringField[string].IsLowercase)
}

// IsUppercase requires valid UTF-8 with at least one cased letter and no lowercase or titlecase letters.
func (f *Field) IsUppercase() *Field {
	return f.textRule("IsUppercase", validation.StringField[string].IsUppercase)
}

// IsUTF8 requires valid UTF-8, including empty text.
func (f *Field) IsUTF8() *Field {
	return f.textRule("IsUTF8", validation.StringField[string].IsUTF8)
}

// Len requires exactly length Unicode code points.
func (f *Field) Len(length int) *Field {
	if length < 0 {
		panic("input: Len requires a nonnegative length")
	}
	return f.textRule("Len", func(s validation.StringField[string]) validation.StringField[string] { return s.Len(length) })
}

// Contains requires a substring.
func (f *Field) Contains(text string) *Field {
	if text == "" {
		panic("input: Contains requires nonempty text")
	}
	return f.textRule("Contains", func(s validation.StringField[string]) validation.StringField[string] { return s.Contains(text) })
}

// NotContains rejects a substring.
func (f *Field) NotContains(text string) *Field {
	if text == "" {
		panic("input: NotContains requires nonempty text")
	}
	return f.textRule("NotContains", func(s validation.StringField[string]) validation.StringField[string] { return s.NotContains(text) })
}

// StartsWith requires a text prefix.
func (f *Field) StartsWith(prefix string) *Field {
	if prefix == "" {
		panic("input: StartsWith requires nonempty text")
	}
	return f.textRule("StartsWith", func(s validation.StringField[string]) validation.StringField[string] { return s.StartsWith(prefix) })
}

// EndsWith requires a text suffix.
func (f *Field) EndsWith(suffix string) *Field {
	if suffix == "" {
		panic("input: EndsWith requires nonempty text")
	}
	return f.textRule("EndsWith", func(s validation.StringField[string]) validation.StringField[string] { return s.EndsWith(suffix) })
}

// Match requires the supplied regular expression to match.
func (f *Field) Match(pattern *regexp.Regexp) *Field {
	if pattern == nil {
		panic("input: Match requires a compiled pattern")
	}
	return f.textRule("Match", func(s validation.StringField[string]) validation.StringField[string] { return s.Match(pattern) })
}

// IsDate accepts text matching layout and interprets unzoned values in UTC.
func (f *Field) IsDate(layout string) *Field { return f.IsDateIn(layout, time.UTC) }

// IsDateIn accepts a date or local time in the specified layout and location.
func (f *Field) IsDateIn(layout string, location *time.Location) *Field {
	if layout == "" || location == nil {
		panic("input: IsDateIn requires a layout and location")
	}
	return f.textRule("IsDateIn", func(s validation.StringField[string]) validation.StringField[string] {
		return s.IsDateIn(layout, location)
	})
}
