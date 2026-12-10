package input_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"regexp"
	"strings"
	"testing"
	"time"
	"unicode/utf8"

	"goforj.dev/validation"
	"goforj.dev/validation/input"
)

// TestTextRulesOnFields exercises the public model and JSON paths with the same values and error keys.
func TestTextRulesOnFields(t *testing.T) {
	type request struct {
		Value string `json:"wire_name"`
	}
	for _, tc := range []struct {
		code, good, bad string
		rule            func(*input.Field) *input.Field
	}{
		{"url", "https://example.com", "local", (*input.Field).IsURL},
		{"uuid", "00000000-0000-0000-0000-000000000000", "bad", (*input.Field).IsUUID},
		{"uuid_v4", "550e8400-e29b-41d4-a716-446655440000", "bad", (*input.Field).IsUUIDv4},
		{"uuid_v7", "01890f3e-7bdb-7cc2-98c4-dc0c0c07398f", "bad", (*input.Field).IsUUIDv7},
		{"ip", "192.0.2.1", "bad", (*input.Field).IsIP},
		{"ipv4", "192.0.2.1", "::1", (*input.Field).IsIPv4},
		{"ipv6", "::1", "192.0.2.1", (*input.Field).IsIPv6},
		{"json", "true", "{", (*input.Field).IsJSON},
		{"base64", "YQ==", "?", (*input.Field).IsBase64},
		{"ulid", "01ARZ3NDEKTSV4RRFFQ69G5FAV", "no", (*input.Field).IsULID},
		{"hostname", "db.example.com", "a b", (*input.Field).IsHostname},
		{"cidr", "192.0.2.0/24", "x", (*input.Field).IsCIDR},
		{"mac", "00:11:22:33:44:55", "x", (*input.Field).IsMAC},
		{"e164", "+14155552671", "123", (*input.Field).IsE164},
		{"base64_url", "__8", "?", (*input.Field).IsBase64URL},
		{"alpha", "Ada", "A1", (*input.Field).IsAlpha},
		{"alphanumeric", "A123", "A-", (*input.Field).IsAlphanumeric},
		{"digits", "0123", "1x", (*input.Field).IsDigits},
		{"ascii", "header", "é", (*input.Field).IsASCII},
		{"lowercase", "café", "A", (*input.Field).IsLowercase},
		{"uppercase", "ÉCOLE", "a", (*input.Field).IsUppercase},
		{"utf8", "こんにちは", "\xff", (*input.Field).IsUTF8},
		{"len", "猫犬", "猫", func(f *input.Field) *input.Field { return f.Len(2) }},
		{"contains", "book", "foo", func(f *input.Field) *input.Field { return f.Contains("ok") }},
		{"not_contains", "ok", "ox", func(f *input.Field) *input.Field { return f.NotContains("x") }},
		{"starts_with", "abc", "b", func(f *input.Field) *input.Field { return f.StartsWith("a") }},
		{"ends_with", "az", "za", func(f *input.Field) *input.Field { return f.EndsWith("z") }},
		{"match", "ABC", "abc", func(f *input.Field) *input.Field { return f.Match(regexp.MustCompile("^[A-Z]+$")) }},
		{"date", "2024-02-29", "2023-02-29", func(f *input.Field) *input.Field { return f.IsDate(time.DateOnly) }},
		{"date", "2026-11-10 10:00", "not a date", func(f *input.Field) *input.Field { return f.IsDateIn("2006-01-02 15:04", time.FixedZone("east", 3600)) }},
	} {
		t.Run(tc.code, func(t *testing.T) {
			schema := input.Define(func(m *request, r *input.Rules) { tc.rule(r.Field(&m.Value)) })
			for _, value := range []string{tc.good, tc.bad} {
				m := request{Value: value}
				results := []error{schema.Validate(t.Context(), &m)}
				if utf8.ValidString(value) {
					raw, err := json.Marshal(m)
					if err != nil {
						t.Fatal(err)
					}
					decoded, err := schema.Decode(t.Context(), bytes.NewReader(raw))
					if err == nil && *decoded != m {
						t.Fatalf("decoded %+v, want %+v", decoded, m)
					}
					results = append(results, err)
				}
				for _, err := range results {
					if value == tc.good {
						if err != nil {
							t.Fatal(err)
						}
						continue
					}
					var failures *validation.Errors
					if !errors.As(err, &failures) || failures.FieldCodes()["wire_name"] != tc.code {
						t.Fatalf("wrong failure: %v", err)
					}
				}
			}
		})
	}
}

