# go-skrub

**go-skrub** is a zero-dependency validation library for Go. It provides both a **declarative tag-based API** (compatible with go-validator struct tags) and a **programmatic builder API** for explicit validation rules. Stateless rules are goroutine-safe, allocations are minimal, and misuse returns typed errors; the only documented construction panic is `NewMatrixDef(0)`.

## Features

- **Struct tag validation**: `validate:"required,min=3,max=50,email"` — compatible with the documented go-validator tag subset (see `MIGRATION_GUIDE.md` for gaps)
- **Goroutine-safe rules**: Stateless `Rule` types (`StringRule`, `IntRule`, `SliceRule`, `MapRule`) safe for concurrent use
- **Error accumulation**: Collect all validation errors instead of short-circuiting — `AccumulateErrors` mode
- **OR pipe**: `required|email` — first success wins
- **Control flow tags**: `omitempty`, `omitnil`, `omitzero`, `isdefault`, `dive`, `keys`/`endkeys`
- **Alias support**: `RegisterAlias("iscolor", "hexcolor|rgb|rgba|hsl|hsla|cmyk")`
- **Recursive validation**: N-dimensional slices, maps with key+value validation
- **Cross-field validation**: Struct-level callbacks via `ValidateWith`
- **Programmatic API**: Fluent builder for cases where tags aren't enough
- **Zero-panic**: misuse returns typed errors such as `ErrMisuse`; the only documented construction panic is `NewMatrixDef(0)`
- **Zero runtime dependencies**: The library itself imports only the Go standard library
- **HTTP middleware**: Built-in `net/http` support
- **Adapters**: Validate `time.Time`, UUIDs, and custom types via the `Valuer` interface

## Installation

Requires Go 1.26.12 or newer.

```bash
go get github.com/Emin-ACIKGOZ/go-skrub
```

## Quick Start (Tag-Based)

```go
type User struct {
    Name  string `validate:"required,min=3,max=50"`
    Email string `validate:"required,email"`
    Age   int    `validate:"min=18"`
    Tags  []string `validate:"required,min=1,dive,max=20"`
}

user := User{Name: "Alice", Email: "alice@example.com", Age: 25, Tags: []string{"go"}}

rule := skrub.DefStruct().UseTags().Bind(&user)
err := skrub.Validate(rule)
```

## Quick Start (Programmatic)

```go
type User struct {
    Name  string
    Email string
    Age   int
}

user := User{Name: "Alice", Email: "alice@example.com", Age: 25}

err := skrub.Validate(
    skrub.DefString().Min(3).Max(50).BindStateless(&user.Name, "name"),
    skrub.DefString().Email().BindStateless(&user.Email, "email"),
    skrub.DefInt().Min(18).BindStateless(&user.Age, "age"),
)
```

## Supported Tags

| Tag | Description | Example |
|-----|-------------|---------|
| `required` | Value must be non-zero/non-nil | `validate:"required"` |
| `min` | Minimum length/value | `validate:"min=3"` |
| `max` | Maximum length/value | `validate:"max=100"` |
| `len` | Exact length | `validate:"len=10"` |
| `gte` | Greater than or equal | `validate:"gte=18"` |
| `lte` | Less than or equal | `validate:"lte=99"` |
| `gt` | Greater than | `validate:"gt=18"` |
| `lt` | Less than | `validate:"lt=99"` |
| `eq` | Equal to | `validate:"eq=42"` |
| `ne` | Not equal | `validate:"ne=0"` |
| `email` | Email format | `validate:"email"` |
| `url` | HTTP/HTTPS URL only | `validate:"url"` |
| `uuid` | UUID format (8-4-4-4-12) | `validate:"uuid"` |
| `ip` | IP address (v4 or v6) | `validate:"ip"` |
| `ipv4` | IPv4 address | `validate:"ipv4"` |
| `ipv6` | IPv6 address | `validate:"ipv6"` |
| `\|` (pipe) | OR — first success wins | `validate:"required\|email"` |
| `omitempty` | Skip validation if empty/nil/zero | `validate:"omitempty,min=3"` |
| `omitnil` | Skip validation if nil only | `validate:"omitnil,min=3"` |
| `omitzero` | Skip if zero (stricter for slices) | `validate:"omitzero"` |
| `isdefault` | Pass only when value IS zero | `validate:"isdefault"` |
| `dive` | Recurse into slice/map elements | `validate:"dive,min=2"` |
| `keys` | Validate map keys | `validate:"dive,keys,min=1,endkeys"` |
| `endkeys` | End map key validation block | `validate:"dive,keys,...,endkeys,value_tags"` |

