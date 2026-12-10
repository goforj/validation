<p align="center">
  <img src="docs/assets/logo.png" width="300" alt="GoForj validation gopher with a checklist">
</p>

<p align="center">Validate JSON against the fields of your Go model and get a populated struct back.</p>

<p align="center">
  <a href="https://pkg.go.dev/goforj.dev/validation"><img src="https://pkg.go.dev/badge/goforj.dev/validation.svg" alt="Go Reference"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue.svg" alt="MIT License"></a>
  <a href="https://github.com/goforj/validation/actions/workflows/ci.yml"><img src="https://github.com/goforj/validation/actions/workflows/ci.yml/badge.svg" alt="CI"></a>
  <a href="https://github.com/goforj/validation/actions/workflows/security.yml"><img src="https://github.com/goforj/validation/actions/workflows/security.yml/badge.svg" alt="Security"></a>
  <img src="https://img.shields.io/badge/go-1.24%2B-blue.svg" alt="Go 1.24 or newer">
  <!-- goforj:release-badges:start -->
<a href="https://github.com/goforj/validation/releases/latest"><img src="https://img.shields.io/github/v/release/goforj/validation?label=version" alt="Latest release"></a>
  <a href="https://github.com/goforj/validation/releases"><img src="https://img.shields.io/badge/dynamic/json?url=https%3A%2F%2Fraw.githubusercontent.com%2Fgoforj%2Fvalidation%2Frelease-badges%2Frelease.json&amp;query=%24.count&amp;label=releases&amp;color=blue" alt="Published GitHub release count"></a>
<!-- goforj:release-badges:end -->
  <a href="https://app.codecov.io/gh/goforj/validation"><img src="docs/assets/coverage.svg" alt="Measured unit coverage"></a>
  <a href="docs/quality.json"><img src="docs/assets/tests.svg" alt="Executed Go tests"></a>

</p>

<!-- goforj:navigation:start -->
<p align="center">
  <a href="#quick-start">Quick Start</a> ·
  <a href="#how-it-works">How It Works</a> ·
  <a href="#runnable-examples">Examples</a> ·
  <a href="docs/api.md">API</a>
</p>
<!-- goforj:navigation:end -->

<a id="bind-json-to-selected-model-fields"></a>

## Quick start

Let authors set a post's title and body while the database assigns its ID. Install the library with Go 1.24 or newer.

```sh
go get goforj.dev/validation
```

Import `goforj.dev/validation/input`. Select the direct, exported scalar fields an author can write. `input.Define` reads their JSON names from the struct tags.

```go
// Post keeps the database-assigned ID alongside the author's title and body.
type Post struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Body  string `json:"body"`
}

var createPost = input.Define(func(p *Post, r *input.Rules) {
	r.Field(&p.Title).NotBlank().MaxLen(200)
	r.Field(&p.Body).NotBlank()
})
```

Pass a request body to `Decode`. For `{"id":99,"title":"Field notes","body":"The first frost arrived."}`, the result is a fresh `*Post` you can pass to your repository.

```go
post, err := createPost.Decode(ctx, body)
if err != nil {
	return err
}

fmt.Printf("%s (ID %d)\n", post.Title, post.ID)
// Field notes (ID 0)
```

The submitted `id` is ignored because the definition selects only `Title` and `Body`. A blank body returns a `*validation.Errors` with the code `not_blank` under the JSON field name `body`. [Run the complete example](examples/createpost/main.go).

Selected fields are required by default. Use `.Optional()` to allow omission and a pointer field when you need to distinguish omission from a submitted zero value. Explicit JSON `null` returns a decoding error.

In a GoForj Web handler, `post, err := web.BindValid(ctx, createPost)` uses the same definition. [Save a post with GoForj Web](https://goforj.dev/data/save-posts#save-the-title-and-body).

<a id="validating-a-registration"></a>

## Validate a registration

Use the same definition when your caller already has a struct. Select both sides of a cross-field rule by their Go fields. Password confirmation uses the password on the current registration, and only business accounts need a company name.

```go
var registration = input.Define(func(u *Registration, r *input.Rules) {
	r.Field(&u.Name).Required().MinLen(2).MaxLen(100)
	r.Field(&u.Email).Required().IsEmail().Message("Enter a valid email address.")

	r.Field(&u.Password).Required().MinLen(12)
	r.Field(&u.PasswordConfirmation).Required().SameAs(&u.Password)

	r.Field(&u.AccountType).OneOf("personal", "business")
	r.Field(&u.Company).RequiredWhen(&u.AccountType, "business")

	r.Field(&u.Age).Min(18)
	r.Field(&u.Terms).Accepted()
})
```

Pass the existing registration to `Validate`. The method reads its fields without modifying them.

```go
registrationErr := registration.Validate(context.Background(), &req)
```

A failed rule returns a `*validation.Errors`. For example, the `IsEmail` failure keeps the code `email` and uses the message supplied by `Message`. [Run the registration example](examples/quickstart/main.go).

## Enroll a device

Select the three fields on `Device` that a client supplies. The format methods use the same rules for a decoded struct and for JSON.

```go
var enroll = input.Define(func(d *Device, r *input.Rules) {
	r.Field(&d.ID).IsULID()
	r.Field(&d.Host).IsHostname()
	r.Field(&d.MAC).IsMAC()
})
```

The enrollment returns a field error if the ID, hostname, or MAC address is invalid. [Runnable device enrollment](examples/moreformats/main.go) · [All field rules](https://pkg.go.dev/goforj.dev/validation/input#Field).

## Check a booking window

For a booking with two `time.Time` fields, compare the end with the start on the current booking.

```go
var booking = input.Define(func(b *Booking, r *input.Rules) {
	r.Field(&b.StartsAt).Required()
	r.Field(&b.EndsAt).Required().After(&b.StartsAt)
})
```

An end equal to or earlier than the start fails with the code `after`. Use `booking.Validate(ctx, &req)` for an existing booking or `booking.Decode(ctx, body)` for an RFC 3339 JSON request. [Runnable booking example](examples/time/main.go).

## How it works

A definition reads only the fields you select. JSON keys are required by default. On an existing struct, zero and false are present values. Rules return a `*validation.Errors` with field names, messages, and stable codes. [Validation contracts](docs/contracts.md).

## Runnable examples

Run `go run ./examples/time` from the repository root to try the booking example. Each program below has a test for its displayed output.

| Task | Example |
| --- | --- |
| Bind a post or validate a registration | [Post](examples/createpost/main.go) · [Registration](examples/quickstart/main.go) |
| Validate a webhook or enroll a device | [Webhook](examples/formats/main.go) · [Device](examples/moreformats/main.go) |
| Validate optional PATCH fields | [HTTP handler](examples/httppatch/main.go) |
| Check an order's line items or a payment amount | [Order](examples/nested/main.go) · [Payment](examples/decimal/main.go) |
| Apply a custom rule or check with a service | [Custom rule](examples/custom/main.go) · [Request context](examples/context/main.go) |

## API index

Browse the [field methods](https://pkg.go.dev/goforj.dev/validation/input#Field) or look up [value rules and runnable examples by category](docs/api.md).

## Development

```sh
make test
make test-race
make vet
make test-coverage
make generate
make check-generated
```

The root module contains the library and executable examples. The separate docs module contains documentation tooling. See [development](docs/development.md) for checks and [validation contracts](docs/contracts.md) for API behavior.

The [initial release review](docs/release-readiness.md) records the review passes, fixes, and verification evidence.
