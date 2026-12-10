# Validation API examples

[Model validation guide](../README.md) · [All field methods](https://pkg.go.dev/goforj.dev/validation/input#Field) · [Package reference](https://pkg.go.dev/goforj.dev/validation)

| Group | Functions |
| ---: | :--- |
| **Model input** | [input.Define · Rules.Field · Validator.Decode](../README.md#bind-json-to-selected-model-fields) · [Validator.Validate · SameAs · RequiredWhen](../README.md#validating-a-registration) |
| **Values** | [String](#string) · [Validate](#validate) · [In](#in) |
| **Formats** | [IsEmail](#isemail) · [IsURL](#isurl) |
| **Conditions** | [When](#when) |
| **Collections** | [Group](#group) · [Slice](#slice) · [Each](#each) |
| **Custom rules** | [Using](#using) · [Invalid](#invalid) |
| **Context** | [ValidateContext](#validatecontext) · [Check](#check) |
| **Domain values** | [Value](#value) · [RuleFunc](#rulefunc) · [ContextRuleFunc](#contextrulefunc) |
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
| **Deployment approval** | [Bool](#bool) · [Accepted](#accepted) · [RequiredIf](#requiredif) · [Max](#max) |
| **Renewal times** | [Time](#time) · [Before](#before) |
| **Composition** | [Any](#any) · [All](#all) · [Not](#not) |
| **Evaluation policy** | [New](#new) · [CollectAll](#collectall) · [StopOnFirstError](#stoponfirsterror) · [FormatMessages](#formatmessages) |
| **Exact decimals** | [Decimal](#decimal) · [MaxScale](#maxscale) |
| **Currencies** | [Currency](#currency) · [USD](#usd) · [EUR](#eur) · [GBP](#gbp) |

## Runnable programs

[createpost](../examples/createpost/main.go) · [httppatch](../examples/httppatch/main.go) · [quickstart](../examples/quickstart/main.go) · [formats](../examples/formats/main.go) · [patch](../examples/patch/main.go) · [nested](../examples/nested/main.go) · [custom](../examples/custom/main.go) · [context](../examples/context/main.go) · [domain](../examples/domain/main.go) · [errors](../examples/errors/main.go) · [constraints](../examples/constraints/main.go) · [advanced](../examples/advanced/main.go) · [time](../examples/time/main.go) · [presence](../examples/presence/main.go) · [moreformats](../examples/moreformats/main.go) · [policies](../examples/policies/main.go) · [decimal](../examples/decimal/main.go) · [currency](../examples/currency/main.go)

## Values

<a id="string"></a>

<a id="validate"></a>

<a id="in"></a>

### String · Validate · In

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

<a id="notblank"></a>

### Match · Min · NotBlank

Match requires a match against an already compiled, caller-owned expression.

```go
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
sampleRate, batchSize := 0.25, 32
err := validation.Validate(
	validation.Number("sample_rate", sampleRate).GreaterThan(0).LessThan(1),
	validation.Number("batch_size", batchSize).Between(1, 256),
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
channel, defaultChannel, confirmation := "canary", "stable", "canary"
channelErr := validation.Validate(
	validation.String("channel", channel).NotEqual(defaultChannel).NotIn("disabled", "retired"),
	validation.String("confirmation", confirmation).Equal(channel),
)
fmt.Println(channelErr)
// <nil>
```

## Deployment approval

<a id="bool"></a>

<a id="accepted"></a>

<a id="requiredif"></a>

<a id="max"></a>

### Bool · Accepted · RequiredIf · Max

RequiredIf applies an emptiness check only when condition is true.

```go
emergency, approved, reason := true, true, "Restore service"
approvalErr := validation.Validate(
	validation.Bool("approved", approved).Accepted(),
	validation.String("reason", reason).RequiredIf(emergency).Max(200),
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