## Error Accumulation

By default, go-skrub returns on the first error (short-circuit). Enable accumulation to collect all errors:

```go
err := skrub.ValidateWithConfig(core.Config{AccumulateErrors: true}, rule)
if err != nil {
    if ves, ok := err.(core.ValidationErrors); ok {
        for _, fe := range ves {
            fmt.Println(fe.Path, fe.Reason)
        }
    }
}
```

## Cross-Field Validation

Struct-level callbacks enable cross-field rules like password confirmation:

```go
rule := skrub.DefStruct().
    Field("Password", skrub.DefString().Min(8)).
    Field("ConfirmPassword", skrub.DefString()).
    ValidateWith(func(sl core.StructLevel) error {
        pw, _ := sl.FieldValue("Password")
        confirm, _ := sl.FieldValue("ConfirmPassword")
        if pw != confirm {
            sl.ReportError("ConfirmPassword", "must match Password")
        }
        return nil
    }).
    Bind(&user)
```

## Recursive / Matrix Validation

```go
// 3D matrix where every integer must be >= 0
matrixTemplate := skrub.DefMatrix(3, skrub.DefInt().Min(0))
matrixTemplate.Bind(&data, "matrix").Validate(ctx)
```

## Map Validation

```go
type Container struct {
    Data map[string]string `validate:"dive,keys,min=1,max=10,endkeys,required"`
}
container := Container{Data: map[string]string{"id": "value"}}
rule := skrub.DefStruct().UseTags().Bind(&container)
```

## Custom Validators

Register custom type validators:

```go
skrub.Register(func(u *User, name string) core.Rule {
    return skrub.DefStruct().
        Field("Email", skrub.DefString().Email()).
        Bind(u)
})
```

Register tag validators for struct tag discovery:

```go
skrub.RegisterTagValidator("hexcolor", func(param string) (core.Template, error) {
    return skrub.DefString().Pattern(`^#([0-9a-fA-F]{3}|[0-9a-fA-F]{6})$`), nil
})
```

Custom tag support is intentionally limited. A custom tag is consulted on
string, int, and slice fields when it is the only tag for that field; it can also
be used in slice/map element or key sections after the built-in
`dive`/`keys`/`endkeys` structure. It cannot replace structural tags, OR groups,
or comma-separated mixed tags, and a bare custom tag on a map field is rejected
(use `dive,keys,...,endkeys` for map keys/values). Unsupported combinations fail
at construction; use a built-in tag or `StructDef.ValidateWith` instead.

## Aliases

```go
// An alias expands to one or more implemented tags.
skrub.RegisterAlias("contact", "email|url")
// Then use in tags: `validate:"contact"` accepts an email or an HTTP(S) URL.
```

## HTTP Middleware

```go
hooks := middleware.NewHooks()
hooks.Compose(func(w http.ResponseWriter, r *http.Request, err error) {
    http.Error(w, err.Error(), http.StatusBadRequest)
})
handler := hooks.Validate(validateRequest, nextHandler)
```

## Adapters

Validate custom types without reflection:

```go
skrub.String(adapters.Time(t), "created_at").Pattern(regexp.MustCompile(`^\d{4}-`))
skrub.String(adapters.UUID(uuidObj), "id").UUID()
```

## Concurrency

- **Stateless Rules** (from `BindStateless` or `Def` → `Bind`): Goroutine-safe, no CAS guards; this includes slice/map element rules
- **`StructChain`** (`StructDef.Bind`): safe to share when its field rules and struct-level callbacks are safe for concurrent use; create one per goroutine if callbacks hold mutable state
- **Definitions** (`StringDef`, `IntDef`, `SliceDef`, `StructDef`): setup-then-use. Configure before `Bind`; do not modify a definition concurrently with binding or validation. Caller-owned configuration maps are copied.
- **Stateful Chains** (from `skrub.String()`, `chains.NewStringChain()`): CAS-guarded, concurrent access returns `ErrConcurrencyViolation`
- Contexts are pooled to minimize per-request allocation

## Benchmarks (i5-1135G7, go1.26.12)

Defaults are goroutine-safe. A `BindCAS()` fast path is available for single-goroutine use.

Command:

```bash
GOTOOLCHAIN=go1.26.12 go test -run '^$' \
  -bench 'Benchmark(Skrub_(Small|DeepMatrix)_Optimized|GoValidator_(Small|DeepMatrix)|Skrub_Validator_(URL|Email))$' \
  -benchmem -count=5 .
