# 1318 — Respect spec: usage store busy timeout is shadowed by a hardcoded 5s in usagestore.Open

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Refactor
**Related**: #1317, `spec/usage.yaml` (`usage_store_busy_timeout`), `internal/usage/spec.go:442`

---

## 1. Problem & Motivation
`spec/usage.yaml` declares `usage_store_busy_timeout: 25ms` and the loader validates it in
`internal/usage/spec.go:600`. But the plain `usagestore.Open` path does not read it: it hardcodes
`5*time.Second`. Two busy-timeout values now exist for the same SQLite store, and only one is
spec-owned. This is the "code shadows spec" anti-pattern from `docs/Spec.md`, Section 1.

## 2. Technical Specification / Findings
- `internal/usagestore/store.go:171-172`: `func Open(path string)` calls
  `OpenWithBusyTimeout(path, 5*time.Second)`.
- `internal/usagestore/store.go:176`: `OpenWithBusyTimeout` takes an explicit value; callers
  pass their own.
- `spec/usage.yaml:69`: `usage_store_busy_timeout: 25ms`, documented in `internal/usage/spec.go:442`
  as "bounds best-effort writes during compact projection". That is a different path from
  `Open`, so the two values may be intentionally different. The code does not say so.

Owner decision needed: is the 5s for general opens a separate spec key (for example
`usagestore_open_busy_timeout`), or should `Open` reuse `usage_store_busy_timeout`? Do not reuse
the 25ms value without deciding that; a 25ms lock wait on general opens would change behaviour.

## 3. Implementation & Verification Plan
1. Owner picks the key (new key versus reuse). Then add it to `spec/usage.yaml` and
   `spec/schemas/usage.schema.json`, or rely on the existing key.
2. Make `usagestore.Open` read the spec value through the usage spec loader; remove the literal.
3. Test: load the embedded spec, assert the key is present and that `Open` uses it (for example
   a store opened by `Open` reports the configured busy timeout).
4. Run `make test-pkg` for `internal/usagestore` and `internal/usage`, then `make install`.
   Report results; do not commit unless asked.