// TestTimeComparisons covers forward references, immutable bounds, absent pointers, and wire errors.
func TestTimeComparisons(t *testing.T) {
	type booking struct {
		Start *time.Time `json:"start"`
		End   time.Time  `json:"end"`
		Kind  string     `json:"kind"`
		Packs int        `json:"packs"`
	}
	epoch := time.Unix(0, 0).UTC()
	schema := input.Define(func(b *booking, r *input.Rules) {
		r.Field(&b.End).RequiredWhen(&b.Kind, "scheduled").After(&b.Start).Before(epoch.Add(24 * time.Hour))
		r.Field(&b.Start).Optional()
		r.Field(&b.Kind)
		r.Field(&b.Packs).MultipleOf(3)
	})
	start := epoch.Add(time.Hour)
	for _, tc := range []struct {
		value       booking
		field, code string
	}{
		{booking{&epoch, start, "scheduled", 6}, "", ""},
		{booking{&epoch, epoch.In(time.FixedZone("east", 3600)), "scheduled", 0}, "end", "after"},
		{booking{nil, start, "scheduled", 3}, "end", "after"},
		{booking{&epoch, time.Time{}, "scheduled", 3}, "end", "required"},
		{booking{&epoch, epoch.Add(24 * time.Hour), "scheduled", 3}, "end", "before"},
		{booking{&epoch, start, "scheduled", 5}, "packs", "multiple_of"},
	} {
		raw, err := json.Marshal(tc.value)
		if err != nil {
			t.Fatal(err)
		}
		if tc.value.Start == nil {
			raw = bytes.Replace(raw, []byte(`"start":null,`), nil, 1)
		}
		decoded, err := schema.Decode(t.Context(), bytes.NewReader(raw))
		if err == nil && (decoded.Start == nil || !decoded.Start.Equal(*tc.value.Start) || !decoded.End.Equal(tc.value.End)) {
			t.Fatal(decoded)
		}
		for _, err := range []error{err, schema.Validate(t.Context(), &tc.value)} {
			if tc.code == "" {
				if err != nil {
					t.Fatal(err)
				}
				continue
			}
			var failures *validation.Errors
			if !errors.As(err, &failures) || failures.FieldCodes()[tc.field] != tc.code || len(failures.Issues()[0].Parameters) > 0 {
				t.Fatalf("wrong failure (%s/%s): %v", tc.field, tc.code, err)
			}
		}
	}
	if _, err := schema.Decode(t.Context(), strings.NewReader(`{"kind":"draft","packs":0}`)); err != nil {
		t.Fatal(err)
	}
	for _, raw := range []string{`{"start":"bad"}`, `{"start":null}`, `{"end":10}`} {
		if _, err := schema.Decode(t.Context(), strings.NewReader(raw)); !errors.Is(err, input.ErrInvalidPayload) {
			t.Fatalf("accepted %s: %v", raw, err)
		}
	}
}

// TestInvalidFieldConstraints checks that invalid configuration is caught when constructing a definition.
func TestInvalidFieldConstraints(t *testing.T) {
	type model struct {
		Text  string
		At    time.Time
		Count int
	}
	for _, declare := range []func(*model, *input.Rules){
		func(m *model, r *input.Rules) { r.Field(&m.Text).Len(-1) },
		func(m *model, r *input.Rules) { r.Field(&m.Text).Match(nil) },
		func(m *model, r *input.Rules) { r.Field(&m.Text).Contains("") },
		func(m *model, r *input.Rules) { r.Field(&m.Text).NotContains("") },
		func(m *model, r *input.Rules) { r.Field(&m.Text).StartsWith("") },
		func(m *model, r *input.Rules) { r.Field(&m.Text).EndsWith("") },
		func(m *model, r *input.Rules) { r.Field(&m.Text).IsDate("") },
		func(m *model, r *input.Rules) { r.Field(&m.Text).IsDateIn(time.DateOnly, nil) },
		func(m *model, r *input.Rules) { r.Field(&m.Count).MultipleOf(0) },
		func(m *model, r *input.Rules) { r.Field(&m.Text).After(time.Time{}) },
		func(m *model, r *input.Rules) { r.Field(&m.At).Before(&m.Text) },
		func(m *model, r *input.Rules) { r.Field(&m.At).IsHostname() },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("accepted invalid declaration")
				}
			}()
			input.Define(declare)
		}()
	}
}

// TestInclusiveAndExactTimes checks both edges and equality across offset representations.
func TestInclusiveAndExactTimes(t *testing.T) {
	type schedule struct{ Event, Confirmation time.Time }
	bound := time.Unix(1000, 0).UTC()
	schema := input.Define(func(s *schedule, r *input.Rules) {
		r.Field(&s.Event).AtOrAfter(bound).AtOrBefore(bound)
		r.Field(&s.Confirmation).SameAs(&s.Event)
	})
	for _, tc := range []struct {
		event, confirmation time.Time
		key, code           string
	}{
		{bound, bound.In(time.FixedZone("east", 7200)), "", ""},
		{bound.Add(-1), bound.Add(-1), "Event", "min"},
		{bound.Add(1), bound.Add(1), "Event", "max"},
		{bound, bound.Add(1), "Confirmation", "equal"},
	} {
		value := schedule{tc.event, tc.confirmation}
		body, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		_, decodeErr := schema.Decode(t.Context(), bytes.NewReader(body))
		for _, err := range []error{decodeErr, schema.Validate(t.Context(), &value)} {
			if tc.code == "" {
				if err != nil {
					t.Fatal(err)
				}
				continue
			}
			var issues *validation.Errors
			if !errors.As(err, &issues) || issues.FieldCodes()[tc.key] != tc.code {
				t.Fatalf("want %s at %s, got %v", tc.code, tc.key, err)
			}
		}
	}
}