```

| Scenario | go-skrub | go-validator |
|----------|----------|--------------|
| Small struct (4 fields) | **419ns** / 7 allocs | 664ns / 10 allocs |
| Deep matrix (1000 el) | **22.5µs** / 2 allocs | 48.8µs / 2,322 allocs |
| URL validation | **111ns** / 2 allocs | — |
| Email validation | **224ns** / 1 alloc | — |

The table is generated from the named benchmarks above; `bench_results.txt` records the run. `Bind()` is goroutine-safe; `BindCAS()` is the single-goroutine fast path.

## Error Model

Validation failures are ordinary Go errors.

| Error | When it is returned |
|-------|---------------------|
| `*core.FieldError` | A single field or element failure. It carries `Path`, `Value`, `Reason`, and optional `Cause`; `Unwrap` returns `Cause`. |
| `core.ValidationErrors` | `AccumulateErrors` mode. One `*FieldError` per failure; `Error()` joins entries with newlines, and `Unwrap() []error` / `Is` make `errors.Is`/`errors.As` search every entry. It is an immutable snapshot, independent of pooled contexts. |
| `*core.RecursionError` | The configured `MaxDepth` was exceeded. |
| `core.ErrMisuse` | Invalid API use (for example: nil rule, non-pointer `StructDef.Bind`, nil callback/template, or nil slice element template). |
| `core.ErrConcurrencyViolation` | A stateful chain was used concurrently in violation of its CAS guard. |
| `core.ErrPoolExhausted` | Reserved for internal non-blocking pools that cannot provide an instance. The global validation pool blocks, so this sentinel is not reachable through the public `Validate*` API today. |
| Other errors | Struct-level callbacks and custom rules may return their own errors directly in short-circuit mode. Construction errors from `BindE` are returned at bind time (wrapped with `ErrMisuse` where applicable). |

- `Bind` defers definition errors to `Validate`; `BindE` returns them at construction.
- Short-circuit mode returns the first error; accumulate mode returns exactly one entry per actual failure.
- `errors.Is`/`errors.As` work through `FieldError.Cause`, `ValidationErrors.Unwrap`, and standard `%w` wrapping.

## Design Goals

- **Correctness first** — misuse returns errors (no panics except the documented `NewMatrixDef(0)`), clear error paths, well-defined edge cases
- **Zero dependencies** — the library itself imports only stdlib
- **Performance** — pre-bound rules, immutable configs, minimal allocation on hot paths
- **Goroutine safety** — stateless Rules safe for concurrent use
- **go-validator compatible** — parity for the documented tag subset; `MIGRATION_GUIDE.md` lists the intentional gaps

## License

MIT
