# Validation API examples

[Model validation guide](../README.md) · [All field methods](https://pkg.go.dev/goforj.dev/validation/input#Field) · [Package reference](https://pkg.go.dev/goforj.dev/validation)

| Group | Functions |
| ---: | :--- |
| **Model input** | [input.Define · Rules.Field · Validator.Decode](../README.md#bind-json-to-selected-model-fields) · [Validator.Validate · SameAs · RequiredWhen](../README.md#validating-a-registration) |
| **Values** | [String](#string) · [Validate](#validate) |
| **Formats** | [IsEmail](#isemail) · [IsURL](#isurl) |
| **Conditions** | [When](#when) |
| **Collections** | [Group](#group) · [Slice](#slice) · [Each](#each) |
| **Custom rules** | [Using](#using) · [Invalid](#invalid) |
| **Context** | [ValidateContext](#validatecontext) · [Check](#check) |
| **Domain values** | [Value](#value) · [RuleFunc](#rulefunc) · [ContextRuleFunc](#contextrulefunc) |
| **Errors** | [Label](#label) · [Message](#message) · [First](#first) · [Messages](#messages) · [Issues](#issues) |
| **Catalog items** | [Match](#match) · [Min](#min) |
| **Print jobs** | [StartsWith](#startswith) · [MultipleOf](#multipleof) |
| **Collection constraints** | [Map](#map) · [Unique](#unique) · [UniqueBy](#uniqueby) · [HasKey](#haskey) · [OnlyKeys](#onlykeys) |
| **Dates and times** | [After](#after) |
| **Optional inputs** | [Presence](#presence) · [StringInput](#stringinput) · [Nullable](#nullable) · [Optional](#optional) · [Provided](#provided) · [Null](#null) · [IsPresent](#ispresent) · [IsNull](#isnull) · [Get](#get) |
| **Device enrollment** | [IsULID](#isulid) · [IsHostname](#ishostname) · [IsMAC](#ismac) |
| **Composition** | [Any](#any) · [All](#all) · [Not](#not) |
| **Evaluation policy** | [New](#new) · [CollectAll](#collectall) · [StopOnFirstError](#stoponfirsterror) · [FormatMessages](#formatmessages) |
| **Exact decimals** | [Decimal](#decimal) · [MaxScale](#maxscale) |
| **Currencies** | [Currency](#currency) · [USD](#usd) · [EUR](#eur) · [GBP](#gbp) |

## Runnable programs

[createpost](../examples/createpost/main.go) · [quickstart](../examples/quickstart/main.go) · [formats](../examples/formats/main.go) · [patch](../examples/patch/main.go) · [nested](../examples/nested/main.go) · [custom](../examples/custom/main.go) · [context](../examples/context/main.go) · [domain](../examples/domain/main.go) · [errors](../examples/errors/main.go) · [constraints](../examples/constraints/main.go) · [advanced](../examples/advanced/main.go) · [time](../examples/time/main.go) · [presence](../examples/presence/main.go) · [moreformats](../examples/moreformats/main.go) · [policies](../examples/policies/main.go) · [decimal](../examples/decimal/main.go) · [currency](../examples/currency/main.go)

## Values

<a id="string"></a>

<a id="validate"></a>

### String · Validate

String starts a deferred chain for a borrowed application value.

```go
err := validation.Validate(validation.String("region", "eu-west").In("us-east", "eu-west"))

fmt.Println(err)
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

<a id="when"></a>

### When

When evaluates the callback lazily only when condition is true.

```go
return validation.Validate(
	validation.When(req.Email != nil, func() validation.Field {
		return validation.String("email", *req.Email).Required().IsEmail()
	}),
)
```

## Collections

<a id="group"></a>

<a id="slice"></a>

<a id="each"></a>

### Group · Slice · Each

Group prefixes child paths with a literal parent label.

```go
items := []Item{
	{SKU: "book", Quantity: 0},
}

err := validation.Validate(
	validation.Group("address",
		validation.String("city", "").Required(),
	),

	validation.Slice("items", items).Required().Max(100).
		Each(func(item Item) []validation.Field {
			return []validation.Field{
				validation.String("sku", item.SKU).Required(),
				validation.Number("quantity", item.Quantity).Min(1),
			}
		}),
)

failures := err.(*validation.Errors)
for _, issue := range failures.Issues() {
	fmt.Println(issue.Path, issue.Code)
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
type AllowedDomain struct {
	Domain string
}

// Validate rejects addresses outside the company.
func (r AllowedDomain) Validate(value string) error {
	_, domain, ok := strings.Cut(value, "@")
	if !ok || !strings.EqualFold(domain, r.Domain) {
		return validation.Invalid("email_domain", "Use your company email address.")
	}
	return nil
}
```

```go
err := validation.Validate(
	validation.String("email", "ada@other.example").
		Required().
		IsEmail().
		Using(AllowedDomain{Domain: "goforj.dev"}),
)

fmt.Println(err)
// Use your company email address.
```

## Context

<a id="validatecontext"></a>

<a id="check"></a>

### ValidateContext · Check

ValidateContext evaluates with request cancellation and the configured collection policy.

```go
unavailable := errors.New("directory unavailable")

err := validation.ValidateContext(
	context.Background(),
	validation.String("email", "ada@example.com").IsEmail().
		Check(func(ctx context.Context, email string) error {
			// A client would use ctx and email.
			return unavailable
		}),
)

fmt.Println(errors.Is(err, unavailable))
// true
```

## Domain values

<a id="value"></a>

<a id="rulefunc"></a>

<a id="contextrulefunc"></a>

### Value · RuleFunc · ContextRuleFunc

Value starts a deferred chain for a borrowed application value.

```go
window := validation.RuleFunc[Delivery](func(value Delivery) error {
	if value.Days > 30 {
		return validation.Invalid("delivery_window", "Choose delivery within 30 days.")
	}
	return nil
})

available := validation.ContextRuleFunc[Delivery](
	func(ctx context.Context, _ Delivery) error {
		return ctx.Err()
	},
)

err := validation.Validate(
	validation.Value("delivery", Delivery{Days: 7}).Using(window).Using(available),
)

fmt.Println(err)
// <nil>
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
err := validation.Validate(
	validation.String("email", "bad").
		Label("email address").
		IsEmail().
		Message("Enter your work email address."),
)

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

### Match · Min

Match requires a match against an already compiled, caller-owned expression.

```go
var catalogItem = input.Define(func(i *Item, r *input.Rules) {
	r.Field(&i.SKU).Match(skuPattern)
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
	return []validation.Field{
		validation.String("", value).NotBlank(),
	}
}
```

```go
products := []Product{{ID: 1}, {ID: 2}}
labels := map[string]string{"category": "books"}

err := validation.Validate(
	validation.Slice("tags", []string{"go", "books"}).Unique().Contains("go"),

	validation.Slice("products", products).
		Using(validation.UniqueBy(func(product Product) int {
			return product.ID
		})),

	validation.Map("labels", labels).
		Required().HasKey("category").OnlyKeys("category").
		Each(label),
)

fmt.Println(err)
// <nil>
```

## Dates and times

<a id="after"></a>

### After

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
	return validation.String("", value).NotBlank()
}
```

```go
var patch struct {
	Seats validation.Input[int]    `json:"seats"`
	Name  validation.Input[string] `json:"name"`
}

payload := []byte(`{"seats":0,"name":null}`)
decodeErr := json.Unmarshal(payload, &patch)
fmt.Println(decodeErr)
// <nil>

err := validation.Validate(
	validation.Presence("seats", patch.Seats, func(value int) validation.Field {
		return validation.Number("", value).Min(0)
	}).Required(),

	validation.StringInput("name", patch.Name).Nullable().NotBlank(),
)

fmt.Println(err)
// <nil>

fmt.Println(patch.Seats.IsPresent())
// true

fmt.Println(patch.Name.IsNull())
// true
```

```go
value, present := validation.Provided(false).Get()
fmt.Println(value, present)
// false true

fmt.Println(validation.Null[string]().IsNull())
// true
```

```go
var nickname *string

err := validation.Validate(
	validation.Optional(nickname, nonBlank),
)

fmt.Println(err)
// <nil>

name := "Ada"

err = validation.Validate(
	validation.Optional(&name, nonBlank),
)

fmt.Println(err)
// <nil>
```

## Device enrollment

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

## Composition

<a id="any"></a>

<a id="all"></a>

<a id="not"></a>

### Any · All · Not

Any accepts a value when a rule succeeds; operational errors abort evaluation.

```go
startsA := validation.RuleFunc[string](
	func(value string) error {
		if strings.HasPrefix(value, "A") {
			return nil
		}
		return validation.Invalid("starts_a", "Must start with A")
	},
)

endsZ := validation.ContextRuleFunc[string](
	func(_ context.Context, value string) error {
		if strings.HasSuffix(value, "Z") {
			return nil
		}
		return validation.Invalid("ends_z", "Must end with Z")
	},
)

allowedCode := validation.All(
	validation.Any[string](startsA, endsZ),
	validation.Not[string](endsZ),
)
```

```go
err := validation.Validate(
	validation.String("code", "ABC").Using(allowedCode),
)

fmt.Println(err)
// <nil>

err = validation.Validate(
	validation.String("code", "XYZ").
		Using(validation.Any[string](startsA, endsZ)),
)

fmt.Println(err)
// <nil>
```

## Evaluation policy

<a id="new"></a>

<a id="collectall"></a>

<a id="stoponfirsterror"></a>

<a id="formatmessages"></a>

### New · CollectAll · StopOnFirstError · FormatMessages

New creates a validator with first-violation-per-field collection and default messages.

```go
validator := validation.New().
	CollectAll().
	FormatMessages(func(issue validation.Issue) string {
		return issue.Path + ": " + issue.Code
	})

err := validator.Validate(
	validation.String("name", "a").Min(3).Contains("z"),
)

var failures *validation.Errors
if errors.As(err, &failures) {
	fmt.Println(failures.Messages()["name"])
	// [name: min name: contains]
}

first := validator.StopOnFirstError()

err = first.ValidateContext(
	context.Background(),
	validation.String("name", "").Required(),
	validation.Number("age", 0).Min(18),
)

fmt.Println(err)
// name: required
```

## Exact decimals

<a id="decimal"></a>

<a id="maxscale"></a>

### Decimal · MaxScale

Decimal starts a deferred chain for signed decimal text without exponent notation.
Values require ASCII integer digits and may include a fractional part with digits after the point.

```go
err := validation.Validate(
	validation.Decimal("amount", request.Amount).
		Required().Min("0.01").Max("999999.99").
		MaxScale(2),
	validation.Currency("currency", request.Currency).Required().USD().EUR(),
)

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
err := validation.Validate(
	validation.Currency("currency", request.Currency).Required().USD().EUR().GBP(),
)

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
