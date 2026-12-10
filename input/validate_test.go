package input_test

import (
	"context"
	"database/sql/driver"
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/goforj/validation"
	"github.com/goforj/validation/input"
)

type signup struct {
	Password     *string `json:"password"`
	Confirmation string  `json:"confirmation"`
	Type         string  `json:"type"`
	Company      *string `json:"company"`
	Email        string  `json:"email"`
	Age          int     `json:"age"`
	Terms        bool    `json:"terms"`
}

// TestRegistrationParity runs forward references, field messages, and plain scalar rules through both entry points.
func TestRegistrationParity(t *testing.T) {
	var required, content *input.Field
	registration := input.Define(func(u *signup, r *input.Rules) {
		r.Field(&u.Confirmation).SameAs(&u.Password)
		required = r.Field(&u.Company).RequiredWhen(&u.Type, "business").Message("Enter a company.")
		r.Field(&u.Type).OneOf("business", "personal")
		r.Field(&u.Password).Required().MinLen(2)
		content = r.Field(&u.Email).Required().IsEmail().Message("Enter an email address.")
		r.Field(&u.Age).Min(18)
		r.Field(&u.Terms).Accepted()
	})
	required.Message("changed after Define")
	content.Message("changed after Define")
	pass := "界界"
	business := "GoForj"
	for _, tc := range []struct {
		name, raw string
		model     signup
		want      []string
	}{
		{"personal", `{"confirmation":"界界","password":"界界","type":"personal","email":"ada@example.com","age":18,"terms":true}`, signup{&pass, pass, "personal", nil, "ada@example.com", 18, true}, nil},
		{"business", `{"company":"GoForj","password":"界界","confirmation":"界界","type":"business","email":"ada@example.com","age":18,"terms":true}`, signup{&pass, pass, "business", &business, "ada@example.com", 18, true}, nil},
		{"invalid", `{"password":"界界","confirmation":"wrong","type":"business","email":"bad","age":0,"terms":false}`, signup{&pass, "wrong", "business", nil, "bad", 0, false}, []string{"confirmation:equal", "company:required", "email:email", "age:min", "terms:accepted"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			before := tc.model
			_, decodeErr := registration.Decode(context.Background(), strings.NewReader(tc.raw))
			for _, err := range []error{decodeErr, registration.Validate(context.Background(), &tc.model)} {
				if tc.want == nil {
					if err != nil {
						t.Fatal(err)
					}
					continue
				}
				var failures *validation.Errors
				if !errors.As(err, &failures) || len(failures.Issues()) != len(tc.want) {
					t.Fatal(err)
				}
				for i, issue := range failures.Issues() {
					if issue.Path+":"+issue.Code != tc.want[i] {
						t.Errorf("issue %d: %+v", i, issue)
					}
				}
				if failures.First("company") != "Enter a company." || failures.First("email") != "Enter an email address." {
					t.Fatal(failures.Messages())
				}
			}
			if tc.model != before {
				t.Fatal("Validate modified the registration")
			}
		})
	}
}

// TestModelPresence distinguishes missing keys, nil pointers, present zero values, and explicit null.
func TestModelPresence(t *testing.T) {
	schema := input.Define(func(s *signup, r *input.Rules) {
		r.Field(&s.Password).Optional().Required().Message("Password is empty.").MinLen(2)
		r.Field(&s.Confirmation).SameAs(&s.Password)
		r.Field(&s.Company).RequiredWhen(&s.Type, "business")
		r.Field(&s.Type).Optional()
		r.Field(&s.Age).Min(0)
		r.Field(&s.Terms)
	})
	for _, tc := range []struct{ raw, path, code string }{
		{`{"password":"a","confirmation":"a","terms":false,"age":0}`, "password", "min"},
		{`{"password":"","confirmation":"","terms":false,"age":0}`, "password", "required"},
		{`{"password":"ok","confirmation":"ok","type":"business","company":"","age":0,"terms":false}`, "company", "required"},
		{`{"password":"ok","confirmation":"ok","type":"personal","company":"","age":0,"terms":false}`, "", ""},
		{`{"confirmation":"","terms":false,"age":0}`, "confirmation", "equal"},
		{`{"password":"ok","confirmation":"ok","age":0}`, "terms", "required"},
	} {
		_, err := schema.Decode(nil, strings.NewReader(tc.raw))
		if tc.path == "" {
			if err != nil {
				t.Fatal(err)
			}
			continue
		}
		var invalid *validation.Errors
		if !errors.As(err, &invalid) || invalid.FieldCodes()[tc.path] != tc.code {
			t.Errorf("%s: %v", tc.raw, err)
		}
	}
	if err := schema.Validate(nil, nil); !errors.Is(err, input.ErrInvalidPayload) {
		t.Fatal(err)
	}
	_, err := schema.Decode(nil, strings.NewReader(`{"company":null}`))
	if !errors.Is(err, input.ErrInvalidPayload) {
		t.Fatal(err)
	}
	password := "okay"
	model := signup{Password: &password, Confirmation: password}
	if err := schema.Validate(nil, &model); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := schema.Validate(ctx, &model); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}

