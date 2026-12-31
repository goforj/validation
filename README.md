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
  <a href="#patch-a-model">PATCH</a> ·
  <a href="#how-it-works">How It Works</a> ·
  <a href="#runnable-examples">Examples</a> ·
  <a href="#api-index">API</a>
</p>
<!-- goforj:navigation:end -->

<a id="bind-json-to-selected-model-fields"></a>

## Quick start

Let authors write a post and choose whether to allow comments. The database assigns its ID. Install the library with Go 1.24 or newer.

```sh
go get goforj.dev/validation
```

Import `goforj.dev/validation/input`. Select the direct, exported scalar fields an author can write. `input.Define` reads their JSON names from the struct tags.

```go
// Post keeps the database ID alongside the fields an author can edit.
type Post struct {
	ID       int    `json:"id"`
	Title    string `json:"title"`
	Body     string `json:"body"`
	Comments bool   `json:"comments"`
}

// postRules selects the fields shared by create and update requests.
var postRules = input.Define(func(p *Post, r *input.Rules) {
	r.Field(&p.Title).NotBlank().MaxLen(200)
	r.Field(&p.Body).NotBlank()
	r.Field(&p.Comments).Optional()
})
```

Pass a request body to `Decode`. For `{"id":99,"title":"Field notes","body":"The first frost arrived."}`, the result is a fresh `*Post` you can pass to your repository.

```go
post, err := postRules.Decode(ctx, body)
if err != nil {
	return err
}

fmt.Printf("%s (ID %d)\n", post.Title, post.ID)
// Field notes (ID 0)
```

The decoder ignores `id` because the definition leaves it out. A blank body returns a `*validation.Errors` with the code `not_blank` under the JSON field name `body`. [Run the complete example](examples/createpost/main.go).

Selected fields are required by default. Use `.Optional()` to allow omission and a pointer field when you need to distinguish omission from a submitted zero value. Explicit JSON `null` returns a decoding error.

