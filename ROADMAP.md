# go-skrub Roadmap

## v0.1.0 (current)

- [x] Error accumulation (`RecordError`, `ValidationErrors`, `emitError`)
- [x] Goroutine-safe stateless Rules (`StringRule`, `IntRule`, `SliceRule`)
- [x] Struct traversal with explicit field binding (`StructDef.Field()`)
- [x] Cross-field validation via `StructDef.ValidateWith()`
- [x] Tag-based struct validation (`StructDef.UseTags()`) and `BindE` for construction errors
- [x] Tag parser with AND composition and type dispatch
- [x] Built-in tag validators: required, min, max, len, email, url, uuid, ip, ipv4, ipv6, gte, gt, lte, lt, eq, ne
- [x] OR-pipe (`|`) tag semantics
- [x] `dive` recursion for slice/map elements
- [x] `omitempty` / `omitnil` / `omitzero` / `isdefault`
- [x] Alias support with cycle detection
- [x] Map validation with `keys` / `endkeys`
- [x] Parity tests against go-validator for the documented subset
- [x] Race-condition tests for concurrent validation
- [x] Object pooling for Context (safe, bounded)
- [x] Zero-panic for public misuse, except the documented `NewMatrixDef(0)` construction panic
- [x] Zero runtime dependencies

## v0.2.0

- [ ] **`CrossFieldDef` standalone builder** — `DefCrossField().Eq().Bind(&a, "a", &b, "b")`
  - All comparison operators (Eq, Ne, Gt, Gte, Lt, Lte)
  - Full numeric type support including `time.Time`
- [ ] **go-validator error parity** — `FieldError` gains `Tag()`, `ActualTag()`, `Param()`, `Kind()`, `Type()`
- [ ] **i18n / translations** — `Translate()` method on `FieldError`, locale packages
- [ ] **More built-in validators:**
  - String: alpha, alphanum, ascii, lowercase, uppercase, contains, starts_with, ends_with, json, base64, hexcolor, numeric, boolean
  - Network: hostname, fqdn, cidr, mac, port
  - Format: datetime, hostname, credit_card, ssn, ein, semver, cve, isbn
  - Conditional: required_if, required_with, excluded_if, skip_unless

## v1.0

- [ ] **`validateFn` tag** — call `Validate() error` on field types
- [ ] **Full go-validator tag parity** — all ~183 go-validator tags implemented
- [ ] **Code generation option** — compile-time validation via codegen
- [x] **`SliceRule` per-call cache** — bounded `sync.Pool` of per-call flyweight caches (further tuning only if benchmarks justify it)