// TestCrossFieldDefinitionErrors rejects invalid selectors, types and unattached messages at declaration.
func TestCrossFieldDefinitionErrors(t *testing.T) {
	for _, fn := range []func(*signup, *input.Rules){
		func(u *signup, r *input.Rules) { r.Field(&u.Email).Message("no rule") },
		func(u *signup, r *input.Rules) { r.Field(&u.Email).MinLen(-1) },
		func(u *signup, r *input.Rules) { r.Field(&u.Email).Min(1) },
		func(u *signup, r *input.Rules) { r.Field(&u.Age).IsEmail() },
		func(u *signup, r *input.Rules) { r.Field(&u.Age).Required() },
		func(u *signup, r *input.Rules) { r.Field(&u.Email).Required().RequiredWhen(&u.Type, "business") },
		func(u *signup, r *input.Rules) { r.Field(&u.Age).Accepted() },
		func(u *signup, r *input.Rules) { r.Field(&u.Email).SameAs(&u.Age) },
		func(u *signup, r *input.Rules) { r.Field(&u.Email).SameAs(new(string)) },
		func(u *signup, r *input.Rules) { r.Field(&u.Email).RequiredWhen(&u.Type, "business") },
	} {
		func() {
			defer func() {
				if recover() == nil {
					t.Error("expected declaration to panic")
				}
			}()
			input.Define(fn)
		}()
	}
}

type storedText struct {
	value driver.Value
	err   error
}

// SetValid sets the scalar used when binding incoming JSON.
func (s *storedText) SetValid(value string) { s.value = value }

// Value exposes the value the database would receive.
func (s storedText) Value() (driver.Value, error) { return s.value, s.err }

// TestModelNullableValues checks both scalar contracts and preserves operational errors from the model.
func TestModelNullableValues(t *testing.T) {
	type model struct {
		Title      storedText
		Unreadable nullableText
	}
	validator := input.Define(func(m *model, r *input.Rules) { r.Field(&m.Title).Optional().NotBlank() })
	failure := errors.New("cannot read")
	for _, tc := range []struct {
		stored storedText
		valid  bool
	}{
		{storedText{}, true}, {storedText{value: "ok"}, true}, {storedText{value: " "}, false}, {storedText{value: 123}, false}, {storedText{err: failure}, false},
	} {
		err := validator.Validate(nil, &model{Title: tc.stored})
		if (err == nil) != tc.valid || (tc.stored.err != nil && !errors.Is(err, tc.stored.err)) {
			t.Fatal(tc, err)
		}
	}
	writeOnly := input.Define(func(m *model, r *input.Rules) { r.Field(&m.Unreadable) })
	if err := writeOnly.Validate(nil, &model{}); err == nil || !strings.Contains(err.Error(), "driver.Valuer") {
		t.Fatal(err)
	}
}

// TestConcurrentModelValues checks that each call evaluates its own peer fields.
func TestConcurrentModelValues(t *testing.T) {
	v := input.Define(func(s *signup, r *input.Rules) { r.Field(&s.Password); r.Field(&s.Confirmation).SameAs(&s.Password) })
	var workers sync.WaitGroup
	for _, pass := range []string{"first", "second", "third"} {
		workers.Add(1)
		go func() {
			defer workers.Done()
			for range 100 {
				if err := v.Validate(nil, &signup{Password: &pass, Confirmation: pass}); err != nil {
					t.Error(err)
					return
				}
			}
		}()
	}
	workers.Wait()
}
