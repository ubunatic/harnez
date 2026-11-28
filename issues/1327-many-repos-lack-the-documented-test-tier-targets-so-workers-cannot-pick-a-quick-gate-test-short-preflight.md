# 1327 — Many repos lack the documented test tier targets, so workers cannot pick a quick gate (test-short, preflight)

**Status**: Open
**Priority**: P2 (Medium)
**Severity**: Minor
**Category**: Infrastructure
**Related**: docs/TestTiers.md, 1326, uman 030

---

## 1. Problem & Motivation
docs/TestTiers.md defines `make lint`, `test-pkg`, `test-short`, `test`, `container-test` for every repo. In the
fleet update run workers found:
- No quick tier: uman (only `make test`, ~15s), mdview, psync (`make check`), venile.de (no test target),
  vimconf (`test` only), spriteview (`test` is the gate, `install` wraps full-install which depends on it),
  pdf-doctor, books, harnez.org (`check` needs `sitegen`, exit 127).
- `preflight` in wayreel is one chain, so the first failure hides vet/test; in webman it printed nothing.
- spriteview: `make install` silences its output (`2>/dev/null >/dev/null`), so only "Error 2" showed.
- Install coupled to lint: pdf-doctor, spriteview install depends on `test`, which runs `reuse lint`.
- Makefile paths: `GOCACHE ?= /tmp/<app>-gocache` (cati, emojig) is denied under taia (taia issue filed).

## 2. Technical Specification / Findings
These repos are owned elsewhere; harnez owns the scaffold (`init`) and the doc. Unverified: how many of the
listed repos have `harnez init` Makefile scaffolding enabled (`make.scaffold`).

## 3. Implementation & Verification Plan
Decide whether init adds missing tier targets, or whether the update brief lists the gate per repo.
