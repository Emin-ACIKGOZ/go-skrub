# Changelog

All notable changes to this project are documented here.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project intends to follow [Semantic Versioning](https://semver.org/).
The first release is prepared as **v0.1.0** (pre-1.0 API). The tag/publication
is an owner action; see `RELEASE.md`.

## [0.1.0] - 2026-12-14

### Changed

- Require Go 1.26.12 (module `go` directive and CI toolchain).
- **API:** `Validate` no longer takes an unused target parameter. Rules carry
  their bound targets (`Validate(rule)` instead of `Validate(target, rule)`).
  This is an intentional pre-1.0 API change.
- Migrate the lint configuration to golangci-lint v2 and pin a compatible action.
- Return an immutable snapshot from `core.Context.Errors`.
- Document definitions as setup-then-use; `StructDef.SetRulesOverride` copies
  the caller's map, and definition objects are not safe for concurrent
  modification.

### Fixed

- Remove shared mutable flyweight state from `chains.SliceRule`; concurrent
  reuse of a bound slice rule is now race-free.
- Reject nil rules and typed-nil rules with `ErrMisuse` instead of panicking.
- Align `omitempty`, `omitzero`, and `isdefault` pointer/collection semantics
  with validator v10.30.1: a non-nil pointer to zero is present for `omitempty`
  but zero for `omitzero`.
- Invalid regexes fail validation deterministically instead of panicking;
  non-pointer binding, unexported field access, nil callbacks/templates, and
  misconfigured middleware return errors.
- Bound pointer unwrapping (including pointer-to-map and multi-level pointers)
  and alias traversal so malformed definitions terminate.
- Detect alias cycles instead of exhausting the goroutine stack.
- Validate all integer widths, named primitive types, and pointer chains.
- Render map key paths by value and iterate map entries deterministically.
- Reject malformed `keys` blocks that are missing `endkeys`.

### Removed

- Generated test binaries, CPU/memory profiles, and stale coverage output are no
  longer tracked.

### Known limitations

- `Validate` takes bound rules only (`Validate(rule)`).
- Definitions are setup-then-use and not safe for concurrent modification.
- Custom tags are limited to string/int/slice fields or `dive`/`keys` sections;
  bare custom map tags and mixed/OR tags are rejected.
- Exhaustive per-finding regression expansion and full definition-setter
  synchronization are deferred.
- Stateless rules and stateful chains remain separate execution models.

## Release policy

- Versions follow Semantic Versioning.
- Each release must have an entry in this file and a signed/annotated Git tag.
- Security fixes are released for the latest minor line.