In a GoForj Web handler, `post, err := web.BindValid(ctx, postRules)` uses the same definition. [Save a post with GoForj Web](https://goforj.dev/data/save-posts#save-the-title-and-body).

<a id="patch-a-model"></a>

## Validate a PATCH request

An author turns off comments on post 42. The request also tries to change the ID. Use the same rules as the quick start to apply only the fields the author can edit.

```json
{"comments":false,"id":99}
```

With that JSON in `payload`, [the example](examples/createpost/main.go) applies the changes to a shallow copy of the post and validates the result. Explicit values such as `false` and `0` replace stored values.

```go
current := Post{
	ID:       42,
	Title:    "Field notes",
	Body:     "First frost",
	Comments: true,
}
body := strings.NewReader(payload)
updated, err := postRules.Patch(current).Decode(ctx, body)
if err != nil {
	return err
}
fmt.Println(updated.ID, updated.Title, updated.Comments)
// 42 Field notes false
fmt.Println(current.Comments)
// true
```

| Request | Result |
| --- | --- |
| `{}` | Keep the existing values and validate the whole post. |
| `{"comments":false}` | Turn comments off. Omitted fields keep their values. |
| `{"title":" "}` | Reject the blank title with `not_blank`. |
| `{"comments":null}` | Reject the payload. A boolean must be `true` or `false`. |

In a GoForj Web handler, use `updated, err := web.BindValid(ctx, postRules.Patch(current))`. Load the record and check the caller's access first. Use a separate definition if the writable fields differ between creation and updates.

### Allow an explicit null

A profile update can omit an email address or explicitly clear it with JSON `null`. Use `validation.Input[string]` to preserve that distinction.

```go
// profilePatch lets clients omit the email or explicitly clear it with null.
type profilePatch struct {
	Email validation.Input[string] `json:"email"`
}
```

The [availability check](#check) runs only for a supplied, well-formed address. The [complete HTTP handler](examples/httppatch/main.go) returns 400 for malformed JSON, 422 for validation failures, and 500 if the availability service fails.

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
err := registration.Validate(context.Background(), &req)
```

A failed rule returns a `*validation.Errors`. For example, the `IsEmail` failure keeps the code `email` and uses the message supplied by `Message`. [Run the registration example](examples/quickstart/main.go).

Inspect the failure message for a field or use the stable codes in an API response.

```go
var failures *validation.Errors
if errors.As(err, &failures) {
	fmt.Println(failures.First("email"))
	// Enter a valid email address.

	for _, issue := range failures.Issues() {
		fmt.Println(issue.Path, issue.Code)
	}
	// email email
	// password_confirmation equal
	// company required
	// terms accepted
}
```

## How it works

A definition reads only the fields you select. JSON keys are required by default. On an existing struct, zero and false are present values. Rules return a `*validation.Errors` with field names, messages, and stable codes. [Validation contracts](docs/contracts.md).

## Runnable examples

Run an example from the repository root, for example `go run ./examples/time`. Try [a booking window](#after) for a cross-field time comparison or [device enrollment](#isulid) for identifier and network formats.

[createpost](examples/createpost/main.go) · [quickstart](examples/quickstart/main.go) · [formats](examples/formats/main.go) · [patch](examples/patch/main.go) · [httppatch](examples/httppatch/main.go) · [nested](examples/nested/main.go) · [custom](examples/custom/main.go) · [context](examples/context/main.go) · [domain](examples/domain/main.go) · [errors](examples/errors/main.go) · [constraints](examples/constraints/main.go) · [advanced](examples/advanced/main.go) · [time](examples/time/main.go) · [presence](examples/presence/main.go) · [moreformats](examples/moreformats/main.go) · [policies](examples/policies/main.go) · [decimal](examples/decimal/main.go) · [currency](examples/currency/main.go)

## API index

Jump to an example by rule or browse the [standalone API reference](docs/api.md).

| Group | Functions |
| ---: | :--- |
| **Model input** | [Validator.Patch](#patch-a-model) · [input.Define · Rules.Field · Validator.Decode](#bind-json-to-selected-model-fields) · [Validator.Validate · SameAs · RequiredWhen](#validating-a-registration) |
| **Values** | [String](#string) · [Validate](#validate) · [In](#in) |
| **Formats** | [IsEmail](#isemail) · [IsURL](#isurl) |
| **Conditions** | [Field](#field) |
| **Availability checks** | [Check](#check) |
| **Collections** | [Group](#group) · [Slice](#slice) · [Each](#each) |
| **Custom rules** | [Using](#using) · [Invalid](#invalid) |
| **Context** | [ValidateContext](#validatecontext) · [ContextRuleFunc](#contextrulefunc) |
| **Domain values** | [Value](#value) · [RuleFunc](#rulefunc) |
| **Errors** | [Label](#label) · [Message](#message) · [First](#first) · [Messages](#messages) · [Issues](#issues) |
| **Catalog items** | [Match](#match) · [Min](#min) · [NotBlank](#notblank) |
| **Print jobs** | [StartsWith](#startswith) · [MultipleOf](#multipleof) |
| **Collection constraints** | [Map](#map) · [Unique](#unique) · [UniqueBy](#uniqueby) · [HasKey](#haskey) · [OnlyKeys](#onlykeys) |
| **Check a booking window** | [After](#after) · [Required](#required) |
| **Optional inputs** | [Presence](#presence) · [StringInput](#stringinput) · [Nullable](#nullable) · [Optional](#optional) · [Provided](#provided) · [Null](#null) · [IsPresent](#ispresent) · [IsNull](#isnull) · [Get](#get) |
| **Enroll a device** | [IsULID](#isulid) · [IsHostname](#ishostname) · [IsMAC](#ismac) |
| **Webhook events** | [IsUUIDv7](#isuuidv7) · [IsUUIDv4](#isuuidv4) · [IsUUID](#isuuid) · [IsJSON](#isjson) · [IsBase64](#isbase64) |
| **Network addresses** | [IsCIDR](#iscidr) · [IsIP](#isip) · [IsIPv4](#isipv4) · [IsIPv6](#isipv6) |
| **Device activation** | [IsE164](#ise164) · [IsBase64URL](#isbase64url) · [IsDigits](#isdigits) · [Len](#len) |
| **Product labels** | [IsAlphanumeric](#isalphanumeric) · [IsUppercase](#isuppercase) · [IsAlpha](#isalpha) · [IsLowercase](#islowercase) · [IsUTF8](#isutf8) · [NotContains](#notcontains) · [IsASCII](#isascii) · [EndsWith](#endswith) · [Contains](#contains) |
| **Local dates** | [IsDate](#isdate) · [IsDateIn](#isdatein) |
| **Numeric bounds** | [Number](#number) · [GreaterThan](#greaterthan) · [LessThan](#lessthan) · [Between](#between) |
| **Excluded values** | [NotEqual](#notequal) · [NotIn](#notin) · [Equal](#equal) |
| **Deployment approval** | [When](#when) · [Bool](#bool) · [Accepted](#accepted) · [RequiredIf](#requiredif) · [Max](#max) |
| **Renewal times** | [Time](#time) · [Before](#before) |
| **Composition** | [Any](#any) · [All](#all) · [Not](#not) |
| **Evaluation policy** | [New](#new) · [CollectAll](#collectall) · [StopOnFirstError](#stoponfirsterror) · [FormatMessages](#formatmessages) |
| **Exact decimals** | [Decimal](#decimal) · [MaxScale](#maxscale) |
| **Currencies** | [Currency](#currency) · [USD](#usd) · [EUR](#eur) · [GBP](#gbp) |

## Values

<a id="string"></a>

<a id="validate"></a>

<a id="in"></a>

### String · Validate · In

String starts a deferred chain for a borrowed application value.

```go
regionErr := validation.Validate(validation.String("region", "eu-west").In("us-east", "eu-west"))

fmt.Println(regionErr)
// <nil>
```

## Formats

<a id="isemail"></a>

<a id="isurl"></a>

### IsEmail · IsURL

IsEmail requires a bare ASCII mailbox with a dotted domain.

```go
var webhook = input.Define(func(w *Webhook, r *input.Rules) {
	r.Field(&w.URL).IsURL()
	r.Field(&w.OwnerEmail).IsEmail()
})
```

## Conditions

<a id="field"></a>

### Field

Optional skips nil pointers and builds validation lazily for non-nil values.

```go
var profile = input.Define(func(p *ProfilePatch, r *input.Rules) {
	r.Field(&p.Email).Optional().IsEmail()
})
```

## Availability checks

<a id="check"></a>

### Check

Check attaches a context-aware application check.

```go
// validate runs the application's availability check only for well-formed addresses.
func (p profilePatch) validate(ctx context.Context, available func(context.Context, string) error) error {
	email := validation.StringInput("email", p.Email).Nullable().IsEmail().Check(available)
	return validation.ValidateContext(ctx, email)
}
```

## Collections

<a id="group"></a>

<a id="slice"></a>

<a id="each"></a>

### Group · Slice · Each

Group prefixes child paths with a literal parent label.

```go
items := []Item{{SKU: "book", Quantity: 0}}

err := validation.Validate(
	validation.Group("address", validation.String("city", "").Required()),

	validation.Slice("items", items).
		Each(func(item Item) []validation.Field {
			return []validation.Field{
				validation.String("sku", item.SKU).Required(),
				validation.Number("quantity", item.Quantity).Min(1),
			}
		}),
)

var failures *validation.Errors
if errors.As(err, &failures) {
	for _, issue := range failures.Issues() {
		fmt.Println(issue.Path, issue.Code)
	}
}
// address.city required
// items.0.quantity min
```

## Custom rules

<a id="using"></a>

<a id="invalid"></a>

### Using · Invalid

Using attaches a reusable validator for the exact value type.

```go
// AllowedDomain requires the configured company domain.
type AllowedDomain string

// Validate rejects addresses outside the company.
func (r AllowedDomain) Validate(value string) error {
	_, domain, ok := strings.Cut(value, "@")
	if !ok || !strings.EqualFold(domain, string(r)) {
		return validation.Invalid("email_domain", "Use your company email address.")
	}
	return nil
}
```

```go
err := validation.Validate(
	validation.String("email", "ada@other.example").IsEmail().Using(AllowedDomain("goforj.dev")),
)

fmt.Println(err)
// Use your company email address.
```

## Context

<a id="validatecontext"></a>

<a id="contextrulefunc"></a>

### ValidateContext · ContextRuleFunc

ValidateContext evaluates with request cancellation and the configured collection policy.

```go
unavailable := errors.New("directory unavailable")

lookup := validation.ContextRuleFunc[string](func(context.Context, string) error { return unavailable })
email := validation.String("email", "ada@example.com").IsEmail().Using(lookup)
err := validation.ValidateContext(context.Background(), email)

fmt.Println(errors.Is(err, unavailable))
// true
```

## Domain values

<a id="value"></a>

<a id="rulefunc"></a>

### Value · RuleFunc

Value starts a deferred chain for a borrowed application value.

```go
window := validation.RuleFunc[DeliveryDays](func(days DeliveryDays) error {
	if days < 0 || days > 30 {
		return validation.Invalid("delivery_window", "Choose delivery within 30 days.")
	}
	return nil
})

err := validation.Validate(validation.Value("delivery_days", DeliveryDays(7)).Using(window))
fmt.Println(err)
// <nil>
fmt.Println(window.Validate(40))
// Choose delivery within 30 days.
```

## Errors

<a id="label"></a>

<a id="message"></a>

<a id="first"></a>

<a id="messages"></a>

<a id="issues"></a>

### Label · Message · First · Messages · Issues

Label sets the human-readable field name without changing its output path.

```go
email := validation.String("email", "bad").Label("email address")
err := validation.Validate(email.IsEmail().Message("Enter your work email address."))

var failures *validation.Errors
if errors.As(err, &failures) {
	fmt.Println(failures.First("email"))
	// Enter your work email address.

	fmt.Println(failures.Messages()["email"])
	// [Enter your work email address.]

	fmt.Println(failures.Issues()[0].Code)
	// email
}
```

## Catalog items

<a id="match"></a>

<a id="min"></a>

<a id="notblank"></a>

### Match · Min · NotBlank

Match requires a match against an already compiled, caller-owned expression.

```go
var skuPattern = regexp.MustCompile(`^[A-Z]+-[0-9]+$`)
var catalogItem = input.Define(func(i *Item, r *input.Rules) {
	r.Field(&i.SKU).NotBlank().Match(skuPattern)
	r.Field(&i.ReorderAt).Min(1)
})
```

## Print jobs

<a id="startswith"></a>

<a id="multipleof"></a>

### StartsWith · MultipleOf

StartsWith requires a literal prefix.

```go
var printRun = input.Define(func(job *PrintRun, r *input.Rules) {
	r.Field(&job.Press).StartsWith("press-")
	r.Field(&job.Labels).Range(100, 10000).MultipleOf(100)
})
```

## Collection constraints

<a id="map"></a>

<a id="unique"></a>

<a id="uniqueby"></a>

<a id="haskey"></a>

<a id="onlykeys"></a>

### Map · Unique · UniqueBy · HasKey · OnlyKeys

Map starts a deferred chain for a borrowed string-keyed map.

```go
// label checks a map value independently of its key.
func label(_ string, value string) []validation.Field {
	return []validation.Field{validation.String("", value).NotBlank()}
}
```

```go
products := []Product{{ID: 1}, {ID: 2}}
labels := map[string]string{"category": "books"}
byID := validation.UniqueBy(func(p Product) int { return p.ID })

err := validation.Validate(
	validation.Slice("tags", []string{"go", "books"}).Unique(),
	validation.Slice("products", products).Using(byID),
	validation.Map("labels", labels).HasKey("category").OnlyKeys("category").Each(label),
)

fmt.Println(err)
// <nil>
```

<a id="dates-and-times"></a>

## Check a booking window

<a id="after"></a>

<a id="required"></a>

### After · Required

After requires an instant strictly later than other.

```go
var booking = input.Define(func(b *Booking, r *input.Rules) {
	r.Field(&b.StartsAt).Required()
	r.Field(&b.EndsAt).Required().After(&b.StartsAt)
})
```

## Optional inputs

<a id="presence"></a>

<a id="stringinput"></a>

<a id="nullable"></a>

<a id="optional"></a>

<a id="provided"></a>

<a id="null"></a>

<a id="ispresent"></a>

<a id="isnull"></a>

<a id="get"></a>

### Presence · StringInput · Nullable · Optional · Provided · Null · IsPresent · IsNull · Get

Presence defers child validation until input contains a non-null value.
Use an empty child path to retain path, or a named child to append a segment.

```go
// nonBlank reuses a nonblank string rule.
func nonBlank(value string) validation.Field {
	return validation.String("nickname", value).NotBlank()
}
```

```go
seats := validation.Provided(0)
name := validation.Null[string]()

err := validation.Validate(
	validation.Presence("seats", seats, func(value int) validation.Field {
		return validation.Number("", value).Min(0)
	}).Required(),

	validation.StringInput("name", name).Nullable().NotBlank(),
)

fmt.Println(err)
// <nil>

fmt.Println(seats.IsPresent(), name.IsNull())
// true true
```

```go
value, present := validation.Provided(false).Get()
fmt.Println(value, present)
// false true
```

```go
var nickname *string
fmt.Println(validation.Validate(validation.Optional(nickname, nonBlank)))
// <nil>

blank := " "
fmt.Println(validation.Validate(validation.Optional(&blank, nonBlank)))
// The nickname field must not be blank.
```

<a id="device-enrollment"></a>

## Enroll a device

<a id="isulid"></a>

<a id="ishostname"></a>

<a id="ismac"></a>

### IsULID · IsHostname · IsMAC

IsULID requires a case-insensitive 128-bit ULID.

```go
var enroll = input.Define(func(d *Device, r *input.Rules) {
	r.Field(&d.ID).IsULID()
	r.Field(&d.Host).IsHostname()
	r.Field(&d.MAC).IsMAC()
})
```

## Webhook events

<a id="isuuidv7"></a>

<a id="isuuidv4"></a>

<a id="isuuid"></a>

<a id="isjson"></a>

<a id="isbase64"></a>

### IsUUIDv7 · IsUUIDv4 · IsUUID · IsJSON · IsBase64

IsUUIDv7 requires a canonical version 7 UUID.

```go
var event = input.Define(func(m *Event, r *input.Rules) {
	r.Field(&m.ID).IsUUIDv7()
	r.Field(&m.DeliveryID).IsUUIDv4()
	r.Field(&m.SourceID).IsUUID()
	r.Field(&m.Payload).IsJSON()
	r.Field(&m.Signature).IsBase64()
})
```

## Network addresses

<a id="iscidr"></a>

<a id="isip"></a>

<a id="isipv4"></a>

<a id="isipv6"></a>

### IsCIDR · IsIP · IsIPv4 · IsIPv6

IsCIDR requires an IP prefix without normalizing host bits.

```go
var network = input.Define(func(m *Network, r *input.Rules) {
	r.Field(&m.Subnet).IsCIDR()
	r.Field(&m.Gateway).IsIP()
	r.Field(&m.IPv4).IsIPv4()
	r.Field(&m.IPv6).IsIPv6()
})
```

## Device activation

<a id="ise164"></a>

<a id="isbase64url"></a>

<a id="isdigits"></a>

<a id="len"></a>

### IsE164 · IsBase64URL · IsDigits · Len

IsE164 requires international phone-number syntax, without assignment checks.

```go
var activation = input.Define(func(m *Activation, r *input.Rules) {
	r.Field(&m.Phone).IsE164()
	r.Field(&m.Token).IsBase64URL()
	r.Field(&m.PIN).IsDigits().Len(6)
})
```

## Product labels

<a id="isalphanumeric"></a>

<a id="isuppercase"></a>

<a id="isalpha"></a>

<a id="islowercase"></a>

<a id="isutf8"></a>

<a id="notcontains"></a>

<a id="isascii"></a>

<a id="endswith"></a>

<a id="contains"></a>

### IsAlphanumeric · IsUppercase · IsAlpha · IsLowercase · IsUTF8 · NotContains · IsASCII · EndsWith · Contains

IsAlphanumeric requires nonempty ASCII letters and digits.

```go
var productLabel = input.Define(func(m *ProductLabel, r *input.Rules) {
	r.Field(&m.SKU).IsAlphanumeric().IsUppercase()
	r.Field(&m.Language).IsAlpha().IsLowercase()
	r.Field(&m.Title).IsUTF8().NotContains("\n")
	r.Field(&m.Template).IsASCII().StartsWith("labels/").EndsWith(".txt")
	r.Field(&m.Barcode).Contains("-")
})
```

## Local dates

<a id="isdate"></a>

<a id="isdatein"></a>

### IsDate · IsDateIn

IsDate requires a value parseable with a Go time layout, using UTC for unzoned input.

```go
var pickup = input.Define(func(m *Pickup, r *input.Rules) {
	r.Field(&m.Date).IsDate(time.DateOnly)
	r.Field(&m.DispatchCutoff).IsDateIn("2006-01-02 15:04", time.UTC)
})
```

## Numeric bounds

<a id="number"></a>

<a id="greaterthan"></a>

<a id="lessthan"></a>

<a id="between"></a>

### Number · GreaterThan · LessThan · Between

Between requires a value in the inclusive range [min, max]. Bounds must be finite and ordered.

```go
err := validation.Validate(
	validation.Number("sample_rate", 0.25).GreaterThan(0).LessThan(1),
	validation.Number("batch_size", 32).Between(1, 256),
)
fmt.Println(err)
// <nil>
```

## Excluded values

<a id="notequal"></a>

<a id="notin"></a>

<a id="equal"></a>

### NotEqual · NotIn · Equal

NotIn rejects the listed values and owns a copy of their slice.

```go
channel := "canary"
channelErr := validation.Validate(
	validation.String("channel", channel).NotEqual("stable").NotIn("disabled", "retired"),
	validation.String("confirmation", "canary").Equal(channel),
)
fmt.Println(channelErr)
// <nil>
```

## Deployment approval

<a id="when"></a>

<a id="bool"></a>

<a id="accepted"></a>

<a id="requiredif"></a>

<a id="max"></a>

### When · Bool · Accepted · RequiredIf · Max

RequiredIf applies an emptiness check only when condition is true.

```go
emergency := true
approvalErr := validation.Validate(
	validation.When(emergency, func() validation.Field {
		return validation.Bool("approved", true).Accepted()
	}),
	validation.String("reason", "Restore service").RequiredIf(emergency).Max(200),
)
fmt.Println(approvalErr)
// <nil>
```

## Renewal times

<a id="time"></a>

<a id="before"></a>

### Time · Before

Before requires an instant strictly earlier than other.

```go
expiresAt := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
renewAt := expiresAt.AddDate(0, 0, -7)
err := validation.Validate(validation.Time("renew_at", renewAt).Before(expiresAt))
fmt.Println(err)
// <nil>
```

## Composition

<a id="any"></a>

<a id="all"></a>

<a id="not"></a>

### Any · All · Not

Any accepts a value when a rule succeeds; operational errors abort evaluation.

```go
// prefix accepts codes from one order namespace.
func prefix(text string) validation.Rule[string] {
	return validation.RuleFunc[string](func(code string) error {
		if strings.HasPrefix(code, text) {
			return nil
		}
		return validation.Invalid("prefix", "Unexpected order prefix.")
	})
}
```

```go
orderCode := validation.All(
	validation.Any(prefix("PO-"), prefix("INV-")),
	validation.Not(prefix("PO-TEST-")),
)
fmt.Println(orderCode.Validate("INV-42"))
// <nil>
fmt.Println(orderCode.Validate("PO-TEST-42"))
// must not satisfy the excluded rule
```

## Evaluation policy

<a id="new"></a>

<a id="collectall"></a>

<a id="stoponfirsterror"></a>

<a id="formatmessages"></a>

### New · CollectAll · StopOnFirstError · FormatMessages

New creates a validator with first-violation-per-field collection and default messages.

```go
validator := validation.New().CollectAll().FormatMessages(func(issue validation.Issue) string {
	return issue.Path + ": " + issue.Code
})

name := validation.String("name", "a").Min(3).Contains("z")
err := validator.Validate(name)

var failures *validation.Errors
if errors.As(err, &failures) {
	fmt.Println(failures.Messages()["name"])
	// [name: min name: contains]
}

err = validator.StopOnFirstError().Validate(name, validation.Number("age", 0).Min(18))

fmt.Println(err)
// name: min
```

## Exact decimals

<a id="decimal"></a>

<a id="maxscale"></a>

### Decimal · MaxScale

Decimal starts a deferred chain for signed decimal text without exponent notation.
Values require ASCII integer digits and may include a fractional part with digits after the point.

```go
amount := json.Number("1234.50")
err := validation.Validate(validation.Decimal("amount", amount).Min("0.01").MaxScale(2))
fmt.Println(err)
// <nil>
```

## Currencies

<a id="currency"></a>

<a id="usd"></a>

<a id="eur"></a>

<a id="gbp"></a>

### Currency · USD · EUR · GBP

Currency starts a deferred currency allowlist, configured with selectors such as USD and EUR.
Select at least one currency before validation; string and defined-string inputs are supported.

```go
err := validation.Validate(validation.Currency("currency", validation.EUR).USD().EUR().GBP())
fmt.Println(err)
// <nil>
```

See the [complete currency selector list](#currency-selectors).


<a id="currency-selectors"></a>

## Currency selectors

<details>
<summary>All 178 currency selectors</summary>

| Initial | Selectors |
| :--- | :--- |
| A | .AED() · .AFN() · .ALL() · .AMD() · .AOA() · .ARS() · .AUD() · .AWG() · .AZN() |
| B | .BAM() · .BBD() · .BDT() · .BHD() · .BIF() · .BMD() · .BND() · .BOB() · .BOV() · .BRL() · .BSD() · .BTN() · .BWP() · .BYN() · .BZD() |
| C | .CAD() · .CDF() · .CHE() · .CHF() · .CHW() · .CLF() · .CLP() · .CNY() · .COP() · .COU() · .CRC() · .CUP() · .CVE() · .CZK() |
| D | .DJF() · .DKK() · .DOP() · .DZD() |
| E | .EGP() · .ERN() · .ETB() · .EUR() |
| F | .FJD() · .FKP() |
| G | .GBP() · .GEL() · .GHS() · .GIP() · .GMD() · .GNF() · .GTQ() · .GYD() |
| H | .HKD() · .HNL() · .HTG() · .HUF() |
| I | .IDR() · .ILS() · .INR() · .IQD() · .IRR() · .ISK() |
| J | .JMD() · .JOD() · .JPY() |
| K | .KES() · .KGS() · .KHR() · .KMF() · .KPW() · .KRW() · .KWD() · .KYD() · .KZT() |
| L | .LAK() · .LBP() · .LKR() · .LRD() · .LSL() · .LYD() |
| M | .MAD() · .MDL() · .MGA() · .MKD() · .MMK() · .MNT() · .MOP() · .MRU() · .MUR() · .MVR() · .MWK() · .MXN() · .MXV() · .MYR() · .MZN() |
| N | .NAD() · .NGN() · .NIO() · .NOK() · .NPR() · .NZD() |
| O | .OMR() |
| P | .PAB() · .PEN() · .PGK() · .PHP() · .PKR() · .PLN() · .PYG() |
| Q | .QAR() |
| R | .RON() · .RSD() · .RUB() · .RWF() |
| S | .SAR() · .SBD() · .SCR() · .SDG() · .SEK() · .SGD() · .SHP() · .SLE() · .SOS() · .SRD() · .SSP() · .STN() · .SVC() · .SYP() · .SZL() |
| T | .THB() · .TJS() · .TMT() · .TND() · .TOP() · .TRY() · .TTD() · .TWD() · .TZS() |
| U | .UAH() · .UGX() · .USD() · .USN() · .UYI() · .UYU() · .UYW() · .UZS() |
| V | .VED() · .VES() · .VND() · .VUV() |
| W | .WST() |
| X | .XAD() · .XAF() · .XAG() · .XAU() · .XBA() · .XBB() · .XBC() · .XBD() · .XCD() · .XCG() · .XDR() · .XOF() · .XPD() · .XPF() · .XPT() · .XSU() · .XTS() · .XUA() · .XXX() |
| Y | .YER() |
| Z | .ZAR() · .ZMW() · .ZWG() |

</details>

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
